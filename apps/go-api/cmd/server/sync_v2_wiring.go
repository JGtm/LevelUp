// Package main — sync_v2_wiring.go : construction du CycleOrchestrator V2
// (ADR 0027 D6.5). Isolé dans son propre fichier pour faciliter la
// suppression au D8 cleanup (rm sync_v2_wiring.go + 1 if-block dans main.go).
//
// Le câblage est défensif : retourne nil si une dépendance manque ; le
// scheduler.shouldUseV2() ne retournera pas true tant que l'orchestrator
// n'est pas câblé, donc V1 reste actif par défaut.
//
// T1 (audit defaultRunnerFactory) : engineFactory mirror EXACT des
// options câblées par scheduler.defaultRunnerFactory pour garantir la
// parité runtime V1↔V2 sur le post-sync (sessions, achievements,
// progression V2, media scan, etc.).
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/auth/pool"
	"levelup/go-api/internal/platform/dblease"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/friendstore"
	settingsplatform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/playerresolve"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/replayartifacts"
	"levelup/go-api/internal/sync/snapshot"
	syncv2 "levelup/go-api/internal/sync/v2"
)

// SyncV2WiringDeps regroupe les dépendances brutes nécessaires à V2.
// Construit dans main.go ; passé à buildSyncV2Orchestrator.
//
// Cohérence forte avec defaultRunnerFactory (scheduler/auto_sync.go:200)
// — toute nouvelle option WithX sur SyncEngine doit être ajoutée ici
// ET dans engineFactory ci-dessous pour préserver la parité V1↔V2.
type SyncV2WiringDeps struct {
	Cfg           *config.AppConfig
	PathResolver  *titlePkg.PathResolver
	TitleSlug     string
	TokenPool     pool.Pool
	BatchQueue    *persist.BatchQueue
	MetaDB        *sql.DB
	SharedDB      *sql.DB
	TokenProvider auth.TokenProvider
	Settings      *settingsplatform.Store  // pour MediaScanHook + rejeux
	Friends       *friendstore.FriendStore // amis PAR JOUEUR (FriendsLoader du cycle)
	// PostSyncRunner : nouveautés d'après synchronisation de chaque joueur (deltas, progression, coach),
	// appelées par l'orchestrateur (WithPostSyncDeltas) : le cycle ne passe pas par SyncEngine.run.
	PostSyncRunner port.PostSyncRunner
	// PrestigeHook (optionnel) ré-évalue les défis Prestige actifs après le post-sync
	// de chaque joueur (Phase 6). = PrestigeBundle.RunPostSync. Nil → no-op.
	PrestigeHook func(ctx context.Context, playerSlug, titleSlug string)
	// ReplayEnqueue (optionnel) met la construction d'un rejeu dans la file durable
	// (= ServiceRegistry.EnqueueReplayBuild). Nil → le placement « worker » dégrade
	// en « aucune construction », journalisé.
	ReplayEnqueue replayartifacts.EnqueueFunc
}

// buildSyncV2Orchestrator construit l'orchestrator V2 avec ses 6
// dépendances réelles (V1-bridge). Retourne nil si une dépendance
// critique manque (le scheduler tombera en V1).
//
// Pour D8 cleanup : supprimer ce fichier + le bloc if-call dans main.go.
func buildSyncV2Orchestrator(deps SyncV2WiringDeps) syncv2.CycleOrchestrator {
	if deps.TokenPool == nil || deps.BatchQueue == nil {
		slog.Warn("sync.v2 wiring: pool ou queue absente → orchestrator non câblé")
		return nil
	}

	// getSharedDB retourne la connexion shared courante via le cache process-wide.
	// Appelé à l'instant T (persister V2, LoadKnown en mode legacy ou pendant une écriture : la
	// connexion RW de l'écrivain) — après chaque swap provider
	// RO→RW→RO, LookupCachedDB retourne la connexion fraîche rouverte en RO.
	// Évite le pointeur fixe capturé au boot (deps.SharedDB) qui devient stale
	// après le premier cycle (le swap ferme l'ancienne *sql.DB).
	sharedPath := deps.PathResolver.SharedDBPath(deps.TitleSlug)
	getSharedDB := func() *sql.DB {
		if cached, ok := duckdbpkg.LookupCachedDB(sharedPath); ok {
			return cached.SQLDb()
		}
		return nil
	}

	// Adapter KnownLoader : lit les match_ids connus et l'état de l'historique dans la stats.duckdb
	// du joueur (lecture pure), par le handle que partage l'écrivain du processus
	// (OpenPlayerReadForQuery : référence prise sur le handle en cache, sinon ouverture dans la
	// configuration de l'écrivain). Une ouverture en lecture seule faisait échouer le worker de la
	// file, qui rejoue son journal pendant la découverte (« different configuration »), et un handle
	// RW emprunté sans référence se fermait sous la lecture (« database is closed »).
	playerDBOpenerRO := func(_ context.Context, gamertag string) (*sql.DB, func(), error) {
		path := deps.PathResolver.PlayerDBPath(deps.TitleSlug, gamertag)
		return duckdbpkg.OpenPlayerReadForQuery(path)
	}
	knownLoader := syncv2.NewKnownLoader(playerDBOpenerRO, knownSetSharedBorrower(deps, getSharedDB))

	// CRITIQUE — Adapter PostSyncRunner : ouvre la stats.duckdb du joueur
	// en READ-WRITE car les heals post-sync UPDATE/INSERT sur 14+ tables
	// (sessions, performance_chain, engagement_*, citations, dominance_flag,
	// achievements, etc.). Bug observé 2026-05-25 19:41 : utiliser le
	// playerDBOpenerRO ici causait des ERROR "Cannot execute UPDATE on
	// database attached in read-only mode" qui silencieusement perdaient
	// toutes les écritures post-sync.
	// Deux ouvreurs RW : celui du post-sync prend la tenue du joueur (tour de travail long + verrou
	// que le pipeline rend pendant ses étapes film) ; celui de l'historique tient le verrou jusqu'à la
	// fermeture (écriture courte).
	postSyncOpener := postSyncPlayerOpener(deps.PathResolver, deps.TitleSlug)
	playerDBOpenerRW := historyPlayerOpener(deps.PathResolver, deps.TitleSlug)

	// HaloClient factory : pinned client par joueur via pool.
	clientFactory := func(gamertag, xuid string) syncv2.HaloClient {
		c := syncpkg.NewPooledHaloClient(deps.TokenPool, 0).WithOwner(gamertag)
		return c
	}
	matchListProvider := syncv2.NewMatchListProvider(clientFactory, "matchmaking", 25, 20)
	sharedFetcher := syncv2.NewSharedMatchFetcher(clientFactory)
	playerEnrFetcher := syncv2.NewPlayerEnrichmentFetcher()

	// playerBySlug est passé via CycleBatch.PlayerBySlug (renseigné par
	// l'orchestrator à chaque cycle).
	persister := buildCyclePersister(deps, getSharedDB)

	// RC-A fix (2026-06-01) : le PostSyncRunner doit acquérir le shared en
	// READ-WRITE (writer provider), pas le handle RO caché via getSharedDB. Les
	// heals events/skill/weapon/registry post-sync écrivent dans shared ; avec le
	// handle RO, toutes ces écritures échouaient "attached in read-only mode"
	// (silencieusement avant le fail-fast Phase 1a). Même classe de bug que le fix
	// player DB RO→RW du 2026-05-25, jamais corrigé côté shared.
	//
	// AcquireSharedWriterStandalone route via deps.Cfg.SharedProvider.AcquireWriter
	// (B-swap) ou OpenSharedDB legacy. Le release rend le writer (RW→RO).
	acquireSharedRW := func(ctx context.Context) (*sql.DB, func(), error) {
		// Étape 0 attribution : le post-sync V2 est le principal détenteur de la
		// fenêtre RW. Le label le rend mesurable (carte admin + watchdog).
		//
		// IfAbsent (et pas WithDBWriterLabel nu) : en mode bursts, l'appelant est
		// SharedAccess.Write, qui a DÉJÀ posé le label fin "sync_v2_postsync/<step>"
		// (weapons, events, psa_aliases). Écraser ici ramenait les 3 étapes sous le
		// même label grossier — les WARN watchdog prod n'attribuaient plus la
		// fenêtre à l'étape fautive. Un appel sans label reçoit le label de base.
		ctx = ctxkeys.WithDBWriterLabelIfAbsent(ctx, "sync_v2_postsync")
		return syncpkg.AcquireSharedWriterStandalone(ctx, deps.Cfg.SharedProvider, sharedPath)
	}

	// PostSyncRunner. CRITIQUE : postSyncOpener (RW, pas RO) + acquireSharedRW (pas
	// getSharedDB RO).
	engineFactory := buildSyncEngineFactoryParityComplete(deps)
	postSyncRunner := syncv2.NewPostSyncRunner(engineFactory, postSyncOpener, acquireSharedRW, clientFactory)
	// Lecteur RO du shared (provider.Get, avec release) pour les segments Read du
	// pipeline en mode bursts. Sans provider, les lectures retombent sur des bursts
	// Write.
	if deps.Cfg.SharedProvider != nil {
		postSyncRunner = postSyncRunner.WithSharedReader(deps.Cfg.SharedProvider.Get)
	}

	// Phase 6bis — producteur de snapshot immuable (durabilité / lecture découplée du
	// B-swap). Inconditionnel et best-effort : un échec de cut n'invalide pas le cycle.
	// Le cutter ouvre shared + player DB en RO via OpenReadForQuery (handle cached), donc
	// hors fenêtre RW (cut déclenché après libération du write-lease post-sync).
	keep := 0 // 0 → défaut appliqué par NewSnapshotCutter
	if v := os.Getenv("LEVELUP_SNAPSHOT_KEEP"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			keep = n
		}
	}
	snapshotCutter := snapshot.NewSnapshotCutter(deps.PathResolver, keep)

	return syncv2.NewCycleOrchestrator(
		knownLoader,
		matchListProvider,
		sharedFetcher,
		playerEnrFetcher,
		persister,
		postSyncRunner,
		syncv2.CycleConfig{},
	).WithSnapshotProducer(snapshotCutter).
		WithHistoryWriter(playerDBOpenerRW).
		WithPrestigeHook(deps.PrestigeHook).
		WithPostSyncDeltas(deps.PostSyncRunner)
}

// knownSetSharedBorrower rend l'emprunt de la base partagée de l'ensemble connu (cf.
// syncv2.SharedBorrower) : provider B-swap du titre — emprunt suivi en RO, connexion de
// l'écrivain pendant une écriture, attente bornée pendant une bascule. Sans provider
// (kill-switch legacy) : connexion en cache, aucune bascule dans le process.
func knownSetSharedBorrower(deps SyncV2WiringDeps, cached func() *sql.DB) syncv2.SharedDBAcquirer {
	reader := playerresolve.SharedReaderForTitle(deps.Cfg, deps.TitleSlug)
	src, ok := reader.(syncv2.SharedSwapSource)
	if reader != nil && !ok {
		slog.Warn("sync.v2 wiring: lecteur partagé sans état de bascule — ensemble connu lu sur la connexion en cache",
			"titleSlug", deps.TitleSlug, "reader", fmt.Sprintf("%T", reader))
	}
	return syncv2.SharedBorrower(src, cached)
}

// buildSyncEngineFactoryParityComplete construit un SyncEngineFactory
// qui mirror EXACTEMENT scheduler.defaultRunnerFactory (auto_sync.go:204).
//
// Garantit la parité runtime V1↔V2 sur le post-sync :
//   - WithSharedProvider (mode B-swap si activé)
//   - WithFriendsLoader (recalcul sessions / is_with_friends)
//   - SetCustomClient (pool token pinned)
//   - WithMediaScanHook (indexation captures)
//   - WithBatchPersistMode + WithBatchQueue (path INSERT-only Phase 2.3)
//   - WithCSRSeasonID (CSR snapshot)
//
// CRITIQUE : toute modification de defaultRunnerFactory doit être
// répliquée ICI sous peine de divergence runtime V1↔V2.
func buildSyncEngineFactoryParityComplete(deps SyncV2WiringDeps) syncv2.SyncEngineFactory {
	return func(ctx context.Context, p syncv2.PlayerProfile) (*syncpkg.SyncEngine, error) {
		// FAIL-LOUD — UNE SEULE SOURCE DE TITRE (C.2, 2026-09-13).
		//
		// Le cycle ouvre TOUS ses handles sur deps.TitleSlug (shared, player x2,
		// persister batch) ; construire le moteur sur le titre du PROFIL
		// donnait au moteur les bases d'un titre et la sémantique d'un autre. C'est
		// la chaîne causale exacte de la corruption LUSR h5_arena du 2026-06-26
		// (4 joueurs déclarés sous deux titres → passe « profil halo_5 » sur les
		// bases halo_infinite). La partition livesync.HandlesTitle (b30eb9fe5) ferme le CHEMIN de juin,
		// pas la CLASSE : un titre piloté par le SyncEngine la traverserait.
		//
		// Refus bruyant et non destructeur : le profil remonte `failed` dans le
		// CycleResult. Slug vide = défaut historique accepté (NewSyncEngineForTitle
		// retombe sur DefaultSlug) ; deps.TitleSlug est toujours résolu (main.go:376).
		if p.TitleSlug != "" && p.TitleSlug != deps.TitleSlug {
			err := fmt.Errorf("sync.v2: profil %q du titre %q soumis au cycle du titre %q — "+
				"les handles DB sont ceux du cycle, refus (corruption LUSR h5_arena 2026-06-26)",
				p.Gamertag, p.TitleSlug, deps.TitleSlug)
			slog.ErrorContext(ctx, "sync.v2: profil d'un titre étranger refusé au câblage",
				"event", "sync.v2.foreign_title_profile",
				"gamertag", p.Gamertag, "profile_title", p.TitleSlug, "cycle_title", deps.TitleSlug,
				"err", err)
			return nil, err
		}
		// Le moteur est construit sur le titre du CYCLE — la même source que les
		// handles ci-dessus. Le titre du profil n'est plus qu'un garde (ci-dessus) :
		// ratchet TestSyncV2WiringHasSingleTitleSource.
		engine := syncpkg.NewSyncEngineForTitle(deps.Cfg.RepoRoot, deps.TitleSlug, p.Gamertag, p.XUID, &domain.HaloTokens{}, deps.TokenProvider)

		// 1. SharedProvider du titre (B-swap)
		if deps.Cfg.SharedProvider != nil {
			engine.WithSharedProvider(deps.Cfg.SharedProvider)
		}

		// 2. FriendsLoader (sessions auto-recompute is_with_friends) — amis DU
		// JOUEUR du profil câblé, pas de l'instance.
		if deps.Friends != nil && p.XUID != "" {
			xuid := p.XUID
			engine.WithFriendsLoader(func() ([]string, error) {
				return deps.Friends.Get(xuid)
			})
		}
		// 2a. Règle de découpage en sessions du titre du cycle (la même que le recalcul
		// complet). Sans store de réglages : règle par défaut, journalisée à chaque cycle.
		engine.WithSessionOptionsLoader(settingsplatform.SessionOptionsLoader(deps.Settings, deps.Cfg.TitleSettingsPath(deps.TitleSlug)))

		// 2b. Fil de l'eau des artefacts de rejeu 2D (lot 6 v7.5). Le hook s'installe
		// toujours ; c'est LUI qui décide (construire ici / mettre en file / rien),
		// d'après replay_build_location relu à chaque cycle. Parité avec
		// scheduler.BuildEngine.
		if deps.Settings != nil {
			engine.WithReplayArtifacts(replayartifacts.NewHook(deps.Cfg, deps.Settings, deps.ReplayEnqueue))
		}

		// 3. Custom client pinned via pool
		if deps.TokenPool != nil {
			pooledClient := syncpkg.NewPooledHaloClient(deps.TokenPool, 0).WithOwner(p.Gamertag)
			engine.SetCustomClient(pooledClient)
		}

		// 4. Nouveautés d'après synchronisation : pas sur le moteur (le cycle n'appelle pas SyncEngine.run),
		// câblées sur l'orchestrateur (WithPostSyncDeltas, buildSyncV2Orchestrator).

		// 5. MediaScanHook (indexation captures post-sync)
		if deps.Settings != nil {
			engine.WithMediaScanHook(service.NewLiveMediaScanHook(deps.Cfg, deps.Settings, p.Gamertag))
		}

		// 6. BatchQueue async (Phase 4.9 — INSERT-only via WAL + worker). Le batch
		// INSERT-only est le seul chemin d'écriture depuis D1b ; seul le layer async
		// reste optionnel via LEVELUP_PERSIST_BATCH_ASYNC (cf. main.go pour le
		// cycle de vie du kill-switch).
		if deps.BatchQueue != nil && deps.Cfg.PersistBatchAsync {
			engine.WithBatchQueue(deps.BatchQueue)
		}

		// 7. CSRSeasonID (CSR snapshot post-sync)
		if deps.Cfg.CurrentCSRSeasonID != "" {
			engine.WithCSRSeasonID(deps.Cfg.CurrentCSRSeasonID)
		}

		return engine, nil
	}
}

// buildCyclePersister construit le persister du cycle V2. Résolution autonome des noms
// d'assets au sync V2 (primary write) : le POOL UNIFIÉ (deps.TokenPool, la même source que
// tous les syncs) — GameCMS exige un token ; écriture asset_translations via le handle
// metadata RW partagé (deps.MetaDB). Amis par joueur : is_with_friends est posé dès le premier
// écrit (sans quoi le match s'affiche « Solo » jusqu'au post-sync), avec la même source que le
// FriendsLoader du moteur et l'emprunt de la base partagée de la découverte.
func buildCyclePersister(deps SyncV2WiringDeps, getSharedDB func() *sql.DB) syncv2.CycleBatchPersister {
	persister := syncv2.NewCycleBatchPersister(deps.TitleSlug, deps.BatchQueue, 0,
		deps.MetaDB, deps.TokenPool, getSharedDB)
	if deps.Friends != nil {
		persister = syncv2.WithFriendsSource(persister, deps.Friends.Get, knownSetSharedBorrower(deps, getSharedDB))
	}
	return persister
}

// postSyncPlayerOpener ouvre la base joueur du post-sync V2 en READ-WRITE et prend sa TENUE
// (playerhold.Acquire) : tour de travail long tenu jusqu'à la fermeture, verrou
// d'écriture (dblease.KindPlayer, ADR 0013) tenu à l'ouverture, que le pipeline rend pendant ses
// étapes qui n'écrivent pas la base du joueur (films, médias) et reprend avant d'y écrire. La base
// reste ouverte tout le pipeline. L'attente n'est bornée que par le contexte du cycle. En erreur,
// rien n'est tenu ni ouvert. La fermeture rend la base puis la tenue.
func postSyncPlayerOpener(pr *titlePkg.PathResolver, titleSlug string) syncv2.PostSyncPlayerOpener {
	return func(ctx context.Context, gamertag string) (*sql.DB, *playerhold.Hold, func(), error) {
		path := pr.PlayerDBPath(titleSlug, gamertag)
		hold, err := playerhold.Acquire(ctx, path, "post_sync_v2")
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tenue de la base joueur %s: %w", gamertag, err)
		}
		db, closeAll, err := openPlayerRWUnder(path, hold.Release)
		if err != nil {
			return nil, nil, nil, err
		}
		return db, hold, closeAll, nil
	}
}

// historyPlayerOpener ouvre la base joueur en READ-WRITE SOUS LE VERROU D'ÉCRITURE JOUEUR
// (dblease.KindPlayer), tenu jusqu'à la fermeture : écriture courte de l'état de l'historique
// après la persistance du cycle (ADR 0013 : un seul écrivain par base). L'attente est bornée par
// le contexte de l'appelant. En erreur, rien n'est tenu ni ouvert.
func historyPlayerOpener(pr *titlePkg.PathResolver, titleSlug string) func(context.Context, string) (*sql.DB, func(), error) {
	return func(ctx context.Context, gamertag string) (*sql.DB, func(), error) {
		path := pr.PlayerDBPath(titleSlug, gamertag)
		lease, err := dblease.AcquireWriterCtx(ctx, nil, path, dblease.KindPlayer)
		if err != nil {
			return nil, nil, fmt.Errorf("lease writer joueur %s: %w", gamertag, err)
		}
		return openPlayerRWUnder(path, lease.Release)
	}
}

// openPlayerRWUnder ouvre la base joueur `path` en READ-WRITE pour un appelant qui tient déjà son
// verrou d'écriture ; `release` rend ce verrou. La fermeture rendue ferme la base PUIS appelle
// release ; en erreur, release est appelée aussitôt et rien ne reste ouvert ni tenu.
func openPlayerRWUnder(path string, release func()) (*sql.DB, func(), error) {
	db, err := duckdbpkg.OpenReadWrite(path)
	if err != nil {
		release()
		return nil, nil, err
	}
	return db.SQLDb(), func() {
		_ = db.Close()
		release()
	}, nil
}
