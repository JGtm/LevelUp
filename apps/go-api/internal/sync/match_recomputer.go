// Package sync — match_recomputer.go : recompute perf_score + LUSR après une
// exclusion/réactivation manuelle de match.
//
// Sémantique : lorsque l'utilisateur (dé)exclut un match via PATCH
// /matches/{id}/exclusion, le flag `is_excluded` est mis à jour dans
// player_match_enrichment. `batchComputePerformanceScores` et le rejeu LUSR v2
// (RecomputeLUSRCanonicalWithAccess) filtrent les matchs exclus en amont via
// `loadExcludedMatchIDs`. Il faut donc relancer ces deux calculs en mode complet pour
// propager le changement aux matchs ultérieurs de la même chaîne / playlist_group.
//
// Choix d'implémentation : recompute global plutôt que ciblé par chaîne+fromTime.
// Justification :
//   - La cascade LUSR doit de toute façon repartir du premier match du playlist_group
//     concerné pour reconstituer l'état mu/sigma (pas de reprise en milieu de chaîne) :
//     le rejeu v2 remet à zéro l'état du joueur (sentinelle is_reset) puis rejoue tout.
//   - Les chaînes/groupes non impactés produisent des scores identiques (idempotent par
//     construction) → coût marginal en lecture seulement, pas de divergence de valeurs.
//   - Implémentation drastiquement plus simple, sans dupliquer la logique des calculs.
//
// Le recalcul tourne en tâche de fond : l'exclusion rend la main dès l'état enregistré. Celle-ci marque les notes
// « à rejouer » (duckdb.MatchExclusionRepo) ; le recalcul réussi range la révision des formules, ce qui lève la
// marque. Un recalcul interrompu ou en échec la laisse : le démarrage ou le post-sync suivant rejoue.
//
// Base partagée — contrat d'accès (D-6, plan backlog 2026-10-16) : le recalcul LIT
// la base partagée sous des segments de lecture (le calcul des notes de performance),
// et le LUSR v2 y écrit son état (player_skill_state_v2) en DEUX RAFALES COURTES : la
// sentinelle de reset, puis tous les états du rejeu, calculés sous des segments de lecture d'au
// plus 50 matchs ou 2 s (skill.WithInMemoryReplay). L'écrivain partagé n'est JAMAIS tenu en
// continu pendant le recalcul : une bascule en écriture longue ferait répondre 503 aux lecteurs
// de tout le site. Les notes LUSR et les composantes s'écrivent en base joueur (persisters INSERT-only). Des demandes
// répétées pour un même joueur sont absorbées (coalesce.Runs).
package sync

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/platform/coalesce"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/skill"
	"levelup/go-api/internal/sync/syncmeta"
)

// MatchRecomputer recalcule performance_score + LUSR pour un joueur après une
// (dé)exclusion de match. Détient les paths nécessaires à l'acquisition des
// leases d'écriture sur les deux DBs.
//
// sharedProvider : si non-nil, la base partagée se lit via Provider.Get (coordonné
// avec le pool joueur et les swaps du sync). Si nil, OpenReadForQuery.
type MatchRecomputer struct {
	playerDBPath   string
	sharedDBPath   string
	metadataDBPath string
	xuid           string
	gamertag       string
	sharedProvider sharedprovider.Provider
	// titleSlug : titre des bases du joueur (profil), posé sur le ctx des lectures de sync
	// qui excluent la Campagne. Vide : le ctx entrant décide (repli title-agnostique si absent).
	titleSlug string
	// invalidateReadCaches retire des caches de lectures les entrées du joueur après un rejeu de
	// révision (duckdb.InvalidatePlayerReadCaches ; remplacé par un témoin dans les tests).
	invalidateReadCaches func(ctx context.Context, xuid, titleSlug string)
}

// NewMatchRecomputer construit un MatchRecomputer pour un joueur donné.
// metadataDBPath peut être vide → recompute fonctionne sans bonus médailles.
// provider peut être nil → lecture par OpenReadForQuery.
func NewMatchRecomputer(
	playerDBPath, sharedDBPath, metadataDBPath, xuid, gamertag string,
	provider sharedprovider.Provider,
) *MatchRecomputer {
	return &MatchRecomputer{
		playerDBPath:   playerDBPath,
		sharedDBPath:   sharedDBPath,
		metadataDBPath: metadataDBPath,
		xuid:           xuid,
		gamertag:       gamertag,
		sharedProvider: provider,

		invalidateReadCaches: duckdbpkg.InvalidatePlayerReadCaches,
	}
}

// WithTitle fixe le titre des bases du joueur (celui de son profil, jamais celui de la requête).
func (r *MatchRecomputer) WithTitle(slug string) *MatchRecomputer {
	r.titleSlug = slug
	return r
}

// titledCtx pose sur le ctx le titre des bases du joueur quand il est connu.
func (r *MatchRecomputer) titledCtx(ctx context.Context) context.Context {
	if r.titleSlug == "" {
		return ctx
	}
	return ctxkeys.WithTitleSlug(ctx, r.titleSlug)
}

// RecomputeAfterExclusion lance en tâche de fond les batches perf_score + LUSR en force=true
// pour propager l'effet d'une (dé)exclusion, sans attendre leur fin. matchID est utilisé pour les logs
// uniquement (le filtrage se fait via le flag `is_excluded` déjà persisté). Les demandes
// simultanées pour le même joueur sont absorbées : jamais deux recalculs en parallèle. Le titre
// des lectures est celui du profil (titledCtx), pas celui de la requête.
func (r *MatchRecomputer) RecomputeAfterExclusion(ctx context.Context, matchID string) {
	if _, err := r.startAfterExclusion(ctx, matchID); err != nil {
		slog.WarnContext(ctx, "MatchRecomputer: recalcul après exclusion non lancé, notes à rejouer au démarrage suivant",
			"match_id", matchID, "gamertag", r.gamertag, "err", err)
	}
}

// startAfterExclusion lance le recalcul et rend de quoi en attendre la fin.
func (r *MatchRecomputer) startAfterExclusion(ctx context.Context, matchID string) (func(context.Context) error, error) {
	return exclusionRecomputes.Start(ctx, r.playerDBPath, func(ctx context.Context) error {
		_, err := r.recomputeHeld(ctx, matchID, revisionPass{rev: skill.ScoringRevision()})
		if err != nil {
			slog.WarnContext(ctx, "MatchRecomputer: recalcul après exclusion incomplet, notes à rejouer",
				"match_id", matchID, "gamertag", r.gamertag, "partiel", errors.Is(err, ErrPartialRecompute), "err", err)
		}
		// Même en échec : une partie des notes a pu être écrite.
		r.invalidateReadCaches(ctx, r.xuid, r.titleSlug)
		return err
	})
}

// RecomputeRunning dit si les notes de ce joueur sont en cours de recalcul.
func (r *MatchRecomputer) RecomputeRunning() bool {
	return exclusionRecomputes.Running(r.playerDBPath)
}

// ErrPartialRecompute : le rejeu s'est terminé mais au moins un match n'a pas été recalculé (échec
// journalisé match par match). Le recalcul n'est pas un succès : la révision de formule n'est pas
// rangée.
var ErrPartialRecompute = errors.New("recalcul partiel")

// RecomputePending dit si le dernier recalcul de ce joueur a échoué : une demande
// d'exclusion identique à l'état déjà persisté doit alors recalculer quand même.
func (r *MatchRecomputer) RecomputePending() bool {
	return exclusionRecomputes.FailedLast(r.playerDBPath)
}

// exclusionRecomputes absorbe les recalculs d'exclusion par base joueur, pour tout le process.
var exclusionRecomputes coalesce.Runs

// sharedAccess construit l'accès en rafales à la base partagée de ce recalcul : lecture par
// le fournisseur (ou OpenReadForQuery sans fournisseur), écriture par un burst
// AcquireSharedWriterStandalone relâché dès la rafale terminée.
func (r *MatchRecomputer) sharedAccess() *SharedAccess {
	return NewBurstSharedAccess(
		func(ctx context.Context) (*sql.DB, func(), error) {
			return AcquireSharedWriterStandalone(ctx, r.sharedProvider, r.sharedDBPath)
		},
		func(ctx context.Context) (*sql.DB, func(), error) {
			return acquireSharedReaderStandalone(ctx, r.sharedProvider, r.sharedDBPath)
		},
		"match_recompute")
}

// revisionPass décrit un rejeu : rev est rangée sous le tour après un rejeu réussi ; skipIfCurrent (passage de
// démarrage) relit la révision sous le tour et ne rejoue pas quand elle vaut déjà rev (un post-sync du joueur, passé
// avant, l'a rangée).
type revisionPass struct {
	rev           string
	skipIfCurrent bool
}

// recomputeHeld rejoue notes de performance et LUSR sous la tenue de la base du joueur ; rend false sans rien
// écrire quand pass.skipIfCurrent trouve la révision déjà rangée. Une marque « notes à rejouer » lue avant le
// rejeu est levée après son succès : ce rejeu complet la couvre, le post-sync suivant ne rejoue pas pour elle.
// Une marque posée pendant le rejeu reste (levée conditionnelle).
func (r *MatchRecomputer) recomputeHeld(ctx context.Context, matchID string, pass revisionPass) (bool, error) {
	ctx = r.titledCtx(ctx)
	start := time.Now()
	slog.InfoContext(ctx, "MatchRecomputer: démarrage",
		"match_id", matchID, "gamertag", r.gamertag, "xuid", r.xuid)

	// Tenue de la base du joueur (tour de travail long + verrou) : le recalcul attend la fin d'un
	// post-sync du joueur, y compris quand celui-ci a rendu son verrou pendant les étapes film, et
	// aucun autre travail long qui prend le tour ne s'intercale dans celui-ci. Le rejeu du LUSR
	// rend le verrou entre ses rafales (yieldBetweenBursts) : la persistance des matchs passe.
	hold, err := playerhold.Acquire(ctx, r.playerDBPath, "match_recompute")
	if err != nil {
		return false, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion lease player: %w", err)
	}
	defer hold.Release()

	playerHandle, err := OpenPlayerDB(r.playerDBPath)
	if err != nil {
		return false, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion OpenPlayerDB: %w", err)
	}
	defer playerHandle.Close()
	playerSQL := playerHandle.SQLDb()

	stored, err := readScoringRevision(ctx, playerSQL)
	if err != nil {
		return false, fmt.Errorf("MatchRecomputer: révision des formules sous le tour: %w", err)
	}
	if pass.skipIfCurrent && stored == pass.rev {
		slog.InfoContext(ctx, "MatchRecomputer: révision des formules rangée entre-temps par un post-sync, pas de second rejeu",
			"gamertag", r.gamertag, "revision", pass.rev)
		return false, nil
	}

	shared := r.sharedAccess()
	seen := readScoringReplayMarkShort(ctx, shared, r.xuid, r.gamertag)
	updatedPerf, updatedLUSR, err := r.replayAll(ctx, playerSQL, shared, hold)
	if err != nil {
		return false, err
	}
	if err := r.storeScoringRevisionHeld(ctx, playerSQL, hold, stored, pass.rev); err != nil {
		return false, err
	}
	clearScoringReplayMark(ctx, shared, r.xuid, r.gamertag, seen)

	slog.InfoContext(ctx, "MatchRecomputer: terminé",
		"match_id", matchID, "gamertag", r.gamertag,
		"updated_perf", updatedPerf, "updated_lusr", updatedLUSR,
		"duration_ms", time.Since(start).Milliseconds())
	return true, nil
}

// replayAll rejoue notes de performance puis LUSR ; un match en échec rend ErrPartialRecompute.
func (r *MatchRecomputer) replayAll(ctx context.Context, playerSQL *sql.DB, shared *SharedAccess, hold *playerhold.Hold) (int, int, error) {
	updatedPerf, err := r.recomputePerformance(ctx, playerSQL, shared)
	if err != nil {
		return 0, 0, err
	}
	// Le rejeu journalise un match en échec sans s'arrêter : le compteur dit que le recalcul est
	// incomplet, donc pas un succès (ni pour l'exclusion, ni pour la révision de formule).
	var failedMatches atomic.Int64
	updatedLUSR, err := RecomputeLUSRCanonicalWithAccess(ctx, playerSQL, shared, r.xuid,
		MedalExploitOption(r.metadataDBPath, r.xuid), skill.WithMatchFailureCounter(&failedMatches), yieldBetweenBursts(hold))
	if err != nil && !errors.Is(err, skill.ErrCanonicalWriteHeld) {
		return 0, 0, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion lusr: %w", err)
	}
	// Une écriture de note tenue est un match en échec du rejeu : recalcul partiel, pas une panne.
	if n := failedMatches.Load(); n > 0 || err != nil {
		return 0, 0, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion lusr: %d match(s) en échec: %w", n, ErrPartialRecompute)
	}
	return updatedPerf, updatedLUSR, nil
}

// storeScoringRevisionHeld range rev dans la base du joueur sans rendre la tenue : un post-sync qui attend le tour
// la lit déjà rangée et ne rejoue pas une seconde fois. Le verrou, rendu entre les segments du LUSR, est repris.
func (r *MatchRecomputer) storeScoringRevisionHeld(ctx context.Context, playerSQL *sql.DB, hold *playerhold.Hold, seen, rev string) error {
	if err := hold.Resume(ctx, "scoring_revision"); err != nil {
		return fmt.Errorf("MatchRecomputer.ApplyScoringRevision verrou: %w", err)
	}
	if err := storeScoringRevisionAfterReplay(ctx, playerSQL, r.gamertag, seen, rev); err != nil {
		return fmt.Errorf("MatchRecomputer.ApplyScoringRevision: %w", err)
	}
	return nil
}

// storeScoringRevisionAfterReplay range rev après un rejeu complet réussi, verrou de la base du joueur tenu. seen est la
// valeur lue avant le rejeu. Si elle a changé, un match a été exclu ou réintégré pendant le rejeu, qui a pu ne pas le
// voir : la marque posée par cette exclusion (duckdb.MatchExclusionRepo) reste, et son propre recalcul la lèvera.
// Chemin unique du passage de démarrage, de l'exclusion et du post-sync.
func storeScoringRevisionAfterReplay(ctx context.Context, playerDB *sql.DB, gamertag, seen, rev string) error {
	now, err := readScoringRevision(ctx, playerDB)
	if err != nil {
		return fmt.Errorf("relecture de la révision des formules: %w", err)
	}
	if now != seen {
		slog.InfoContext(ctx, "notes: exclusion arrivée pendant le rejeu, notes encore à rejouer", "gamertag", gamertag)
		return nil
	}
	return writeScoringRevision(ctx, playerDB, rev)
}

// medalExploit charge les scores d'exploit médailles du joueur (metadata DB + médailles
// gagnées de la base partagée) pour les calculs de ce recalcul.
func (r *MatchRecomputer) medalExploit(ctx context.Context, sharedDB *sql.DB) map[string]float64 {
	return loadMedalExploitMap(ctx, r.metadataDBPath, sharedDB, r.xuid)
}

// recomputePerformance relance les notes de performance en force sous un segment de
// LECTURE shared, relâché avant le rejeu LUSR (garde anti-deadlock d'un SharedAccess :
// aucun Read en vol quand une rafale d'écriture est demandée).
func (r *MatchRecomputer) recomputePerformance(ctx context.Context, playerSQL *sql.DB, shared *SharedAccess) (int, error) {
	sharedSQL, release, err := shared.Read(ctx)
	if err != nil {
		return 0, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion: %w", err)
	}
	defer release()
	updated, err := batchComputePerformanceScores(ctx, playerSQL, sharedSQL, r.xuid, r.medalExploit(ctx, sharedSQL), true)
	if err != nil {
		return 0, fmt.Errorf("MatchRecomputer.RecomputeAfterExclusion perf: %w", err)
	}
	return updated, nil
}

// ApplyScoringRevision rejoue notes de performance et LUSR du joueur quand la révision de formule
// stockée dans sync_meta diffère de rev, puis range rev. Rend true quand un recalcul a eu lieu.
//
// La révision n'est écrite qu'après le succès du recalcul : un échec (écriture des notes, rejeu
// LUSR, écrivain refusé) laisse l'ancienne valeur et le prochain démarrage retente. Le recalcul
// passe par la même coalescence que l'exclusion d'un match : jamais deux en parallèle sur la base
// du joueur, et une exclusion en cours est attendue, pas doublée. L'étape 1.585 du post-sync
// (`runPendingScoringReplay`) rejoue elle aussi quand la révision diffère et la range par
// `writeScoringRevision` : le passage de démarrage lui laisse la place quand un cycle du joueur est en vol.
//
// Démarrage et premier cycle ne se doublent pas : la révision est relue sous le tour (un post-sync passé avant l'a
// peut-être rangée), rangée avant que le tour soit rendu, et la marque « notes à rejouer » lue avant le rejeu est
// levée après lui. Seule la première exécution relit : le rattrapage d'une exclusion absorbée pendant ce rejeu
// rejoue toujours.
func (r *MatchRecomputer) ApplyScoringRevision(ctx context.Context, rev string) (bool, error) {
	ctx = r.titledCtx(ctx)
	stored, err := r.storedScoringRevision(ctx)
	if err != nil {
		return false, err
	}
	if stored == rev {
		return false, nil
	}
	slog.InfoContext(ctx, "MatchRecomputer: révision des formules changée, recalcul complet",
		"gamertag", r.gamertag, "xuid", r.xuid, "stored", stored, "revision", rev)
	var executed, replayed atomic.Bool
	err = exclusionRecomputes.Do(ctx, r.playerDBPath, func(ctx context.Context) error {
		first := !executed.Swap(true)
		did, err := r.recomputeHeld(ctx, "scoring_revision", revisionPass{rev: rev, skipIfCurrent: first})
		if did {
			replayed.Store(true)
		}
		return err
	})
	if err != nil {
		return false, fmt.Errorf("MatchRecomputer.ApplyScoringRevision recalcul: %w", err)
	}
	// Demande absorbée par un recalcul d'exclusion en vol : son rattrapage, démarré après elle, a tout rejoué et rangé
	// la révision.
	if executed.Load() && !replayed.Load() {
		return false, nil
	}
	r.invalidateReadCaches(ctx, r.xuid, r.titleSlug)
	return true, nil
}

// storedScoringRevision lit la révision de formule rangée pour ce joueur ("" si aucune).
func (r *MatchRecomputer) storedScoringRevision(ctx context.Context) (string, error) {
	db, release, err := duckdbpkg.OpenReadForQuery(r.playerDBPath)
	if err != nil {
		return "", fmt.Errorf("MatchRecomputer.ApplyScoringRevision lecture: %w", err)
	}
	defer release()
	v, err := readScoringRevision(ctx, db)
	if err != nil {
		return "", fmt.Errorf("MatchRecomputer.ApplyScoringRevision lecture sync_meta: %w", err)
	}
	return v, nil
}

// readScoringRevision lit la révision de formule rangée dans le `sync_meta` d'une base joueur ("" si aucune).
// Lecture unique du passage de démarrage et de l'étape de rejeu du post-sync.
func readScoringRevision(ctx context.Context, playerDB *sql.DB) (string, error) {
	var v sql.NullString
	err := playerDB.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, skill.SyncMetaScoringRevision).Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return v.String, nil
}

// writeScoringRevision range rev dans le `sync_meta` d'une base joueur. L'appelant tient le verrou d'écriture
// de la base. Écriture unique : après un rejeu (`storeScoringRevisionAfterReplay`) et sur une base neuve (post-sync).
func writeScoringRevision(ctx context.Context, playerDB *sql.DB, rev string) error {
	return syncmeta.Set(ctx, playerDB, skill.SyncMetaScoringRevision, rev)
}
