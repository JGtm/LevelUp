// Package sync — engine_postsync_scoring.go : étapes de notation du post-sync (enrichissements notés,
// LUSR) et fin du pipeline (films, notes rejouées, citations, médias, succès, préparation du match).
package sync

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/ops"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/snapshot"
)

func (e *SyncEngine) runScoringSteps(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, r *domain.PostSyncResult) {
	// Étape 1 contention : les 6 étapes de scoring LISENT shared (les écritures
	// vont dans la player DB) — un seul segment Read couvre le bloc. La SEULE
	// écriture shared (match_intensity, engagement) est accumulée pendant le
	// compute et flushée en burst court APRÈS le release du Read (garde
	// anti-deadlock : jamais de Write pendant un Read en vol).
	var intensities []matchIntensityUpdate

	sharedDB, releaseRead, rerr := shared.Read(ctx)
	if rerr != nil {
		slog.WarnContext(ctx, "post-sync: scoring — lecture shared indisponible, bloc skippé",
			"gamertag", e.gamertag, "err", rerr)
		trackFatalErr(r, "scoring shared read", rerr)
		return
	}
	func() {
		defer releaseRead()
		e.runScoringStepsWithDB(ctx, playerDB, sharedDB, r, &intensities)
	}()

	// Burst d'écriture court : flush des intensités accumulées (best-effort,
	// même sémantique que l'ancien write inline).
	if len(intensities) > 0 {
		wdb, releaseWrite, werr := shared.Write(ctx, "engagement_intensity")
		if werr != nil {
			slog.WarnContext(ctx, "post-sync: burst match_intensity indisponible — flush skippé (retenté au prochain cycle)",
				"gamertag", e.gamertag, "count", len(intensities), "err", werr)
			return
		}
		defer releaseWrite()
		persistMatchIntensities(ctx, wdb, intensities)
	}
}

// runScoringStepsWithDB : corps historique du bloc scoring, inchangé — reçoit un
// handle shared de LECTURE et le collecteur d'intensités (write différé).
func (e *SyncEngine) runScoringStepsWithDB(ctx context.Context, playerDB, sharedDB *sql.DB, r *domain.PostSyncResult, intensities *[]matchIntensityUpdate) {
	ctx = e.pinTitle(ctx)
	// -0.4 révision des formules d'une base neuve : rangée avant toute note, pour que les notes calculées ici avec
	// les formules du binaire ne déclenchent pas un rejeu complet à l'étape 1.585 (paquet scoringreplay).
	e.initScoringRevisionAtCreation(ctx, playerDB, sharedDB)

	// -0.3 had_bot_teammate — dérivé des participants (cheap SQL, pas d'API).
	// Idempotent : skip les rows déjà à TRUE.
	if n, err := computeAndPersistHadBotTeammate(ctx, playerDB, sharedDB, e.xuid); err != nil {
		slog.WarnContext(ctx, "post-sync: had_bot_teammate échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "had_bot_teammate", err)
	} else if n > 0 {
		slog.InfoContext(ctx, "post-sync: had_bot_teammate", "gamertag", e.gamertag, "rows_updated", n)
	}

	// 0. Session assignments — auto-recalc session_id pour les nouveaux matchs.
	e.runSessionAssignment(ctx, playerDB, sharedDB, r)

	// 1. Performance scores
	slog.DebugContext(ctx, "post-sync: calcul perf scores", "gamertag", e.gamertag)
	if n, err := batchComputePerformanceScores(ctx, playerDB, sharedDB, e.xuid, nil, false); err != nil {
		slog.WarnContext(ctx, "post-sync: perf scores échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "perf scores", err)
	} else {
		r.PerfScoresComputed = n
		slog.DebugContext(ctx, "post-sync: perf scores calculés", "gamertag", e.gamertag, "count", n)
	}

	// 1.5 Engagement scores (Phase 3 plan engagement) — best-effort,
	// skip silencieux si migration Phase 2 non appliquee. Les écritures
	// match_intensity (shared) sont ACCUMULÉES et flushées par le caller
	// en burst court après ce bloc de lecture.
	slog.DebugContext(ctx, "post-sync: calcul engagement scores", "gamertag", e.gamertag)
	if n, ups, err := batchComputeEngagementScores(ctx, playerDB, sharedDB, e.xuid, false); err != nil {
		slog.WarnContext(ctx, "post-sync: engagement scores échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "engagement scores", err)
	} else {
		*intensities = append(*intensities, ups...)
		if n > 0 {
			r.EngagementScoresComputed = n
			slog.DebugContext(ctx, "post-sync: engagement scores calculés", "gamertag", e.gamertag, "count", n)
		}
	}

	// 1.5.b Recompute des engagement coefficients depuis la mediane glissante
	// des paces persistees ci-dessus. Sans ce recompute, coef_team_share reste
	// a 1.0 (cold-start) → pace_attendu = pace_team → courbes superposees a
	// l'ecran.
	if n, err := batchRecomputeCoefficients(ctx, playerDB, e.xuid); err != nil {
		slog.WarnContext(ctx, "post-sync: engagement coefs échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "engagement coefs", err)
	} else if n > 0 {
		r.EngagementCoefsUpdated = n
		slog.DebugContext(ctx, "post-sync: engagement coefs mis à jour", "gamertag", e.gamertag, "count", n)
	}

	// 1.52 Assists model — OLS per-mode, skip silencieux si migration absente.
	// force=false : ne recalcule que si player_assists_model est vide (cold-start).
	// Un nouveau sync peut amener des données → on recalcule si table vide.
	if n, err := batchComputePlayerAssistsModel(ctx, playerDB, sharedDB, e.xuid, false); err != nil {
		slog.WarnContext(ctx, "post-sync: assists model échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "assists model", err)
	} else if n > 0 {
		slog.InfoContext(ctx, "post-sync: assists model calculé", "gamertag", e.gamertag, "n_modes", n)
	}
}

// runSessionAssignment — étape 0 : session_id / session_label des nouveaux matchs
// (incrémental, appendSessionsInline), selon la règle du titre (sessionOptions, la même que
// le recalcul complet). Best-effort : un échec ne bloque pas le pipeline. Les amis viennent
// du friendsLoader (amis du joueur) ; un échec de lecture est journalisé, l'étape tourne
// alors sans amis.
func (e *SyncEngine) runSessionAssignment(ctx context.Context, playerDB, sharedDB *sql.DB, r *domain.PostSyncResult) {
	var friends []string
	if e.friendsLoader != nil {
		fs, ferr := e.friendsLoader()
		if ferr != nil {
			slog.WarnContext(ctx, "post-sync: sessions — amis indisponibles, découpage sans amis",
				"gamertag", e.gamertag, "err", ferr)
		}
		friends = fs
	}
	opts := e.sessionOptionsFor(ctx)
	if n, err := recalculateSessionsInline(ctx, playerDB, sharedDB, e.xuid, opts, friends); err != nil {
		slog.WarnContext(ctx, "post-sync: sessions échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "sessions", err)
	} else if n > 0 {
		r.SessionsAssigned = n
		slog.DebugContext(ctx, "post-sync: sessions recalculées", "gamertag", e.gamertag, "count", n)
	}
}

// sessionOptionsFor rend la règle de découpage du titre. Sans chargeur câblé : la règle par
// défaut de settings.SessionOptions (store nil), qui le journalise en WARN.
func (e *SyncEngine) sessionOptionsFor(ctx context.Context) domain.SessionComputeOptions {
	if e.sessionOptions == nil {
		slog.WarnContext(ctx, "post-sync: sessions — moteur sans règle de session câblée",
			"gamertag", e.gamertag, "title_slug", e.titleSlug)
		return settings_platform.SessionOptions(ctx, nil, "")
	}
	return e.sessionOptions(ctx)
}

// runSkillRatingSteps exécute le bloc LUSR du post-sync : le LUSR v2 (seul modèle, ADR 0024)
// puis la sentinelle dual-row. Tout est gardé par la capability title.CapLUSR (gate sur
// e.titleSlug, autoritatif côté engine) — un titre sans CapLUSR saute proprement.
// Best-effort : chaque sous-étape logue sur erreur sans interrompre le reste (idempotent).
// insertedIDs : matchs rangés par ce cycle ; ceux restés sans note sous le filigrane posent la marque
// « notes à rejouer » (markInteriorGapsOfInserted). Nil : aucune marque.
//
// Accès shared : le v2 écrit player_skill_state_v2 CÔTÉ SHARED, il reçoit donc le
// *SharedAccess (pas un handle de lecture) et fait sa sélection sous Read puis ses PROPRES
// rafales Write("lusr"). Ne JAMAIS lui passer un handle de lecture (régression read-only
// 2026-07-03) ni appeler cette étape sous un Read en vol (garde anti-deadlock).
//
// Verrou de la base du joueur : le LUSR le rend entre ses rafales (yieldBetweenBursts) ; une reprise
// refusée arrête le LUSR et laisse le verrou rendu, l'appelant le reprend avant d'écrire.
func (e *SyncEngine) runSkillRatingSteps(ctx context.Context, playerDB *sql.DB, hold *playerhold.Hold, shared *SharedAccess, r *domain.PostSyncResult, insertedIDs []string) {
	ctx = e.pinTitle(ctx)
	if !slugHasLUSR(e.titleSlug) {
		slog.DebugContext(ctx, "post-sync: LUSR skippé — capability absente",
			"gamertag", e.gamertag, "title_slug", e.titleSlug)
		return
	}

	// OWNER-ONLY (fix 2026-06-08) : le post-sync de CE joueur ne persiste/avance
	// que SON propre état + watermark + ligne canonique, jamais ceux de ses
	// coéquipiers (sinon couplage cross-joueur → matchs sautés sans ligne LUSR).
	// Porte le titre de l'engine dans le ctx pour le seam LUSR title-aware
	// (GetLUSRChainForTitle : Infinite → classifier défaut ; h5 → dédié). Écrit la note
	// (match_skill_rank, Stratégie C) ET les 8 composantes de performance
	// (lusr_component_history) des matchs notés ; les matchs exclus n'y entrent pas.
	scoringCtx := ctxkeys.WithTitleSlug(ctx, e.titleSlug)
	if n, err := RunLUSRV2ShadowOwnerOnly(scoringCtx, playerDB, shared, e.xuid,
		MedalExploitOption(e.metadataDBPath, e.xuid), yieldBetweenBursts(hold)); err != nil {
		slog.WarnContext(ctx, "post-sync: LUSR v2 échoué", "gamertag", e.gamertag, "err", err)
	} else if n > 0 {
		r.LUSRUpdated = n
		slog.InfoContext(ctx, "post-sync: LUSR v2 OK", "gamertag", e.gamertag, "processed", n)
	}
	// Un match rangé par ce cycle sous le filigrane de son groupe n'a pas été noté par la passe incrémentale :
	// la marque « notes à rejouer » le confie au rejeu complet de l'étape 1.585.
	e.markInteriorGapsOfInserted(scoringCtx, playerDB, shared, insertedIDs, r)

	// Sentinelle dual-row (playerDB-only).
	e.runDualRowSentinelBestEffort(ctx, playerDB)
}

// runDualRowSentinelBestEffort exécute la sentinelle dual-row (Sprint 2.C).
// Détecte l'invariant Stratégie C cassé (match avec LUSR_V2 sans LUSR). Read-only
// sur la PLAYER DB (n'a pas besoin de shared), idempotente, timeout 30s pour ne
// jamais bloquer le post-sync. Toute incohérence → slog.ErrorContext.
func (e *SyncEngine) runDualRowSentinelBestEffort(ctx context.Context, playerDB *sql.DB) {
	if playerDB == nil {
		return
	}
	sentCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	report, serr := RunDualRowSentinel(sentCtx, playerDB)
	cancel()
	switch {
	case serr != nil:
		slog.ErrorContext(ctx, "post-sync: sentinelle dual-row échouée",
			"err", serr, "gamertag", e.gamertag)
	case report.OnlyLUSRV2 > 0:
		slog.ErrorContext(ctx, "post-sync: sentinelle dual-row a détecté des incohérences",
			"gamertag", e.gamertag,
			"only_lusr_v2", report.OnlyLUSRV2,
			"sample", report.SampleInconsistent,
		)
	}
}

// runCSRSnapshotSync récupère les classements CSR du joueur pour la saison courante
// et les persiste dans player_csr_snapshots. Best-effort : skippé si csrSeasonID vide
// (avec WARN explicite pour rendre cette régression de config visible aux ops).
// runCSRSnapshotSync retourne nil sur succès ou skip de config, ou l'erreur
// brute de syncPlayerCSRs en cas d'échec runtime. Le caller peut utiliser
// trackFatalErr pour propager au SyncResult si IsInvalidatedError.
// runCSRSnapshotSync récupère + persiste les CSR snapshots du joueur.
// Retourne la slice CSR pour que le caller puisse alimenter playlists_catalog
// en parallèle (cf. errgroup step 4 dans runPostSyncPipeline).

// runPSAConvergence — étape 1.56 : convergence des personal_score_awards. Cas nominal :
// matchs delta-skippés (insérés en shared par un coéquipier) dont seul le traitement
// per-match écrivait les PSA (gate invariants psa_missing, 2026-06-10). Un match est fetché de
// nouveau tant que ses alias ne sont pas écrits (ni awards ni marqueur terminal psa_checked_at
// avant), borné par convergenceHorizon à chaque cycle.
func (e *SyncEngine) runPSAConvergence(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, client HaloClient, r *domain.PostSyncResult) {
	psaWork := selectMatchesMissingPSA(ctx, playerDB)
	observability.AddIntT(ctxkeys.TitleSlug(ctx), "convergence_psa_pending_total", int64(len(psaWork)))
	if len(psaWork) == 0 {
		return
	}
	// Split 4b : fetch réseau hors de tout lease shared, puis flush des alias (shared.xuid_aliases)
	// en burst court, puis écritures PLAYER (awards et marqueur terminal) hors lease. Awards et
	// marqueur ne sont écrits qu'après le flush : un match dont les alias ne sont pas écrits n'a
	// aucun award et est retenté au cycle suivant.
	fetched := convergePSACollect(ctx, client, e.xuid, psaWork)
	n := settlePSA(ctx, playerDB, e.xuid, e.flushPSAAliases(ctx, shared, fetched))
	r.ConvergedPSA = n
	observability.AddIntT(ctxkeys.TitleSlug(ctx), "convergence_psa_processed_total", int64(n))
	slog.InfoContext(ctx, "post-sync: convergence PSA",
		"gamertag", e.gamertag, "selected", len(psaWork), "processed", n)
}

// flushPSAAliases ouvre le burst d'écriture shared (psa_aliases) et rend les matchs dont les
// alias sont écrits. Sans alias à écrire, le burst n'est pas ouvert ; burst indisponible : aucun
// match avec alias n'est rendu, ils sont comptés comme différés et retentés au prochain cycle
// (aucun award écrit, donc toujours sélectionnés).
func (e *SyncEngine) flushPSAAliases(ctx context.Context, shared *SharedAccess, fetched []psaFetchedMatch) []psaFetchedMatch {
	var noAlias, withAlias []psaFetchedMatch
	for _, m := range fetched {
		if len(m.pairs) == 0 {
			noAlias = append(noAlias, m)
		} else {
			withAlias = append(withAlias, m)
		}
	}
	if len(withAlias) == 0 {
		return noAlias
	}
	wdb, releaseW, werr := shared.Write(ctx, "psa_aliases")
	if werr != nil {
		observability.AddIntT(ctxkeys.TitleSlug(ctx), "convergence_psa_deferred_total", int64(len(withAlias)))
		slog.WarnContext(ctx, "post-sync: burst psa_aliases indisponible — alias non flushés (retentés au prochain cycle)",
			"gamertag", e.gamertag, "count", len(withAlias), "err", werr)
		return noAlias
	}
	// Corps du burst sous closure : releaseW en defer, donc la fenêtre RW est rendue
	// même si flushAliasPairs panique.
	var flushed []psaFetchedMatch
	func() {
		defer releaseW()
		flushed = flushAliasPairs(ctx, wdb, e.xuid, withAlias)
	}()
	return append(noAlias, flushed...)
}

// runCatalogRefresh inscrit les nouvelles playlists/maps/paires/variantes dans les tables
// catalogue (zéro réseau) — chemin V1/CLI ; V2 gère le catalogue dans son persister (son
// engine post-sync n'a pas de metaDB : skip propre). CatalogRefreshFromRegistry est
// ART-safe (SELECT-then-write). Best-effort.
func (e *SyncEngine) runCatalogRefresh(ctx context.Context, shared *SharedAccess, r *domain.PostSyncResult, insertedIDs []string) {
	if e.assetPool == nil || e.metaDB == nil || len(insertedIDs) == 0 {
		return
	}
	e.withSharedRead(ctx, shared, r, "catalog_refresh", func(sharedDB *sql.DB) {
		if sharedDB == nil {
			return
		}
		if _, cerr := ops.CatalogRefreshFromRegistry(ctx, e.metaDB, sharedDB, e.titleSlug); cerr != nil {
			slog.WarnContext(ctx, "post-sync: refresh catalogue non-bloquant",
				"gamertag", e.gamertag, "err", cerr)
		}
	})
}

// runFriendsRecompute — étape 3.5 : recalcule is_with_friends (best-effort), autorité
// convergente (ami ajouté/retiré) même quand le premier écrit a déjà posé la valeur. Placée
// AVANT les agrégats : refreshAggregates=false, le refresh natif de l'engine couvre les
// écritures. Skip silencieux sans loader (legacy) ou avec liste vide.
func (e *SyncEngine) runFriendsRecompute(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, r *domain.PostSyncResult) {
	if e.friendsLoader == nil {
		return
	}
	friends, ferr := e.friendsLoader()
	if ferr != nil {
		slog.WarnContext(ctx, "post-sync: friends loader échoué", "gamertag", e.gamertag, "err", ferr)
		trackFatalErr(r, "friends loader", ferr)
		return
	}
	if len(friends) == 0 {
		return
	}
	slog.DebugContext(ctx, "post-sync: friends recompute", "gamertag", e.gamertag, "friends_count", len(friends))
	e.withSharedRead(ctx, shared, r, "friends", func(sharedDB *sql.DB) {
		fres, err := RecomputeIsWithFriendsCore(ctx, playerDB, sharedDB, e.xuid, friends, false)
		if err != nil {
			slog.WarnContext(ctx, "post-sync: friends recompute échoué", "gamertag", e.gamertag, "err", err)
			trackFatalErr(r, "friends recompute", err)
		} else if fres.MatchesPromoted > 0 {
			r.MatchesPromotedFriends = fres.MatchesPromoted
			slog.InfoContext(ctx, "post-sync: matchs reclasses comme escouade-amis",
				"gamertag", e.gamertag,
				"promoted", fres.MatchesPromoted,
			)
		}
	})
}

// runDominanceFlags — étape 1.7 : matchs nouvellement insérés + backlog
// (dominance_flag IS NULL). Reconstruit la courbe score depuis highlight_events (donc APRÈS
// la convergence events 1.54). Valeur 0 = calculé/sans dominance, NULL = jamais calculé.
func (e *SyncEngine) runDominanceFlags(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, r *domain.PostSyncResult, insertedIDs []string) {
	missingIDs, merr := selectMatchesMissingDominanceFlags(ctx, playerDB)
	if merr != nil {
		slog.WarnContext(ctx, "post-sync: dominance detect échoué", "gamertag", e.gamertag, "err", merr)
		trackFatalErr(r, "dominance detect", merr)
	}
	allDominanceIDs := mergeUniqMatchIDs(insertedIDs, missingIDs)
	if len(allDominanceIDs) == 0 {
		return
	}
	// Lecture shared (courbe score depuis highlight_events) ; écriture via
	// PostSyncEnrichmentPersister(playerDB) — segment Read suffit.
	e.withSharedRead(ctx, shared, r, "dominance", func(sharedDB *sql.DB) {
		if err := BackfillDominanceFlags(ctx, sharedDB, playerDB, e.xuid, allDominanceIDs); err != nil {
			slog.WarnContext(ctx, "post-sync: dominance flags échoué",
				"gamertag", e.gamertag, "err", err, "count", len(allDominanceIDs))
			trackFatalErr(r, "dominance flags", err)
		} else {
			r.DominanceFlagsComputed = len(allDominanceIDs)
			slog.InfoContext(ctx, "post-sync: dominance flags calculés",
				"gamertag", e.gamertag, "count", r.DominanceFlagsComputed)
		}
	})
}

// runCitations — étape 1.6 : pipeline primaire, pas un heal. Traite tous les matchs absents
// de match_citations (LEFT JOIN IS NULL). Le sentinel "_processed" empêche les matchs à
// 0 delta d'être re-traités. APRÈS la source du kill (1.57) : les citations par arme lisent
// ses lignes et leur calcul est unique. La base partagée est lue par segments courts (un par
// match) et non sous un seul segment : un lot se compte en centaines de matchs après une
// recuisson, et un lecteur en vol bloque toute prise d'écriture de la base (ADR 0016).
func (e *SyncEngine) runCitations(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, r *domain.PostSyncResult) {
	if n, err := e.runPostSyncCitations(ctx, playerDB, lireSharedParAcces(ctx, shared)); err != nil {
		slog.WarnContext(ctx, "post-sync: citations échoué", "gamertag", e.gamertag, "err", err)
		trackFatalErr(r, "citations", err)
	} else if n > 0 {
		r.CitationsComputed = n
		slog.InfoContext(ctx, "post-sync: citations calculées", "gamertag", e.gamertag, "count", n)
	}
}

// flushReadCaches vide les caches de lecture du joueur (lignes de filtres et historique
// canonique, L5b) : appelée dès que les lignes lues par les pages sont à jour (après les
// agrégats), AVANT les étapes film lentes — sans quoi une page lue pendant la lecture des
// films sert une version périmée jusqu'au TTL. Le vidage final du `defer` de
// runPostSyncPipeline reste en place pour ce que les étapes film écrivent ensuite. Sa
// position avant la source du kill est tenue par archlint/player_read_cache_invalidation_test.go.
func (e *SyncEngine) flushReadCaches(ctx context.Context) {
	duckdbpkg.InvalidatePlayerReadCaches(ctx, e.xuid, e.titleSlug)
}

// postSyncLate porte l'état de runPostSyncPipeline dont la fin du pipeline a besoin.
type postSyncLate struct {
	films          postSyncFilmSteps // base du joueur, accès partagé, client et résultat du pipeline
	hold           *playerhold.Hold
	clock          *postSyncClock
	withSharedRead func(step string, fn func(sharedDB *sql.DB))
	insertedIDs    []string
}

// runPostSyncLateSteps exécute, dans l'ordre : source du kill (1.57), rejeu (1.58), notes rejouées
// (1.585), citations (1.6), médias, succès, préparation du match.
//
// VERROU DE LA BASE DU JOUEUR : 1.57 et 1.58 lisent des films pendant des minutes et n'écrivent que
// la base partagée ; le balayage des médias n'écrit que la base sociale. Le verrou est RENDU pendant
// ces étapes, pour que la persistance des matchs du cycle et les écrivains courts (accueil,
// `sync_meta`) passent, et REPRIS avant 1.585 puis avant les succès. Le tour de travail long reste
// tenu : aucun travail long qui prend le tour ne s'intercale. Une reprise refusée arrête le
// pipeline : les étapes restantes ne tournent pas (elles écrivent la base du joueur), le refus est
// inscrit dans r.FatalErrors, et ni la marque des notes à rejouer ni la révision ne bougent.
func (e *SyncEngine) runPostSyncLateSteps(ctx context.Context, l postSyncLate) {
	r := l.films.result
	playerDB, shared := l.films.playerDB, l.films.shared
	films, insertedIDs := l.films, l.insertedIDs

	l.hold.Yield(ctx, "kill_source")
	// 1.57 source du kill : décodage du kill-feed — la SEULE origine de `assist_known`.
	// AVANT 1.58, qui retrouve alors le film sur disque (cf. killcollector/postsync.go).
	l.clock.lap("kill_source", films.runKillSource(ctx, insertedIDs))
	// 1.58 artefacts de rejeu 2D (fil de l'eau LOCAL, lot 6 v7.5) : pont disque
	// filmcache + construction replaybuild des matchs insérés, fenêtre
	// replay_retention_months relue à chaque cycle. No-op si le hook n'est pas
	// installé (VPS web : jamais). Cf. convergence.go.
	films.runReplayArtifacts(ctx, insertedIDs)
	l.clock.lap("replay_artifacts", 0)

	if !e.resumePlayerWrites(ctx, l.hold, r, "scoring_replay") {
		return
	}
	// 1.585 notes rejouées quand un temps de jeu a changé depuis leur calcul (publication d'un rejeu, reprise
	// des durées) : APRÈS 1.58, dont la publication pose la marque de ce cycle (cf. scoring_replay_pending.go).
	l.clock.lap("scoring_replay", e.runPendingScoringReplay(ctx, playerDB, l.hold, shared, r))
	// Le rejeu rend le verrou entre ses rafales : une reprise refusée l'y laisse rendu.
	if !e.resumePlayerWrites(ctx, l.hold, r, "citations") {
		return
	}

	// 1.6 Citations (après les films, cf. runCitations).
	e.runCitations(ctx, playerDB, shared, r)
	l.clock.lap("citations", r.CitationsComputed)

	// 4.5 Media scan post-sync — indexe les captures présentes dans le dossier
	// du joueur et les associe aux matchs fraîchement insérés (best-effort).
	// ForceRescan=false : seuls les nouveaux fichiers sont traités → coût nul
	// si aucune nouvelle capture depuis la dernière sync. Écrit la base sociale seule.
	l.hold.Yield(ctx, "media_scan")
	if e.mediaHook != nil {
		slog.DebugContext(ctx, "post-sync: scan médias", "gamertag", e.gamertag)
		e.mediaHook(ctx)
	}
	l.clock.lap("media_scan", 0)

	if !e.resumePlayerWrites(ctx, l.hold, r, "achievements") {
		return
	}
	// 5. Achievements Xbox (fire-and-forget, non bloquant en cas d'erreur token)
	r.AchievementsSynced = e.runAchievementsSync(ctx, playerDB) == achievementsSynced
	l.clock.lap("achievements", 0)

	// 6. Snapshot readiness (Phase 2) — marque les matchs complets (toutes
	// dérivations terminales, ou terminalement-absentes / grâce dépassée) éligibles
	// au snapshot immuable. Best-effort : n'interrompt pas le pipeline ; réévalué à
	// chaque cycle convergent (aucun nouveau call site — runConditionalPostSync gère).
	// DERNIÈRE étape : elle juge de la complétude de toutes les dérivations ci-dessus.
	l.withSharedRead("snapshot_readiness", func(sharedDB *sql.DB) {
		if n, err := snapshot.EvaluateSnapshotReadiness(ctx, playerDB, sharedDB, e.xuid, e.titleSlug); err != nil {
			slog.WarnContext(ctx, "post-sync: snapshot readiness échoué", "gamertag", e.gamertag, "err", err)
			trackFatalErr(r, "snapshot readiness", err)
		} else if n > 0 {
			r.SnapshotReadyMarked = n
			slog.InfoContext(ctx, "post-sync: snapshot readiness marqué", "gamertag", e.gamertag, "count", n)
		}
	})
	l.clock.lap("snapshot_readiness", r.SnapshotReadyMarked)
}

// resumePlayerWrites reprend le verrou de la base du joueur avant l'étape `step`. Un refus est
// journalisé, inscrit dans r.FatalErrors (le post-sync est incomplet) et rend false : l'appelant
// s'arrête sans écrire.
func (e *SyncEngine) resumePlayerWrites(ctx context.Context, hold *playerhold.Hold, r *domain.PostSyncResult, step string) bool {
	if err := hold.Resume(ctx, step); err != nil {
		slog.ErrorContext(ctx, "post-sync: verrou de la base joueur non repris — étapes restantes sautées, rien n'est écrit",
			"gamertag", e.gamertag, "step", step, "err", err)
		r.FatalErrors = append(r.FatalErrors, "player write lease ("+step+"): "+err.Error())
		return false
	}
	return true
}
