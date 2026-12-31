// Package api — câblage du module Prestige derrière le réglage prestige_enabled.
//
// Au boot :
//  1. Charge tuning.toml (fallback DefaultTuning si absent)
//  2. Construit une PrestigeFactory qui résout un Service par player_slug
//
// Le catalogue (challenge_template, preset_arc) est seedé via la migration
// "seed_prestige_catalog_v1" — pas de chargement TOML au boot.
//
// Au runtime :
//  - Routes derrière le flag (handlers.PrestigeHandler avec service factory)
//  - Hook sync RunPostSyncHook appelable depuis le sync engine

package wire

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/notifications"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	prestigedb "levelup/go-api/internal/platform/duckdb/prestige"
	"levelup/go-api/internal/platform/readbudget"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// PrestigeBundle regroupe les ressources globales du module Prestige.
//
// Bases ouvertes, TOUTES DEUX sur le titre par défaut (cf. le bloc « ÉPINGLAGE AU
// TITRE PAR DÉFAUT » de NewPrestigeBundle — contrainte, pas oubli) :
//   - sharedSocialDB : pool partagé sur shared_social.duckdb (events, user_prestige, squad)
//   - metadataDB     : pool partagé sur metadata.duckdb (templates, preset_arcs)
//
// Le PlayerDB (par-joueur) est résolu à la demande via PlayerResolver — lui EST
// per-titre (ServiceRegistry.resolve lit ctxkeys.TitleSlug) : arcs, défis, moments
// et baselines d'un joueur sont donc bien isolés par titre.
type PrestigeBundle struct {
	enabled        bool
	tuning         prestige.Tuning
	sharedSocialDB *platform_duckdb.DB
	metadataDB     *platform_duckdb.DB
	socialRepo     *prestigedb.PrestigeSocialRepo
	squadRepo      *prestigedb.PrestigeSquadRepo
	squadChallRepo *prestigedb.PrestigeSquadChallengeRepo
	templateRepo   *prestigedb.PrestigeTemplateRepo
	presetArcRepo  *prestigedb.PrestigePresetArcRepo
	resolve        PlayerResolver
	squadProfile   prestige.SquadProfileProvider
	notifyFactory  notifications.EmitterFactory
	players        func() ([]domain.PlayerSummary, error) // annuaire des profils (xuid -> slug)
	mu             sync.Mutex
}

// NewPrestigeBundleAt initialise le bundle au boot, sur des chemins EXPLICITES.
//
// repoRoot         = racine du repo (uniquement pour config/prestige/tuning.toml).
// sharedSocialPath = shared_social.duckdb à ouvrir (cf. config.PrestigeBundleDBPaths).
// metadataPath     = metadata.duckdb à ouvrir (idem).
// resolve          = PlayerResolver pour ouvrir les player DB à la demande.
//
// Si une étape échoue (TOML absent, DB injoignable), retourne nil + error.
// L'appelant (server.go) doit décider de booter sans Prestige.
//
// Raison des chemins explicites (2026-07-26) : le layout disque de la DÉMO n'est
// pas celui de la production. Les fixtures démo vivent sous
// LEVELUP_DEMO_FIXTURES_DIR en layout PLAT (`<dir>/warehouse/*.duckdb`, cf.
// title.DemoLayout), là où le PathResolver résout
// `data/titles/{slug}/warehouse/*.duckdb`. Dérivé du seul repoRoot, le bundle démo
// pointait un chemin inexistant : l'initialisation échouait, le bundle restait nil,
// et TOUTE lecture Prestige adossée à une base (arcs, objectifs, total de points,
// escouades) était morte — ce que des fixtures read-time ont longtemps masqué.
// Avec les chemins injectés, la démo lit les échantillons générés par `seed-demo`
// (internal/ops/seed_demo_prestige.go).
//
// ─── ÉPINGLAGE AU TITRE PAR DÉFAUT — constat daté 2026-07-25 (V721-14a / D-06) ───
//
// Les DEUX bases ouvertes ici le sont sur le titre PAR DÉFAUT, quel que soit le
// titre de la requête. Ce n'est PAS un oubli de câblage : c'est la conséquence de
// deux propriétés du modèle Prestige, qui rendent un bundle par titre impossible
// sans décision produit préalable.
//
//  1. metadata.duckdb — le CATALOGUE Prestige (`challenge_template`, `preset_arc`)
//     est un référentiel possédé par Halo Infinite : il est créé et seedé par
//     `internal/games/halo_infinite/migrations` depuis `config/titles/halo_infinite/
//     {challenges,arcs}/*.toml`. Le set de migrations d'un titre additionnel qui
//     possède son target metadata (cf. `TitleMigrationSet.OwnsTarget`) ne crée PAS
//     ces tables — c'est un invariant TESTÉ (anti-pollution, cf.
//     internal/games/halo_5/migrations/metadata_test.go). Ouvrir la metadata du
//     titre courant ferait donc échouer toute lecture de catalogue pour un titre
//     qui n'en a pas.
//
//  2. shared_social.duckdb — les entités cross-joueurs `squad` et `squad_member`
//     ne portent AUCUNE colonne `title_slug` (cf. steps_shared_social.go) : une
//     escouade n'appartient à aucun titre. Isoler shared_social par titre
//     scinderait les escouades elles-mêmes et orphelinerait les `squad_challenge`
//     (qui, eux, portent un title_slug).
//
// Portée du problème aujourd'hui : les lignes écrites ici portent le VRAI
// title_slug de la requête et toutes les lectures per-titre filtrent dessus — il
// n'y a donc pas de fusion sémantique entre titres. Ce qui est violé, c'est
// l'isolation PAR CHEMIN (ADR 0008) : les points de progression gagnés sur un
// titre additionnel atterrissent physiquement dans le shared_social d'Halo
// Infinite. Les données déjà écrites y resteraient après tout correctif de
// câblage — leur déplacement demanderait une migration dédiée.
//
// Ne pas « corriger » ce point en n'isolant qu'une des deux bases.
func NewPrestigeBundleAt(repoRoot, sharedSocialPath, metadataPath string,
	resolve PlayerResolver, enabled bool) (*PrestigeBundle, error) {
	// 1. Charger tuning.toml (fallback géré dans LoadTuning)
	tuning := prestige.LoadTuning(filepath.Join(repoRoot, "config", "prestige", "tuning.toml"))

	// 2. Ouvrir shared_social.duckdb (partagé)
	sharedSocialDB, err := platform_duckdb.OpenReadWriteShared(sharedSocialPath)
	if err != nil {
		return nil, errors.New("prestige: cannot open shared_social.duckdb: " + err.Error())
	}

	// 3. Ouvrir metadata.duckdb (partagé)
	metadataDB, err := platform_duckdb.OpenReadWriteShared(metadataPath)
	if err != nil {
		sharedSocialDB.Close()
		return nil, errors.New("prestige: cannot open metadata.duckdb: " + err.Error())
	}

	bundle := &PrestigeBundle{
		enabled:        enabled,
		tuning:         tuning,
		sharedSocialDB: sharedSocialDB,
		metadataDB:     metadataDB,
		socialRepo:     prestigedb.NewPrestigeSocialRepo(sharedSocialDB),
		squadRepo:      prestigedb.NewPrestigeSquadRepo(sharedSocialDB),
		squadChallRepo: prestigedb.NewPrestigeSquadChallengeRepo(sharedSocialDB),
		templateRepo:   prestigedb.NewPrestigeTemplateRepo(metadataDB),
		presetArcRepo:  prestigedb.NewPrestigePresetArcRepo(metadataDB),
		resolve:        resolve,
	}

	slog.Info("prestige_bundle_initialized",
		"shared_social_path", sharedSocialPath,
		"metadata_path", metadataPath,
		"feature_flag_enabled", enabled,
	)
	return bundle, nil
}

// WithSquadProfile injecte le fournisseur des dimensions du profil des membres, pour l'orientation et
// le biais des objectifs d'escouade. Optionnel ; sans lui le pool reste un tirage au sort.
// Chainable.
func (b *PrestigeBundle) WithSquadProfile(p prestige.SquadProfileProvider) *PrestigeBundle {
	if b != nil {
		b.squadProfile = p
	}
	return b
}

// WithNotifications branche l'émission des notifications de Prestige (objectif réussi, arc terminé,
// niveau gagné) ; sans fabrique, l'évaluation d'après-sync n'en émet aucune.
func (b *PrestigeBundle) WithNotifications(f notifications.EmitterFactory) *PrestigeBundle {
	if b != nil {
		b.notifyFactory = f
	}
	return b
}

// notifierFor construit le notifieur du joueur, nil si les notifications ne sont pas branchées ou
// si l'émetteur n'est pas disponible (journalisé : l'évaluation se poursuit sans notification).
func (b *PrestigeBundle) notifierFor(ctx context.Context, playerSlug, titleSlug string) *deferredNotifier {
	n := b.prestigeNotifierFor(ctx, playerSlug, titleSlug)
	if n == nil {
		return nil
	}
	// Les autres membres crédités par l'évaluation d'escouade reçoivent leur propre annonce de niveau ; leur
	// notifieur se construit à l'émission (flush), jamais pendant le hook.
	return &deferredNotifier{inner: n, forMember: func(userID, xuid string) *prestigeNotifier {
		return b.memberNotifier(readbudget.Detach(ctx), titleSlug, userID, xuid)
	}}
}

// WithPlayers injecte l'annuaire des profils (db_profiles) qui rattache un xuid à son slug de joueur.
func (b *PrestigeBundle) WithPlayers(players func() ([]domain.PlayerSummary, error)) *PrestigeBundle {
	if b != nil {
		b.players = players
	}
	return b
}

// memberNotifier rend le notifieur d'un AUTRE membre de l'escouade, retrouvé par son xuid (clé commune des
// registres de joueurs) dans l'annuaire des profils : l'identifiant de compte de l'escouade (userID) n'est
// pas le slug du joueur et ne sert qu'au journal. Sans xuid, sans profil ou sans annuaire, le membre n'est pas
// annoncé (journalisé) : jamais d'erreur ni de notification rangée chez un autre joueur.
func (b *PrestigeBundle) memberNotifier(ctx context.Context, titleSlug, userID, xuid string) *prestigeNotifier {
	slug := b.slugForXUID(ctx, xuid)
	if slug == "" {
		slog.WarnContext(ctx, "prestige: membre d'escouade sans profil, niveau non annoncé",
			"user_id", userID, "xuid", xuid)
		return nil
	}
	return b.prestigeNotifierFor(ctx, slug, titleSlug)
}

// slugForXUID rend le slug du profil d'un xuid, "" s'il n'y en a pas (ou si l'annuaire est illisible, journalisé).
func (b *PrestigeBundle) slugForXUID(ctx context.Context, xuid string) string {
	if xuid == "" || b.players == nil {
		return ""
	}
	players, err := b.players()
	if err != nil {
		slog.WarnContext(ctx, "prestige: annuaire des profils illisible", "err", err)
		return ""
	}
	for _, p := range players {
		if p.XUID == xuid {
			return p.PlayerSlug
		}
	}
	return ""
}

// prestigeNotifierFor construit le notifieur d'un joueur, nil si les notifications ne sont pas branchées ou
// si l'émetteur de ce joueur n'est pas disponible (journalisé).
func (b *PrestigeBundle) prestigeNotifierFor(ctx context.Context, playerSlug, titleSlug string) *prestigeNotifier {
	if b.notifyFactory == nil {
		return nil
	}
	emitter, err := b.notifyFactory(ctx, playerSlug)
	if err != nil {
		slog.WarnContext(ctx, "prestige_post_sync_notifier_unavailable", "player_slug", playerSlug, "err", err)
		return nil
	}
	n := &prestigeNotifier{emitter: emitter, tuning: b.tuning, playerSlug: playerSlug, titleSlug: titleSlug}
	if pdb, err := b.resolve(ctx, playerSlug); err == nil && pdb != nil && pdb.SharedSocial != nil {
		n.recent = platform_duckdb.NewNotificationsRepo(pdb)
	}
	return n
}

// Close libère les pools de connexions.
func (b *PrestigeBundle) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.sharedSocialDB != nil {
		_ = b.sharedSocialDB.Close()
		b.sharedSocialDB = nil
	}
	if b.metadataDB != nil {
		_ = b.metadataDB.Close()
		b.metadataDB = nil
	}
}

// TemplateRepoForCoach expose le PrestigeTemplateRepo du bundle pour le
// coach_advisor (ADR 0020 Phase 8). Le coach_advisor lit le catalogue de
// templates et peut UpsertOne un template synthétisé. Retourne nil si le
// bundle n'est pas initialisé.
func (b *PrestigeBundle) TemplateRepoForCoach() prestige.TemplateRepo {
	if b == nil {
		return nil
	}
	return b.templateRepo
}

// ServiceForPlayer construit un prestige.Service en injectant les repos
// par-joueur du PlayerDB résolu.
//
// Cette fonction est appelée à chaque requête Prestige nécessitant un
// player context (CRUD défis, arcs, EvaluateForUser). Les repos partagés
// (PrestigeRepo, SquadRepo, SquadChallengeRepo) sont réutilisés.
func (b *PrestigeBundle) ServiceForPlayer(ctx context.Context, playerSlug string) (prestige.Service, error) {
	_, svc, err := b.serviceAndPlayerDB(ctx, playerSlug)
	return svc, err
}

// serviceAndPlayerDB est la variante interne qui retourne aussi le *PlayerDB
// résolu — utilisé par LazyPrestigeService pour acquérir un *LeasedWriter
// avant les méthodes write (commit 2 du refactor leased-writer-enforcement).
func (b *PrestigeBundle) serviceAndPlayerDB(ctx context.Context, playerSlug string) (*platform_duckdb.PlayerDB, prestige.Service, error) {
	if b == nil {
		return nil, nil, errors.New("prestige: bundle not initialized")
	}
	pdb, err := b.resolve(ctx, playerSlug)
	if err != nil {
		return nil, nil, errors.New("prestige: cannot resolve player: " + err.Error())
	}
	if pdb == nil || pdb.Player == nil {
		return nil, nil, errors.New("prestige: player db not available")
	}
	// FRONTIÈRE D'IDENTITÉ (correctif 2026-07-26). Ici, et ici seulement, le
	// player_slug applicatif devient un xuid Xbox : `resolve` (config.ResolvePlayer)
	// a lu db_profiles.json / DemoRoster et posé pdb.XUID. Le BaselineProvider est
	// construit AVEC ce xuid — les données de match (match_participants.xuid) ne
	// sont jamais interrogées avec un slug. Un xuid vide = profil mal déclaré :
	// on le rend visible AVANT de dégrader (le provider renverra 0 match), car
	// c'est précisément le silence qui a laissé le défaut survivre en production.
	if pdb.XUID == "" {
		slog.ErrorContext(ctx, "prestige_player_without_xuid",
			"player_slug", playerSlug,
			"title_slug", pdb.TitleSlug,
			"impact", "aucun match attribué : baselines vides, jauges à 0, objectifs figés",
			"fix", "renseigner le xuid du joueur dans db_profiles.json")
	}

	deps := prestige.Deps{
		Tuning:          b.tuning,
		TitleSlug:       pdb.TitleSlug,
		Challenges:      prestigedb.NewPrestigeChallengeRepo(pdb.Player),
		Arcs:            prestigedb.NewPrestigeArcRepo(pdb.Player),
		Moments:         prestigedb.NewPrestigeMomentCardRepo(pdb.Player),
		Prestige:        b.socialRepo,
		Telemetry:       prestigedb.NewPrestigeTelemetryRepo(pdb.Player),
		BaselineState:   prestigedb.NewPrestigeBaselineStateRepo(pdb.Player),
		Templates:       b.templateRepo,
		PresetArcs:      b.presetArcRepo,
		ArcTexts:        platform_duckdb.NewCoachProposalRepo(pdb.Player),
		SquadChallenges: b.squadChallRepo,
		Squads:          b.squadRepo,
		// Le reader ET le xuid viennent du MÊME PlayerDB : impossible de croiser
		// le shared d'un joueur avec l'identité d'un autre.
		BaselineProvider: prestigedb.NewHaloBaselineProvider(pdb.SharedReadDB(), pdb.XUID).
			WithMedalIDResolver(medalIDResolverFor(pdb)).
			WithoutExcluded(pdb.SQLWithoutExcluded),
		// Indice escouade : modes servis en FR canonique (mode_name_tr) prêts à
		// afficher, comme home/match-view — le sous-titre « surtout … » était en EN.
		// Playlists : résolution FR par playlist_id (asset_translations, même
		// résolveur que la page Carrière) — comble le trou "Quick Play"/"Big Team
		// Battle" dont playlist_name_fr est vide dans match_registry (V72-10 suite).
		//
		// LIMITATION ASSUMÉE (contre-revue V7.2, 2026-07-25) : ces traducteurs sont câblés sur la
		// langue par défaut (i18n.Default), sans tenir compte de la langue de la requête — un client
		// d'une autre langue reçoit donc l'indice dans la langue par défaut. L'indice est produit
		// hors requête (post-sync) ; le jour où il est servi dans la langue de la requête, ce point
		// de câblage suit.
		SquadMatches: prestigedb.NewPrestigeSquadMatchProvider(pdb.SharedReadDB()).
			WithMedalIDResolver(medalIDResolverFor(pdb)).
			WithModeTranslator(func(ctx context.Context, modeENs []string) (map[string]string, error) {
				return platform_duckdb.NewSquadRepo(pdb).LoadModeTranslations(ctx, i18n.Default, modeENs)
			}).
			WithPlaylistTranslator(func(ctx context.Context, ids []string) (map[string]string, error) {
				return platform_duckdb.NewSquadRepo(pdb).LoadAssetTranslations(ctx, i18n.Default, "playlist", ids)
			}),
		SquadProfile:     b.squadProfile,
		DimensionTargets: coachadvisor.DimensionTargets,
		Streaks:          newStreakMultiplierSource(b.resolve),
	}
	return pdb, prestige.NewService(deps), nil
}

// RunPostSync est le point d'entrée des chemins de sync (V1 via
// SyncEngine.WithPrestigeHook câblé par scheduler.BuildEngine + handler
// newEngineFor ; V2 via CycleOrchestratorImpl.WithPrestigeHook) pour ré-évaluer
// les défis actifs après ingestion de matchs. Câblage réel depuis VF-1 (2026-07-06).
//
// No-op si prestige_enabled=false. Best-effort : log les erreurs
// sans propager (le sync ne doit pas échouer à cause de Prestige).
//
// ⚠️ Invariant deadlock-free (commit 7 db-concurrency) : RunPostSync est appelé
// par le sync engine **alors qu'il tient le lease player et shared_social**
// (cf. internal/sync/lease.go). Le service retourné par ServiceForPlayer ici
// est une instance **directe** (pas le wrapper LazyPrestigeService) — il
// n'acquiert pas de lease, ce qui évite le deadlock. Ne pas wrapper ce service
// avec un LazyPrestigeService configuré pour acquérir des leases sur
// EvaluateForUser tant qu'on n'a pas de propagation explicite du writer du
// sync engine au hook (commit futur).
func (b *PrestigeBundle) RunPostSync(ctx context.Context, playerSlug, titleSlug string) {
	if b == nil || !b.enabled {
		return
	}
	pdb, svc, err := b.serviceAndPlayerDB(ctx, playerSlug)
	if err != nil {
		slog.WarnContext(ctx, "prestige_post_sync_resolve_failed",
			"player_slug", playerSlug, "err", err)
		return
	}
	repairObjectivesOwner(ctx, pdb, playerSlug)
	notifier := b.notifierFor(ctx, playerSlug, titleSlug)
	if notifier == nil {
		prestige.RunPostSyncHook(ctx, svc, playerSlug, titleSlug, nil)
		return
	}
	// Les événements de Prestige entrent dans le plafond de la synchronisation du joueur (budget.go) : la
	// portée est ouverte ici pour couvrir aussi les chemins sans BeforeSync (cycle V2), et reste ouverte
	// jusqu'à l'émission, qui part après le hook (ci-dessous). Imbriquée dans celle de BeforeSync quand elle existe.
	end := notifications.OpenSyncScope(ctx, notifier.inner.emitter, parcoursScope(titleSlug, playerSlug))
	launched := false
	defer func() {
		if !launched { // hook paniqué : ne pas laisser la portée ouverte
			end(readbudget.Detach(ctx))
		}
	}()
	prestige.RunPostSyncHook(ctx, svc, playerSlug, titleSlug, notifier)
	// Les notifications partent après le hook : il tourne sous l'écriture de shared_social que le
	// service de notifications attend (voir deferredNotifier). Le contexte ne suit pas l'annulation
	// de la synchronisation, qui se termine avant l'émission.
	launched = true
	go func() {
		dctx := readbudget.Detach(ctx)
		defer end(dctx) // même si une émission panique : la portée ne reste jamais ouverte
		notifier.flush(dctx)
	}()
}

// repairObjectivesOwner rend au joueur ses objectifs rangés sous son xuid (prestigedb.OwnerRepair), avant leur
// évaluation. Un échec se journalise et n'arrête pas l'évaluation.
func repairObjectivesOwner(ctx context.Context, pdb *platform_duckdb.PlayerDB, playerSlug string) {
	n, err := prestigedb.NewOwnerRepair(pdb.Player).Adopt(ctx, pdb.XUID, playerSlug)
	if err != nil {
		slog.WarnContext(ctx, "prestige_owner_repair_failed", "player_slug", playerSlug, "err", err)
		return
	}
	if n > 0 {
		slog.InfoContext(ctx, "prestige_owner_repaired", "player_slug", playerSlug, "rows", n)
	}
}

// medalIDResolverFor résout les noms de médailles des objectifs (`medal:Overkill`) dans le
// référentiel metadata du joueur. Sans metadata, aucun nom n'est résolu : la métrique de médaille
// n'est alors pas mesurable (le fournisseur le trace).
func medalIDResolverFor(pdb *platform_duckdb.PlayerDB) prestigedb.MedalIDResolver {
	return func(ctx context.Context, namesEN []string) (map[string]int64, error) {
		if pdb == nil || pdb.Metadata == nil {
			return nil, nil
		}
		return platform_duckdb.MedalIDsByEnglishName(ctx, pdb.Metadata, namesEN)
	}
}
