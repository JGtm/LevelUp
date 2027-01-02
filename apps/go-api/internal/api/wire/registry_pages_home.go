// Package api — registry_pages_home.go : factories ServiceRegistry des pages Home /
// MatchHistory / Squad. Extrait de registry_pages.go (K3f god-file split, 2026-07-06), meme package.
package wire

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/halo_infinite/skillchain"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/teammates"
	sync_pkg "levelup/go-api/internal/sync"
)

// HomeCtx retourne un HomeService + identifiants joueur.
func (r *ServiceRegistry) HomeCtx(ctx context.Context, slug string) (port.HomeService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	homeRepo := r.newHomeRepo(pdb)
	svc := service.NewHomeService(homeRepo, haloProvider).
		WithSocial(duckdb.NewSocialRepo(pdb), slug).
		WithSemanticAdapter(r.semanticFor(pdb.TitleSlug)).
		WithDataAdapter(r.dataAdapterForPDB(pdb)).
		WithXUID(pdb.XUID).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		WithSquadSessionTeammates(duckdb.NewSquadRepo(pdb), r.friendGamertagsResolver(pdb.XUID)).
		WithCareerLive(r.newCareerLiveService(pdb, homeRepo)).
		WithSkillBadgeResolver(skillBadgeResolverFor(pdb.TitleSlug)).
		// Score en MANCHES des tuiles d'accueil : MÊME table que la vue match, l'historique
		// et l'escouade — les quatre surfaces doivent dire le même nombre.
		WithRoundsDecide(r.roundsDecideFor(pdb)).
		// Rejeu 2D des tuiles de match (lien à côté de la playlist) : MÊME service que
		// l'endpoint /replay et l'Explorer — une seule résolution de chemin dans le
		// dépôt. Seul AvailableSet est appelé : un listing de dossier par requête.
		WithReplay(r.replayServiceFor(pdb)).
		WithReplay3D(r.replay3DSourceFor(pdb.TitleSlug)).
		// La carte favorite compte une variante de carte sous sa carte de base.
		WithMapGroups(r.mapGroupsFor(pdb)).
		WithAnalysisPending(r.analysisPendingFor(pdb)).
		WithDemoMode(r.cfg.DemoMode)
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// newHomeRepo construit un HomeRepo avec l'AssetURLAdapter du titre câblé
// quand disponible (fallback static FS pour les images map non encore
// peuplées dans map_images_registry — évite la dépendance à
// cmd/migrate-static-maps à chaque ajout de fichier static). Dégradation
// gracieuse : sans titleResolver ou sans adapter, le HomeRepo reste nu et
// ne fait que le lookup registry.
func (r *ServiceRegistry) newHomeRepo(pdb *duckdb.PlayerDB) *duckdb.HomeRepo {
	repo := duckdb.NewHomeRepo(pdb).
		WithKillSourceClassifier(r.killSourceClassifierFor(pdb)).
		WithPlaylistDisplay(r.playlistLabelConfigFor(pdb))
	// Phase 6 du plan CSR : injection du repo thresholds + saison courante.
	// Sans cette injection, le seuil par défaut (5) est utilisé partout, ce qui
	// est juste pour les saisons S3+ mais incorrect pour les historiques S1-S2.
	if pdb.Metadata != nil {
		csrSeasonID := ""
		if r.cfg != nil {
			// newHomeRepo n'a pas de ctx en paramètre ; le titre vient du pdb.
			csrSeasonID = r.cfg.CSRSeasonIDForTitle(context.Background(), pdb.TitleSlug, nil)
		}
		repo = repo.WithCSRThresholds(duckdb.NewCSRThresholdsRepo(pdb.Metadata), csrSeasonID)
	}
	if r.titleResolver == nil {
		return repo
	}
	adapter, err := r.titleResolver.AssetURL(pdb.TitleSlug)
	if err != nil || adapter == nil {
		return repo
	}
	return repo.WithAssetURL(adapter)
}

// MatchHistoryCtx retourne un MatchHistoryService + identifiants joueur.
func (r *ServiceRegistry) MatchHistoryCtx(ctx context.Context, slug string) (port.MatchHistoryService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	svc := service.NewMatchHistoryService(duckdb.NewMatchHistoryRepo(pdb).WithMapGroupRules(r.mapGroupRulesFor(pdb)), pdb.Gamertag).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		WithPlaylistDisplay(r.playlistLabelConfigFor(pdb)).
		// Flag « Prolongation » des lignes Explorer/historique : table
		// réglementaire du titre (regulation.toml). Titre sans table → nil.
		WithRegulation(r.regulationFor(pdb)).
		// Score en MANCHES sur les lignes Explorer/historique : même fichier de config,
		// autre table. Titre qui n'en déclare aucune → nil → tout reste en points.
		WithRoundsDecide(r.roundsDecideFor(pdb)).
		// Image du badge de palier des lignes Explorer/historique : MÊME résolveur
		// title-aware que la home (skill_rank_image_url de RecentMatchItem).
		WithSkillBadgeResolver(skillBadgeResolverFor(pdb.TitleSlug)).
		// Rejeu 2D des lignes (colonne « Rejeu » + filtre replay_scope) : MÊME service
		// que l'endpoint /replay et la Match View — une seule résolution de chemin dans
		// le dépôt. Seul AvailableSet est appelé : un listing de dossier par requête.
		WithReplay(r.replayServiceFor(pdb)).
		WithReplay3D(r.replay3DSourceFor(pdb.TitleSlug)).
		// Une variante de carte (« - Ranked », « Heavies ») compte sous sa carte de base : taux de
		// victoire par carte et briefing.
		WithMapGroups(r.mapGroupsFor(pdb)).
		// Vignette de carte des lignes (map_thumb_url) : nil sans la capability map.derived_images.
		WithMapThumbURL(r.mapThumbURLFor(pdb)).
		// Place et titre de fin de match des lignes de la page : le tableau des scores, sans film.
		WithFinalScoreboards(duckdb.NewFinalScoreboardRepo(pdb), pdb.XUID)
	// Lien page publique du match (Waypoint pour Infinite) via l'adapter du titre
	// (F3) : nil pour un titre sans page publique (H5) → pas de lien mort.
	if au := r.assetURLFor(pdb.TitleSlug); au != nil {
		svc = svc.WithAssetURL(au)
	}
	// Libellés d'outcome via outcomes.toml du titre (F4) : source de vérité au lieu
	// des littéraux FR ; fallback FR canonique si l'adapter est absent.
	if sem := r.semanticFor(pdb.TitleSlug); sem != nil {
		svc = svc.WithSemantic(sem)
	}
	if pdb.Metadata != nil {
		// PR2 placement X/Y : résolveur season_id → threshold (5 ou 10 selon
		// saison CSR). Fallback à 5 si absent. Cf. csr_thresholds_repo.go.
		svc = svc.WithCSRThresholds(duckdb.NewCSRThresholdsRepo(pdb.Metadata).Get)
	}
	// Gate du module classé du briefing Explorer (DEC-7) : capability
	// match.skill.snapshot, jamais le slug. Inoffensif pour la page Historique
	// (elle ne pose pas include_briefing → briefing étendu non construit).
	svc = svc.WithRankedCapable(r.titleSupportsLiveCSR(pdb))
	// Module « arme favorite » du briefing Explorer : MÊME factory que la Synthèse,
	// l'Explorer-cible et les Sessions (weaponKillsRepoFor — source de dégât du film
	// quand le titre la déclare, arme native du kill sinon). Pas de second chemin de
	// lecture. Le xuid accompagne le repo : le filtre du port se pose sur la colonne
	// xuid, jamais sur le gamertag.
	svc = svc.WithWeaponKillsRepo(r.weaponKillsRepoFor(pdb), pdb.XUID)
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// SquadCtx retourne un SquadService + identifiants joueur.
func (r *ServiceRegistry) SquadCtx(ctx context.Context, slug string) (port.SquadService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	svc := service.NewSquadService(duckdb.NewSquadRepo(pdb)).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag)
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// SquadV2Ctx retourne un SquadV2Service + identifiants joueur. Le service
// utilise un loader production qui résout (titleSlug, gamertag) → PlayerDB
// via le pool global, ce qui permet de charger les matchs des coéquipiers
// sans avoir leur player_slug — ils sont sélectionnés par gamertag dans l'UI.
func (r *ServiceRegistry) SquadV2Ctx(ctx context.Context, slug string) (port.SquadV2Service, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	loader := duckdb.NewSquadV2LoaderAdapter(r.resolveByGT)
	loader.SetWeaponKillsRepoFactory(r.weaponKillsRepoFor)
	// Le loader resout les DBs `shared` (events / weapons / medals) via le main
	// player ; on lui propage le gamertag de la session courante (chunk S11).
	loader.SetDefaultGamertag(pdb.Gamertag)
	svc := service.NewSquadServiceV2(loader).WithMapGroups(r.mapGroupsFor(pdb))
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// MatchExclusion retourne un MatchExclusionService pour le joueur, câblé sur
// un MatchRecomputer (recompute global perf_score + LUSR après chaque
// (dé)exclusion, en tâche de fond). metadataDBPath peut être vide → le recompute fonctionne
// sans bonus médailles.
func (r *ServiceRegistry) MatchExclusion(ctx context.Context, slug string) (port.MatchExclusionService, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	metadataPath := ""
	if pdb.Metadata != nil {
		metadataPath = pdb.Metadata.Path()
	}
	// Sprint B1 commit 13b : pdb.SharedDBPath() survit en mode B-swap où
	// pdb.Shared peut être nil. Provider passé pour coordonner avec readers.
	var provider sharedprovider.Provider
	if r.cfg != nil {
		provider = r.cfg.SharedProvider
	}
	recomputer := sync_pkg.NewMatchRecomputer(
		pdb.Player.Path(),
		pdb.SharedDBPath(),
		metadataPath,
		pdb.XUID,
		pdb.Gamertag,
		provider,
	).WithTitle(pdb.TitleSlug)
	return service.NewMatchExclusionService(
		duckdb.NewMatchExclusionRepo(pdb),
		recomputer,
	), nil
}

// TeammatesCtx retourne un TeammatesService + identifiants joueur.
//
// Le resolver des amis est branché sur r.friendStore quand le
// store est attaché (cf. WithSettingsStore). Sans store → comportement
// legacy : top dropdown brut sans filtre amis.
func (r *ServiceRegistry) TeammatesCtx(ctx context.Context, slug string) (port.TeammatesService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	// SessionBriefing mode squad : besoin d'un loader per-gamertag (le
	// playerMatchesAdapterFor est bound au main, ne sait pas charger les
	// canonical rows d'un coequipier different). On reutilise le SquadV2Loader.
	briefingLoader := duckdb.NewSquadV2LoaderAdapter(r.resolveByGT)
	briefingLoader.SetWeaponKillsRepoFactory(r.weaponKillsRepoFor)
	briefingLoader.SetDefaultGamertag(pdb.Gamertag)
	svc := teammates.NewTeammatesService(duckdb.NewSquadRepo(pdb), r.friendGamertagsResolver(pdb.XUID)).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		// Coéquipiers connus de la composition stricte (ADR 0033) : les profils du titre, puis
		// la MÊME lecture que les rencontres de la Carrière pour les amis hors registre.
		WithCoequipiersConnus(r.profilsDuTitre(pdb.TitleSlug), duckdb.NewCareerRepo(pdb).ResolveFriendXUIDs).
		WithSquadLoader(briefingLoader).
		WithMedalDefs(duckdb.NewMedalDefinitionsRepo(pdb)).
		// Précision native par arme (Halo 5) : table weapon_accuracy SHARED par titre →
		// le repo lié au PlayerDB du main charge la précision de tous les xuids de
		// l'escouade. Miroir du câblage Synthesis/Sessions ; nil-safe hors h5.
		WithWeaponAccuracyRepo(duckdb.NewWeaponAccuracyRepo(pdb)).
		// Rejeu 2D du tableau historique de l'escouade : MÊME service que l'endpoint
		// /replay et la Match View (une seule résolution de chemin dans le dépôt).
		// Seul AvailableSet est appelé : un listing de dossier par requête.
		WithReplay(r.replayServiceFor(pdb)).
		WithReplay3D(r.replay3DSourceFor(pdb.TitleSlug)).
		// Score en MANCHES du tableau historique de l'escouade : MÊME table que la vue
		// match et l'Explorateur, pour que les trois surfaces s'accordent.
		WithRoundsDecide(r.roundsDecideFor(pdb)).
		// Vignette de carte du tableau historique (map_thumb_url) : nil sans la capability map.derived_images.
		WithMapThumbURL(r.mapThumbURLFor(pdb)).
		// « Groupés ou isolés » de l'Emprise (plan Emprise vies, lot V3) : la portée COURANTE du
		// radar de chaque match, MÊME table que l'onglet Tactique (radarRangeFor).
		WithRadarRange(r.radarRangeFor(pdb)).
		// « Rôles de portée » (D22-5) : MÊME repo et MÊME classificateur que la Synthèse
		// et la page Sessions. Câblage INCONDITIONNEL — le repo rend
		// games.ErrCapabilityNotSupported pour un titre sans positions par kill et le
		// service omet le bloc. Jamais une comparaison de slug.
		WithMatchRange(duckdb.NewWeaponRangeRepo(pdb, r.killSourceClassifierFor(pdb))).
		// Onglet « Emprise » (lot L4) : la feuille de match (frags aux armes spéciales) est
		// écrite par tous les titres — câblage INCONDITIONNEL ; ses grandeurs du film passent par
		// le résumé d'usage ci-dessous, gated par film.usage_summary (D10). Jamais slug==.
		WithEmprise(duckdb.NewSquadEmpriseRepo(pdb, r.killSourceClassifierFor(pdb))).
		// « Analyse du film en cours » de l'Emprise : MÊME règle et MÊME porte de titre que l'accueil et la
		// vue match (film.kill_source) ; nil pour un titre sans elle.
		WithAnalysisPending(r.analysisPendingFor(pdb)).
		// Une variante de carte compte sous sa carte de base : filtre de cartes de l'Escouade.
		WithMapGroups(r.mapGroupsFor(pdb))
	// Axe « Objectif » (note d'objectif du match) du radar synergie : gated par la capability
	// match.objective.stats (Infinite ; absente pour Halo 5 → axe retiré de toutes
	// les séries). Source SHARED → couvre aussi les coéquipiers non suivis.
	if r.capabilitiesForPDB(pdb).Has(games.CapMatchObjectiveStats) {
		svc = svc.WithObjectiveTeamRepo(duckdb.NewObjectiveStatsRepo(pdb))
	}
	// Résumé d'usage (lectures communes des blocs d'usage et de l'Emprise) : MÊME repo que les
	// pages Sessions et Synthèse, sur le périmètre D2 de cette page (cf.
	// teammates_service_usage.go). Gated par film.usage_summary (Infinite ; absente pour Halo 5
	// → l'Emprise ne publie que la feuille de match, film_unsupported). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmUsageSummary) {
		svc = svc.WithUsageSummary(duckdb.NewSessionUsageRepo(pdb))
		// Bloc « formes retenues » (lot D2, 2026-09-13) : MÊME repo d'usage, plus les
		// colonnes d'objectif quand le titre les publie — deux gates indépendantes, la
		// seconde ne retirant que les cartes d'objectif. Le catalogue d'armes du titre
		// se lit à la requête depuis la racine du dépôt (noms des socles).
		var objectives port.SquadFormesObjectiveRepository
		if r.capabilitiesForPDB(pdb).Has(games.CapMatchObjectiveStats) {
			objectives = duckdb.NewObjectiveStatsRepo(pdb)
		}
		svc = svc.WithSquadFormes(duckdb.NewSessionUsageRepo(pdb), objectives, r.replayLabels())
	}
	// Historique d'objectif (« Rapport de force, soirée après soirée », D6) : le titre qui
	// publie les stats d'objectif dit aussi quels modes l'historique écarte (le drapeau neutre,
	// lu dans la source unique des sous-modes objectif). Même gate que les colonnes d'objectif
	// qu'il lit ; jamais une comparaison de slug. Sans lui, l'historique n'écarte aucun mode.
	if r.capabilitiesForPDB(pdb).Has(games.CapMatchObjectiveStats) {
		svc = svc.WithObjectiveHistory(skillchain.IsNeutralFlagSubMode)
	}
	// Placement des vies (« Groupés ou isolés », plan Emprise vies, lot V3) : MÊME porte que les
	// vies au sync, film.kill_positions (Infinite ; absente pour Halo 5 → bloc absent, journalisé
	// en Debug par le service). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmKillPositions) {
		svc = svc.WithLifePlacement(duckdb.NewSquadLifePlacementRepo(pdb))
	}
	// Ressource véhicules de l'Emprise (plan Emprise véhicules, lot L7.3) : la capability fine
	// film.vehicle_usage, celle de sa dérivation au sync (Infinite ; absente pour Halo 5 → ressource
	// absente, journalisé en Debug par le service). Le classificateur de source de dégât est celui de
	// la Répartition des frags. Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmVehicleUsage) {
		svc = svc.WithVehicleUsage(duckdb.NewSquadVehicleRepo(pdb, r.killSourceClassifierFor(pdb)))
	}
	// Mainmise de la section Dynamique (part du temps en tete du score, par match) : la capability
	// fine film.lead_share (absente pour Halo 5 -> serie absente). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmLeadShare) {
		svc = svc.WithLeadShare(duckdb.NewLeadShareRepo(pdb))
	}
	// Roles MVP et LVP par membre : la capability fine film.role_timeline (absente -> bloc absent).
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmRoleTimeline) {
		svc = svc.WithRoleTimeline(duckdb.NewRoleTimelineRepo(pdb))
	}
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// friendGamertagsResolver construit un resolver lisant, à chaque appel, la liste
// d'amis DU JOUEUR consulté (data/global/player_friends.json). Le xuid est celui
// du profil résolu (`pdb.XUID`) : deux joueurs de la même instance n'ont plus la
// même liste. Retourne nil si aucun store d'amis n'est attaché ou si le profil
// n'a pas de xuid — le service tourne alors sans filtre amis.
func (r *ServiceRegistry) friendGamertagsResolver(xuid string) teammates.FriendGamertagsResolver {
	if r.friendStore == nil || xuid == "" {
		return nil
	}
	return func(ctx context.Context) []string {
		friends, err := r.friendStore.Get(xuid)
		if err != nil {
			slog.WarnContext(ctx, "player_friends_load_failed", "err", err, "xuid", xuid)
			return nil
		}
		return friends
	}
}

// profilsDuTitre rend la lecture des profils déclarés du titre (db_profiles.json, relu à chaque
// appel) : le registre des coéquipiers connus de l'Escouade. nil sans configuration — la page
// n'a alors de connus que les amis que la lecture résout.
func (r *ServiceRegistry) profilsDuTitre(titleSlug string) teammates.ProfilsDuTitre {
	if r.cfg == nil {
		return nil
	}
	cfg := r.cfg
	return func(context.Context) ([]domain.PlayerSummary, error) {
		return cfg.LoadPlayers(titleSlug)
	}
}

// ─── Sprint 54 : Compare + Leaderboard ───────────────────────────────────────

// Compare retourne un CompareService pour le joueur (slug = joueur A).
// Le PlayerStatsProvider (Waypoint) est injecté via DefaultHaloProvider.
// Le contexte est enrichi avec les HaloTokens pour que FetchRemoteStats puisse
// s'authentifier auprès de Waypoint même si la session HTTP ne porte pas de tokens.
func (r *ServiceRegistry) Compare(ctx context.Context, slug string) (port.CompareService, context.Context, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, ctx, "", "", err
	}
	// r.remoteStats (CachedStatsProvider) plutôt que haloProvider direct : Compare
	// bénéficie du même cache TTL 5 min + singleflight que l'Explorer (dédup +
	// latence réduite sur les cibles consultées en parallèle).
	svc := service.NewCompareService(
		duckdb.NewCompareRepo(pdb),
		r.remoteStats,
		pdb.XUID,
		pdb.TitleSlug,
	).WithLiveIdentity(r.newCareerLiveService(pdb, r.newHomeRepo(pdb))).
		WithLiveGamertagResolver(r.liveGamertagResolver). // nil-safe (no-op en démo)
		// Profil d'armes : câblage INCONDITIONNEL, MÊMES repos que la Synthèse et les
		// Séries temporelles. Ce sont EUX qui savent si ce titre a un registre d'armes
		// et des positions par kill — ils rendent games.ErrCapabilityNotSupported et le
		// service omet le bloc concerné. Un `if capability` ici prendrait la même
		// décision à deux endroits qui divergeraient (même motif que Timeseries,
		// registry_pages.go).
		WithWeaponProfile(
			r.weaponKillsRepoFor(pdb),
			duckdb.NewWeaponRangeRepo(pdb, r.killSourceClassifierFor(pdb)),
			r.weaponImageURLFor(pdb),
		)
	csrSeasonID := ""
	if r.cfg != nil {
		csrSeasonID = r.cfg.CSRSeasonIDForTitle(ctx, pdb.TitleSlug, nil)
	}
	// CSR live (Compare) : provider spécifique Infinite → gate capability (F2).
	if r.titleSupportsLiveCSR(pdb) {
		svc = svc.WithCSR(r.newExplorerCSRProvider(), csrSeasonID)
	}
	// Catalogue de rangs carrière (même source que le profil de combat) pour
	// afficher le rang en titre ("Général Platine VI") plutôt qu'en numéro.
	if sem := r.semanticFor(pdb.TitleSlug); sem != nil {
		svc = svc.WithRanks(sem.Ranks())
	}
	enriched := r.enrichWithHaloTokens(ctx, pdb)
	return svc, enriched, pdb.XUID, pdb.Gamertag, nil
}

// Leaderboard retourne un LeaderboardService pour le joueur.
func (r *ServiceRegistry) Leaderboard(ctx context.Context, slug string) (port.LeaderboardService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	svc := service.NewLeaderboardService(duckdb.NewLeaderboardRepo(pdb))
	return svc, pdb.XUID, pdb.Gamertag, nil
}

// ─── Sprint 55 : Synthesis (extrait de Squad) ────────────────────────────────

// SynthesisCtx retourne un SynthesisService + identifiants joueur.
// Sprint 55 D1 : séparé de SquadCtx pour refléter la frontière produit.
func (r *ServiceRegistry) SynthesisCtx(ctx context.Context, slug string) (port.SynthesisService, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, "", "", err
	}
	svc := service.NewSynthesisService(duckdb.NewSynthesisRepo(pdb)).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		WithPersonalScoreAwardsRepo(duckdb.NewPersonalScoreAwardsRepo(pdb), pdb.XUID).
		WithWeaponKillsRepo(r.weaponKillsRepoFor(pdb)).
		WithWeaponAccuracyRepo(duckdb.NewWeaponAccuracyRepo(pdb)).
		// Records de distance par arme : câblage INCONDITIONNEL, comme la portée des Séries
		// temporelles (registry_pages.go) — le repo seul décide qu'un titre n'a pas de
		// positions par kill (games.ErrCapabilityNotSupported), un `if capability` ici
		// prendrait la même décision à deux endroits.
		WithWeaponRangeRepo(duckdb.NewWeaponRangeRepo(pdb, r.killSourceClassifierFor(pdb))).
		// « Analyse du film en cours » des records de distance : MÊME règle et MÊME porte de titre que
		// l'accueil, la vue match et l'Escouade (film.kill_source) ; nil pour un titre sans elle.
		WithAnalysisPending(r.analysisPendingFor(pdb)).
		// Une variante de carte compte sous sa carte de base : filtre de cartes de la Synthèse.
		WithMapGroups(r.mapGroupsFor(pdb))
	if a := r.dataAdapterForPDB(pdb); a != nil {
		svc = svc.WithDataAdapter(a)
	}
	// Titres à commendations NATIVES (Halo 5) : véhicules détruits (match_commendations)
	// et vol à la tire (médailles Hijack/Skyjack, medals_earned) — personal_score_awards
	// y est vide. Capability-gated, jamais slug== (parité titleHasNativeKillMechanics —
	// cf. capabilitiesForPDB).
	if r.capabilitiesForPDB(pdb).Has(games.CapCommendationsNative) {
		svc = svc.WithVehicleDestructionStatsRepo(duckdb.NewVehicleCommendationStatsRepo(pdb))
	}
	// KPI objectifs (CTF/Zones/Oddball) : gated par la capability match.objective.stats
	// (Infinite ; absente pour Halo 5 → bloc objective_stats omis). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapMatchObjectiveStats) {
		svc = svc.WithObjectiveStatsRepo(duckdb.NewObjectiveStatsRepo(pdb))
	}
	return svc, pdb.XUID, pdb.Gamertag, nil
}
