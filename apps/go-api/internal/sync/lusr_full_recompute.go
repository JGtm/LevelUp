// Package sync — lusr_full_recompute.go : replay LUSR v2 complet d'un joueur, et l'étape 1.585 du
// post-sync qui rejoue les notes d'un joueur dont le temps de jeu ou la révision de formule a changé.
//
// v2 est le seul modèle LUSR (ADR 0024) : la v1 est supprimée. Ces fonctions
// réutilisent le chemin de prod RunLUSRV2ShadowOwnerOnly, précédé d'un reset du
// watermark du joueur — exactement le pattern du backfill canonical,
// ici nommé et réutilisable.
package sync

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/skill"
)

// RecomputeLUSRCanonicalForPlayer rejoue le LUSR (v2) d'UN joueur sur TOUT son
// historique, sur un handle shared DÉJÀ TENU en écriture par le caller (mode épinglé :
// CLI, backfill, import). Voir RecomputeLUSRCanonicalWithAccess pour le contrat.
func RecomputeLUSRCanonicalForPlayer(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string,
	opts ...skill.ShadowOption) (int, error) {
	if sharedDB == nil || playerDB == nil {
		return 0, fmt.Errorf("RecomputeLUSRCanonicalForPlayer: nil DB")
	}
	return RecomputeLUSRCanonicalWithAccess(ctx, playerDB, NewPinnedSharedAccess(sharedDB), xuid, opts...)
}

// RecomputeLUSRCanonicalWithAccess rejoue le LUSR (v2) d'UN joueur sur TOUT son
// historique : reset de son watermark (sentinelle is_reset dans player_skill_state_v2,
// côté shared) puis RunLUSRV2ShadowOwnerOnly. Owner-only : ne touche que l'état de ce
// joueur. Les matchs is_excluded du joueur n'y entrent pas.
//
// Accès shared : le reset prend UNE rafale d'écriture courte (un INSERT), relâchée avant
// le replay ; le replay prend lui-même ses rafales bornées (au plus 50 matchs ou 2 s
// chacune) et sa sélection sous lecteur. L'écrivain n'est donc jamais tenu en continu —
// c'est le contrat des appelants de requête (MatchRecomputer) : un écrivain tenu fait
// répondre 503 aux lecteurs du site. En mode épinglé, tout se passe sur le handle tenu.
//
// À utiliser pour les rattrapages où des matchs ANCIENS sont insérés a posteriori
// (import OpenSpartan, backfill) ou retirés de la note (exclusion) et changent la chaîne
// LUSR : le chemin live incrémental les sauterait (watermark déjà avancé).
// RunLUSRV2ShadowOwnerOnly écrit la ligne canonique rating_type='LUSR' lue par l'UI
// (Stratégie C). Pur local, aucun appel API. Retourne le nombre de matchs traités.
//
// Si une écriture canonical échoue, le rejeu rend le nombre de matchs traités ET une erreur
// qui enveloppe skill.ErrCanonicalWriteHeld : des matchs restent sans note.
func RecomputeLUSRCanonicalWithAccess(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, xuid string,
	opts ...skill.ShadowOption) (int, error) {
	if shared == nil || playerDB == nil {
		return 0, fmt.Errorf("RecomputeLUSRCanonicalWithAccess: nil accès ou DB joueur")
	}
	if strings.TrimSpace(xuid) == "" {
		return 0, fmt.Errorf("RecomputeLUSRCanonicalWithAccess: xuid vide")
	}
	if err := resetLUSRWatermark(ctx, shared, xuid); err != nil {
		return 0, err
	}
	// Le rejeu complet n'a pas de cycle suivant : une écriture tenue doit remonter
	// (skill.ErrCanonicalWriteHeld), pas laisser croire à un rejeu complet.
	replayOpts := append(slices.Clone(opts), skill.WithErrorOnHeldWrites())
	n, err := RunLUSRV2ShadowOwnerOnly(ctx, playerDB, shared, xuid, replayOpts...)
	if err != nil {
		return n, fmt.Errorf("RecomputeLUSRCanonicalWithAccess replay: %w", err)
	}
	return n, nil
}

// yieldBetweenBursts rend le verrou de la base du joueur entre deux rafales d'écriture du rejeu des
// notes, puis le reprend avant la rafale suivante, en se rangeant derrière les écrivains qui
// attendaient (file d'arrivée de dblease) : la persistance des matchs du cycle et les écrivains
// courts passent pendant un long rejeu. Le tour de travail long reste tenu : aucun travail long
// qui prend le tour ne s'intercale (limite : playerhold.Hold). Chaque match s'écrit dans sa rafale,
// sous le verrou repris. Une reprise refusée arrête le rejeu (skill.WithBetweenBursts) : la suite
// n'est pas écrite, le verrou reste rendu et l'appelant ne range ni révision ni marque. Tenue nil :
// aucune cession.
func yieldBetweenBursts(h *playerhold.Hold) skill.ShadowOption {
	return skill.WithBetweenBursts(func(ctx context.Context) error {
		h.Yield(ctx, "lusr_between_bursts")
		return h.Resume(ctx, "lusr_burst")
	})
}

// resetLUSRWatermark pose, sous une rafale d'écriture courte, la sentinelle de reset du
// joueur. Append-only #23645 (Phase 2) : plus de DELETE WHERE xuid (vecteur ART sur
// PK + idx_pssv2). On INSÈRE une row sentinelle is_reset=TRUE par (xuid,
// playlist_group) existant ; la vue player_skill_state_v2_latest (WHERE NOT
// is_reset) masque alors le groupe → LoadState renvoie nil → le replay
// re-seed depuis les priors. L'horloge UTC canonique garantit written_at
// postérieur aux états précédents — et SEULEMENT elle : `now()` nu rendait un
// TIMESTAMPTZ coercé par le fuseau de SESSION, donc une sentinelle datée deux
// heures dans le futur à UTC+2. Elle gagnait alors l'arbitrage de
// player_skill_state_v2_latest contre les états UTC replayés dans la foulée,
// et masquait deux heures de recalcul (jumeau exact du défaut R1, lot S5).
// Si le joueur n'a aucun état, le SELECT est vide (no-op correct).
func resetLUSRWatermark(ctx context.Context, shared *SharedAccess, xuid string) error {
	sharedDB, release, err := shared.Write(ctx, "lusr_reset")
	if err != nil {
		return fmt.Errorf("RecomputeLUSRCanonicalWithAccess reset watermark: rafale shared: %w", err)
	}
	defer release()
	if _, err := sharedDB.ExecContext(ctx, `
		INSERT INTO player_skill_state_v2
			(xuid, playlist_group, mu, sigma, experience, written_at, is_reset)
		SELECT xuid, playlist_group, 0, 0, 0, CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP), TRUE
		FROM player_skill_state_v2_latest WHERE xuid = ?`, xuid); err != nil {
		return fmt.Errorf("RecomputeLUSRCanonicalWithAccess reset watermark: %w", err)
	}
	return nil
}

// MedalExploitOption est l'option de rejeu LUSR qui charge le score d'exploit médailles
// du joueur (difficulté des médailles de la metadata DB du titre, médailles gagnées de la
// base partagée) : 6e des 8 composantes écrites dans lusr_component_history. Tout appel du
// rejeu LUSR qui écrit en base joueur la passe ; sans elle la composante n'est jamais
// écrite (garde-rail : archlint/lusr_medal_exploit_option_test.go). Chargement
// best-effort : metadata absente ou illisible, composante à zéro, journalisé.
func MedalExploitOption(metadataDBPath, xuid string) skill.ShadowOption {
	return skill.WithMedalExploit(func(ctx context.Context, sharedDB *sql.DB) map[string]float64 {
		return loadMedalExploitMap(ctx, metadataDBPath, sharedDB, xuid)
	})
}

// ÉTAPE 1.585 du post-sync : les notes d'un joueur dont le temps de jeu a changé, ou dont la révision de formule
// rangée diffère de celle du binaire, sont rejouées UNE fois (ADR 0047, ADR 0050).
//
// La publication d'un rejeu et la reprise des durées changent le temps de jeu des joueurs d'un match, parfois
// de plus d'une minute ; les notes de performance et le LUSR se calculent par minute jouée, donc celles déjà
// rangées sont périmées. Le persisteur du coup d'envoi pose alors une marque par joueur concerné
// (`persist.ScoringReplayMarkKey`, dans le `sync_meta` de la base partagée) ; cette étape la lit.
//
// Le rejeu de cette étape est aussi le rejeu de révision : quand la révision rangée du joueur
// (`skill.SyncMetaScoringRevision`, `sync_meta` de sa base) diffère de `skill.ScoringRevision()`, l'étape rejoue
// même sans marque, puis range la révision. Le passage de démarrage lui laisse la place quand un cycle du
// joueur est en vol : le temps de jeu que ce cycle publie aurait périmé un recalcul fait avant lui.
//
// Les notes se rejouent en entier (la même passe que le rejeu d'une exclusion de match) pour TOUTES les marques
// accumulées, puis la révision est rangée si elle différait et la marque levée. Un rejeu en échec ou partiel
// ne range rien et laisse la marque : le post-sync suivant recommence.

// CompteurRejeuNotesPublication : joueurs dont les notes ont été rejouées par le post-sync, parce qu'un temps de
// jeu avait changé ou que leur révision de formule différait.
const CompteurRejeuNotesPublication = "scoring_replay_publication_total"

// readScoringReplayMark rend la valeur de la marque du joueur ; vide = aucune marque posée (ou levée).
func readScoringReplayMark(ctx context.Context, sharedDB *sql.DB, xuid string) (string, error) {
	var v sql.NullString
	err := sharedDB.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, persist.ScoringReplayMarkKey(xuid)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(v.String), nil
}

// hasPendingScoringReplay dit si le joueur a une marque posée : le post-sync complet doit alors tourner même
// sans nouveau match.
func hasPendingScoringReplay(ctx context.Context, sharedDB *sql.DB, xuid string) bool {
	v, err := readScoringReplayMark(ctx, sharedDB, xuid)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: marque de rejeu des notes illisible", "xuid", xuid, "err", err)
		return false
	}
	return v != ""
}

// hasStaleScoringRevision dit si la révision de formule rangée du joueur diffère de celle du binaire : le
// post-sync complet doit alors tourner même sans nouveau match et sans marque. Seuls les titres qui portent le
// LUSR sont concernés, comme le passage de démarrage. Une révision illisible ne déclenche rien : l'étape ne
// rejoue pas sur une lecture en échec, le passage de démarrage suivant reprend.
func (e *SyncEngine) hasStaleScoringRevision(ctx context.Context, playerDB *sql.DB) bool {
	if !slugHasLUSR(e.titleSlug) {
		return false
	}
	stored, err := readScoringRevision(ctx, playerDB)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: révision des formules rangée illisible, pas de rejeu de révision",
			"gamertag", e.gamertag, "err", err)
		return false
	}
	return stored != skill.ScoringRevision()
}

// runPendingScoringReplay rejoue les notes du joueur quand sa marque est posée ou que sa révision de formule
// diffère, puis range la révision et lève la marque. Rend 1 quand un rejeu complet a eu lieu. Les lectures de la
// base partagée passent par des segments courts : jamais un segment de lecture ouvert quand le rejeu demande
// une rafale d'écriture. Le rejeu du LUSR rend le verrou de la base du joueur entre ses rafales
// (yieldBetweenBursts) ; le `sync_meta` du joueur ne s'écrit qu'après un rejeu complet, verrou repris.
// hold nil : l'appelant tient le verrou pour toute l'étape.
func (e *SyncEngine) runPendingScoringReplay(ctx context.Context, playerDB *sql.DB, hold *playerhold.Hold, shared *SharedAccess, r *domain.PostSyncResult) int {
	ctx = ctxkeys.WithTitleSlug(e.pinTitle(ctx), e.titleSlug)
	var seen string
	e.withSharedRead(ctx, shared, r, "scoring_replay_mark", func(sharedDB *sql.DB) {
		v, err := readScoringReplayMark(ctx, sharedDB, e.xuid)
		if err != nil {
			slog.WarnContext(ctx, "post-sync: marque de rejeu des notes illisible", "gamertag", e.gamertag, "err", err)
			return
		}
		seen = v
	})
	staleRevision := e.hasStaleScoringRevision(ctx, playerDB)
	if seen == "" && !staleRevision {
		return 0
	}
	slog.InfoContext(ctx, "post-sync: notes périmées (temps de jeu changé ou révision des formules différente), rejeu complet",
		"gamertag", e.gamertag, "marque_posee_le", seen, "revision_differente", staleRevision)

	if !e.replayScores(ctx, playerDB, hold, shared, r) {
		return 0
	}
	if staleRevision {
		e.storeScoringRevision(ctx, playerDB)
	}
	if seen != "" {
		e.clearScoringReplayMark(ctx, shared, seen)
	}
	e.flushReadCaches(ctx)
	observability.IncCounterT(e.titleSlug, CompteurRejeuNotesPublication)
	return 1
}

// replayScores rejoue les notes de performance puis, pour un titre qui porte le LUSR, le LUSR ; rend true quand
// le rejeu a tourné en entier. Un échec ou un rejeu partiel est journalisé et rend false : ni la marque ni la
// révision ne bougent.
func (e *SyncEngine) replayScores(ctx context.Context, playerDB *sql.DB, hold *playerhold.Hold, shared *SharedAccess, r *domain.PostSyncResult) bool {
	// Le rejeu n'est réputé fait que s'il a réellement tourné : un segment de lecture refusé n'exécute pas la
	// closure, et ne laisse ni erreur ni preuve de passage.
	var perfErr error
	perfRan := false
	e.withSharedRead(ctx, shared, r, "scoring_replay_perf", func(sharedDB *sql.DB) {
		perfRan = true
		_, perfErr = batchComputePerformanceScores(ctx, playerDB, sharedDB, e.xuid,
			loadMedalExploitMap(ctx, e.metadataDBPath, sharedDB, e.xuid), true)
	})
	if !perfRan || perfErr != nil {
		slog.WarnContext(ctx, "post-sync: rejeu des notes de performance non fait ou échoué, marque et révision conservées",
			"gamertag", e.gamertag, "segment_ouvert", perfRan, "err", perfErr)
		if perfErr != nil {
			trackFatalErr(r, "scoring replay perf", perfErr)
		}
		return false
	}
	if !slugHasLUSR(e.titleSlug) {
		return true
	}
	var failed atomic.Int64
	_, err := RecomputeLUSRCanonicalWithAccess(ctx, playerDB, shared, e.xuid,
		MedalExploitOption(e.metadataDBPath, e.xuid), skill.WithMatchFailureCounter(&failed), yieldBetweenBursts(hold))
	// Une écriture de note tenue compte comme un match en échec : le rejeu est partiel, marque et révision restent.
	if n := failed.Load(); n > 0 || err != nil {
		slog.WarnContext(ctx, "post-sync: rejeu du LUSR incomplet, marque et révision conservées",
			"gamertag", e.gamertag, "matchs_en_echec", n, "err", err)
		return false
	}
	return true
}

// storeScoringRevision range la révision courante dans le `sync_meta` du joueur, par le chemin du passage de
// démarrage (`writeScoringRevision`). Un échec est journalisé : la révision reste différente, le rejeu se refera
// au post-sync suivant ou au démarrage suivant.
func (e *SyncEngine) storeScoringRevision(ctx context.Context, playerDB *sql.DB) {
	if err := writeScoringRevision(ctx, playerDB, skill.ScoringRevision()); err != nil {
		slog.WarnContext(ctx, "post-sync: révision des formules non rangée après le rejeu, rejeu à refaire",
			"gamertag", e.gamertag, "err", err)
	}
}

// clearScoringReplayMark lève la marque dans une rafale d'écriture courte ; un échec est journalisé (la marque
// reste, le rejeu se refera au post-sync suivant).
func (e *SyncEngine) clearScoringReplayMark(ctx context.Context, shared *SharedAccess, seen string) {
	wdb, release, err := shared.Write(ctx, "scoring_replay_mark")
	if err != nil {
		slog.WarnContext(ctx, "post-sync: levée de la marque de rejeu des notes impossible (writer shared), rejeu à refaire",
			"gamertag", e.gamertag, "err", err)
		return
	}
	defer release()
	if err := persist.NewKickoffPersister(wdb).ClearScoringReplay(ctx, e.xuid, seen); err != nil {
		slog.WarnContext(ctx, "post-sync: levée de la marque de rejeu des notes échouée, rejeu à refaire",
			"gamertag", e.gamertag, "err", err)
	}
}
