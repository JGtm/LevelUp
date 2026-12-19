// Package sync — engine_acquire.go : helpers d'acquisition writer lease+open.
//
// Extrait de engine.go (refactor 2026-05-21). Regroupe les helpers package-level
// AcquireSharedWriterStandalone / AcquireMetadataWriterStandalone + la méthode
// proxy e.acquireSharedWriter, qui centralisent la prise du dblease applicatif
// et l'ouverture RW des DBs shared et metadata.
//
// Contient aussi reopenForPostSync (réouverture des bases du post-sync de run() après la vidange de la
// file d'écriture, sous la tenue de la base du joueur) et deux petits gardes de contexte du moteur : pinTitle (titre du moteur posé sur le
// ctx des lecteurs de sync) et requireTokensUnlessCustomClient (client Halo exigé par les passes
// qui appellent l'API).
//
// Voir engine.go (struct SyncEngine) pour le contexte.
package sync

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/dblease"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/sync/playerhold"
)

// acquireSharedWriter retourne un *sql.DB RW sur shared + une fonction
// release à appeler via defer. Prend en charge le dblease applicatif des
// deux côtés — le caller n'a JAMAIS à prendre `dblease.KindSharedMatches`
// lui-même.
//
//   - Mode B-swap (e.sharedProvider != nil) : appelle Provider.AcquireWriter
//     qui déclenche le mécanisme PreSwap → pool DETACH → OpenReadWrite →
//     RWToRO → pool re-ATTACH. Le Provider prend le dblease en interne
//     (provider.go:231). Le release ferme RW et orchestre le retour en RO.
//   - Mode legacy (e.sharedProvider == nil) : prend explicitement le dblease
//     puis OpenSharedDB direct. Le release ferme le handle ET libère le
//     dblease. Pas de coordination avec le pool — bug "different configuration"
//     reste théoriquement possible (avant le sprint B1).
//
// Sprint B1 commit 11b : centralisation de la prise du dblease. Évite que
// les call sites (run, RunBackfill*) re-prennent le dblease eux-mêmes et
// causent un deadlock auto en mode Provider (sync.Mutex non-réentrant).
func (e *SyncEngine) acquireSharedWriter(ctx context.Context) (*sql.DB, func(), error) {
	return AcquireSharedWriterStandalone(ctx, e.sharedProvider, e.sharedDBPath)
}

// AcquireSharedWriterStandalone est la variante package-level utilisable par
// les fonctions sync qui ne vivent pas sur *SyncEngine (RecomputeIsWithFriends,
// RecalculatePlayerSessions, MatchRecomputer). Même contrat que la méthode
// e.acquireSharedWriter — voir sa godoc.
//
// provider peut être nil : alors fallback legacy (dblease + OpenSharedDB).
// Sprint B1 commit 13b : extraction de l'helper pour migrer les fonctions
// package-level vers le Provider sans dupliquer la logique conditional.
func AcquireSharedWriterStandalone(
	ctx context.Context,
	provider sharedprovider.Provider,
	sharedDBPath string,
) (*sql.DB, func(), error) {
	if provider != nil {
		w, err := provider.AcquireWriter(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("AcquireSharedWriterStandalone via Provider: %w", err)
		}
		return w.DB(), w.Release, nil
	}
	// Mode legacy : prendre le dblease APPLICATIF pour sérialiser les writers
	// concurrents (sans Provider, rien d'autre ne le ferait).
	lease, err := dblease.AcquireWriterCtx(ctx, nil, sharedDBPath, dblease.KindSharedMatches)
	if err != nil {
		return nil, nil, fmt.Errorf("AcquireSharedWriterStandalone legacy lease: %w", err)
	}
	handle, err := OpenSharedDB(sharedDBPath)
	if err != nil {
		lease.Release()
		return nil, nil, fmt.Errorf("AcquireSharedWriterStandalone legacy open: %w", err)
	}
	return handle.SQLDb(), func() {
		_ = handle.Close()
		lease.Release()
	}, nil
}

// acquireSharedReaderStandalone retourne un *sql.DB en LECTURE sur shared + sa fonction
// release (à appeler via defer). C'est le chemin des calculs qui lisent la base partagée
// et n'écrivent qu'en base joueur : aucune bascule en écriture, aucun lease writer.
//
//   - provider != nil : Provider.Get (lecteur en vol, coordonné avec les swaps du sync) ;
//   - provider == nil : OpenReadForQuery, qui réutilise le handle déjà tenu par le process
//     ou ouvre en lecture seule (jamais un OpenReadOnly forcé sur un fichier tenu en RW).
func acquireSharedReaderStandalone(
	ctx context.Context,
	provider sharedprovider.Provider,
	sharedDBPath string,
) (*sql.DB, func(), error) {
	if provider != nil {
		db, release, err := provider.Get(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("acquireSharedReaderStandalone via Provider: %w", err)
		}
		return db, release, nil
	}
	db, release, err := duckdbpkg.OpenReadForQuery(sharedDBPath)
	if err != nil {
		return nil, nil, fmt.Errorf("acquireSharedReaderStandalone legacy open: %w", err)
	}
	return db, release, nil
}

// AcquireMetadataWriterStandalone est la variante package-level pour metadata.duckdb.
// Prend le lease applicatif (Kind=Metadata) + ouvre via le pool process-level
// (OpenReadWriteShared). Utilisée par les services qui n'ont pas accès à un
// *PlayerDB struct et doivent écrire metadata.duckdb (post-import citations).
//
// Retourne (*sql.DB, releaseFunc, error). Le release ferme le handle ET libère
// le lease — caller via defer.
//
// Sprint chore/ci-stabilization 2026-05-20 : respecte ADR 0013 (pas d'OpenReadWrite
// direct depuis service/handlers).
func AcquireMetadataWriterStandalone(ctx context.Context, metadataPath string) (*sql.DB, func(), error) {
	lease, err := dblease.AcquireWriterCtx(ctx, nil, metadataPath, dblease.KindMetadata)
	if err != nil {
		return nil, nil, fmt.Errorf("AcquireMetadataWriterStandalone lease: %w", err)
	}
	handle, err := duckdbpkg.OpenReadWriteShared(metadataPath)
	if err != nil {
		lease.Release()
		return nil, nil, fmt.Errorf("AcquireMetadataWriterStandalone open: %w", err)
	}
	return handle.SQLDb(), func() {
		_ = handle.Close()
		lease.Release()
	}, nil
}

// requireTokensUnlessCustomClient : les passes qui appellent l API Halo ont besoin SOIT du
// client personnalisé posé par SetCustomClient (client poolé : les tokens vivent dans le
// pool), SOIT des tokens Halo du joueur. Exiger les tokens du joueur alors qu un client
// poolé est posé cassait `backfill --csr` / `--shared-csr` pour TOUS les joueurs depuis que
// la CLI construit ses moteurs par le pool (revue adversariale du 2026-09-16, P0). Le
// message ne parle plus de « re-login » : un token absent ne se répare pas par une
// re-capture (ADR 0023).
func (e *SyncEngine) requireTokensUnlessCustomClient(op string) error {
	if e.customClient != nil {
		return nil
	}
	if e.tokens == nil || e.tokens.SpartanToken == "" {
		return fmt.Errorf("%s: aucun client Halo — ni client poolé (SetCustomClient), ni tokens du joueur", op)
	}
	return nil
}

// pinTitle pose sur le ctx le titre du MOTEUR (celui de ses bases ouvertes), jamais celui d'un ctx
// entrant : les lecteurs de sync qui excluent la Campagne le lisent (analysis.SQLExcludeCampaign
// ByMatchIDCtx), et un ctx sans titre, ou portant un autre titre (onglet admin, header
// X-LevelUp-Title), ne doit pas décider de ce qui s'exclut d'une base d'un autre titre.
func (e *SyncEngine) pinTitle(ctx context.Context) context.Context {
	return ctxkeys.WithTitleSlug(ctx, e.titleSlug)
}

// SharedWriterAcquirer prend un segment d'ÉCRITURE shared court : la base, et la fonction qui la rend.
type SharedWriterAcquirer func(ctx context.Context) (*sql.DB, func(), error)

// NewSharedWriterAcquirer construit l'acquisition d'un writer shared de la base située à sharedDBPath, nommé
// `label` dans les journaux du lease et bornée par budget (une attente qui le dépasse échoue). Nil quand
// provider est nil : rien ne peut écrire.
func NewSharedWriterAcquirer(provider sharedprovider.Provider, sharedDBPath, label string, budget time.Duration) SharedWriterAcquirer {
	if provider == nil {
		return nil
	}
	return func(ctx context.Context) (*sql.DB, func(), error) {
		acquireCtx, cancel := context.WithTimeout(ctx, budget)
		defer cancel()
		return AcquireSharedWriterStandalone(ctxkeys.WithDBWriterLabel(acquireCtx, label), provider, sharedDBPath)
	}
}

// postDrainHandles : bases du pipeline post-sync rouvertes après la vidange de la file.
// playerDB nil = post-sync sauté (base, tenue du joueur ou writer partagé indisponible).
type postDrainHandles struct {
	playerDB     *sql.DB
	hold         *playerhold.Hold
	shared       *SharedAccess
	pinnedShared *sql.DB // writer partagé tenu pour tout le post-sync (chemin sans fournisseur)
}

// reopenForPostSync rouvre la base du joueur, prend sa tenue (tour de travail long + verrou
// d'écriture, playerhold.Acquire), puis l'accès à la base partagée. Rend aussi la fonction qui
// libère tout, dans l'ordre inverse des prises ; elle est toujours non nulle.
//
// Invariant : AUCUN post-sync ne tourne sans le verrou de la base du joueur. Une tenue refusée
// (contexte fini) est un échec net : journalisée en erreur, comptée (playerhold.CounterRefused),
// inscrite dans les erreurs du résultat comme une reprise refusée dans le pipeline (statut
// partial_success ou failure), et la base joueur rendue est nil — le post-sync est sauté, rien
// n'est écrit. Ordre des prises : joueur puis partagée, le même qu'en tête de
// run() et que le recalcul des notes.
func (e *SyncEngine) reopenForPostSync(ctx context.Context, result *domain.SyncResult) (postDrainHandles, func()) {
	var closers []func()
	closeAll := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
	}
	postPH, phErr := OpenPlayerDB(e.playerDBPath)
	if phErr != nil {
		slog.WarnContext(ctx, "sync: post-drain OpenPlayerDB echoue — post-sync skippe",
			"gamertag", e.gamertag, "err", phErr)
		return postDrainHandles{}, closeAll
	}
	closers = append(closers, func() {
		if err := postPH.Close(); err != nil {
			slog.WarnContext(ctx, "sync: post-drain fermeture de la base joueur échouée",
				"gamertag", e.gamertag, "err", err)
		}
	})

	// Avec provider : PAS d'acquisition writer upfront — le pipeline post-sync ouvre des segments
	// Read RO et des bursts Write courts (labels sync_v1_postsync/<étape>). Cet accès sert aussi la
	// réconciliation en lecture de run() quand le post-sync est sauté.
	var burst *SharedAccess
	if e.sharedProvider != nil {
		burst = NewBurstSharedAccess(
			func(c context.Context) (*sql.DB, func(), error) { return e.acquireSharedWriter(c) },
			e.sharedProvider.Get,
			"sync_v1_postsync")
	}

	hold, holdErr := playerhold.Acquire(ctx, e.playerDBPath, "post_sync")
	if holdErr != nil {
		slog.ErrorContext(ctx, "sync: post-drain verrou de la base joueur refusé — post-sync sauté, rien n'est écrit",
			"gamertag", e.gamertag, "err", holdErr)
		result.AddError(fmt.Sprintf("post-sync player write lease (post_drain): %v", holdErr))
		return postDrainHandles{shared: burst}, closeAll
	}
	closers = append(closers, hold.Release)
	if burst != nil {
		return postDrainHandles{playerDB: postPH.SQLDb(), hold: hold, shared: burst}, closeAll
	}

	// Sans provider (outils en ligne de commande, tests) : chemin pinned (writer partagé tenu
	// pendant tout le post-sync). Une attente > 1 s signale une sérialisation des post-syncs.
	leaseStart := time.Now()
	postSDB, postRls, sErr := e.acquireSharedWriter(ctxkeys.WithDBWriterLabel(ctx, "sync_v1_postsync"))
	leaseWaitMs := time.Since(leaseStart).Milliseconds()
	if sErr != nil {
		slog.WarnContext(ctx, "sync: post-drain acquireSharedWriter echoue — post-sync skippe",
			"gamertag", e.gamertag, "err", sErr, "lease_wait_ms", leaseWaitMs)
		return postDrainHandles{}, closeAll
	}
	closers = append(closers, postRls)
	if leaseWaitMs > 1000 {
		slog.WarnContext(ctx, "sync: post-drain shared lease wait > 1s — serialisation post-sync",
			"gamertag", e.gamertag, "lease_wait_ms", leaseWaitMs)
	}
	return postDrainHandles{
		playerDB: postPH.SQLDb(), hold: hold, shared: NewPinnedSharedAccess(postSDB), pinnedShared: postSDB,
	}, closeAll
}

// ── Notes de performance par rafales d'écriture ────────────────────────────────────────────

// perfRun : les entrées d'un calcul des notes de performance d'un joueur.
type perfRun struct {
	xuid  string
	medal map[string]float64
	force bool
	// avantEcriture, quand il n'est pas nil, est appelé avant chaque écriture de la base du joueur ; il peut
	// rendre l'accès à la base partagée et reprendre le verrou du joueur. Une erreur arrête le calcul : rien
	// n'est écrit. Idempotent : appelé plus d'une fois par calcul.
	avantEcriture func(ctx context.Context) error
}

// ecrire appelle avantEcriture s'il existe.
func (r perfRun) ecrire(ctx context.Context) error {
	if r.avantEcriture == nil {
		return nil
	}
	return r.avantEcriture(ctx)
}

// BatchComputePerformanceScores calcule les notes de performance du joueur sur un handle partagé et un
// handle joueur déjà tenus par l'appelant (voir batchComputePerformanceScores).
func BatchComputePerformanceScores(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string, force bool) (int, error) {
	return batchComputePerformanceScores(ctx, playerDB, sharedDB, xuid, nil, force)
}

// ErreurLectureShared : la base partagée n'a pas pu être ouverte en lecture pour une étape. L'appelant la
// reconnaît par errors.As pour nommer l'étape ; le texte est celui de la cause.
type ErreurLectureShared struct{ Err error }

func (e *ErreurLectureShared) Error() string { return e.Err.Error() }
func (e *ErreurLectureShared) Unwrap() error { return e.Err }

// PerfScoresEntreRafales : les entrées du calcul des notes de performance d'un joueur dont le verrou
// d'écriture est tenu par Hold.
type PerfScoresEntreRafales struct {
	Provider   sharedprovider.Provider // nil : lecture du fichier partagé par OpenReadForQuery
	SharedPath string
	PlayerDB   *sql.DB
	Hold       *playerhold.Hold // tenue du verrou du joueur, prise par l'appelant ; rendue par lui à la fin
	Xuid       string
	Force      bool
}

// ComputePerformanceScoresEntreRafales calcule les notes de performance en rendant le verrou du joueur pendant
// la lecture et le calcul, qui n'écrivent pas sa base : un autre écrivain passe pendant ce temps. Le verrou est
// repris, derrière ceux qui attendaient, pour la seule rafale d'écriture (notes, puis nettoyage des notes
// orphelines) ; la base partagée est alors déjà rendue, ce qui garde l'ordre de prise (verrou du joueur, puis
// base partagée) et évite l'attente croisée. Une reprise refusée n'écrit rien et rend l'erreur.
func ComputePerformanceScoresEntreRafales(ctx context.Context, in PerfScoresEntreRafales) (int, error) {
	in.Hold.Yield(ctx, "perf_scores_lecture")
	shared, release, err := acquireSharedReaderStandalone(ctx, in.Provider, in.SharedPath)
	if err != nil {
		return 0, &ErreurLectureShared{Err: err}
	}
	rendre := sync.OnceFunc(release)
	defer rendre()
	return runPerfBatch(ctx, in.PlayerDB, shared, perfRun{
		xuid: in.Xuid, force: in.Force,
		avantEcriture: func(ctx context.Context) error {
			rendre()
			return in.Hold.Resume(ctx, "perf_scores_ecriture")
		},
	})
}

// perfUpdate : la note et la chaîne d'un match, accumulées en mémoire avant l'écriture.
type perfUpdate struct {
	MatchID string
	Score   float64
	Chain   string
}

// flushPerfUpdates écrit les notes accumulées en une instruction (PostSyncEnrichmentPersister, ADR 0019).
func flushPerfUpdates(ctx context.Context, playerDB *sql.DB, updates []perfUpdate) error {
	rows := make([]persist.EnrichmentMultiColumnUpdate, 0, len(updates))
	for _, u := range updates {
		rows = append(rows, persist.EnrichmentMultiColumnUpdate{
			MatchID: u.MatchID,
			Fields:  map[string]any{"performance_score": u.Score, "performance_chain": u.Chain},
		})
	}
	if _, err := persist.NewPostSyncEnrichmentPersister(playerDB).BatchUpdateMulti(ctx, rows); err != nil {
		slog.ErrorContext(ctx, "batchComputePerformanceScores: BatchUpdateMulti échoué", "batch_size", len(rows), "err", err)
		return fmt.Errorf("batchComputePerformanceScores: écriture des notes: %w", err)
	}
	return nil
}

// relireSousVerrou relit, sous le verrou du joueur repris, ce qui décide des écritures : les matchs exclus et les
// notes stockées. Une note calculée pour un match exclu depuis est écartée (dropped) et le match sort de
// l'ensemble qualifié, donc la passe de nettoyage annule sa note stockée.
func relireSousVerrou(ctx context.Context, playerDB *sql.DB, xuid string, pending []perfUpdate, qualified map[string]struct{}) (
	kept []perfUpdate, excluded map[string]bool, scored map[string]string, dropped int, err error,
) {
	if excluded, err = loadExcludedMatchIDs(ctx, playerDB); err != nil {
		return nil, nil, nil, 0, err
	}
	kept = pending[:0]
	for _, u := range pending {
		if excluded[u.MatchID] {
			delete(qualified, u.MatchID)
			dropped++
			continue
		}
		kept = append(kept, u)
	}
	for id := range excluded {
		delete(qualified, id)
	}
	return kept, excluded, loadScoredPerfChains(ctx, playerDB, xuid), dropped, nil
}
