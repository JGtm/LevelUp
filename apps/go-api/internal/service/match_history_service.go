// Package service - MatchHistoryService : pagination et enrichissement de l'historique.
//
// Port Go de match_history_service.py (apps/api/app/services/match_history_service.py).
//
// Le code est decoupe en fichiers thematiques pour respecter la limite des
// 500 lignes par fichier (CLAUDE.md). Ce fichier contient le type service,
// constants, constructor, Withers, GetPage et loadBriefingKPIs. Les autres
// responsabilites vivent dans :
//
//   - match_history_service_filters.go : filtres (sessions, ranked,
//     outcomes, tiers, explorer date/
//     types/playlists/maps/modes/squad/
//     whitelist) + sessions labels +
//     filterMatchHistoryRows global +
//     ExportCSV
//   - match_history_service_enrich.go  : toFilterMatchRow + computeMapWinRates +
//     enrichRows/enrichRow + sortItems +
//     paginate + format helpers
package service

import (
	"context"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/mapgroups"
)

// Labels de scope/contexte partagés entre filters, tri, options Explorer.
// Externalisés pour goconst (utilisés à plusieurs endroits + côté tests).
const (
	scopeKills         = "kills"
	scopeSessions      = "sessions"
	scopeRanked        = "ranked"
	scopeUnranked      = "unranked"
	scopeSolo          = "solo"
	scopeSquad         = "squad"
	expTypePVPRanked   = "PVP classé"
	expTypePVPUnranked = "PVP non classé"
	expTypePVE         = "PVE"
)

// availableSortFields est la liste des champs de tri autorisés.
var availableSortFields = []string{
	"start_time", "outcome_code", "performance_score_relative",
	"team_mmr", "delta_mmr", "win_rate_hist",
	"kda", scopeKills,
}

// availableColumns expose les colonnes disponibles dans MatchHistoryRow.
var availableColumns = []string{
	"match_id", "start_time", "outcome_label", "score_label",
	"map_ui", "mode_ui", "playlist_label",
	"team_mmr", "enemy_mmr", "delta_mmr",
	"win_rate_hist", "performance_score_relative",
	"average_life_mmss", "match_url",
}

// MatchHistoryService construit la réponse paginée pour la page historique.
type MatchHistoryService struct {
	repo           port.MatchHistoryRepository
	waypointPlayer string
	// playerMatchesRepo (optionnel) : utilisé pour charger les canonical rows
	// nécessaires au calcul de BriefingKPIs (alimente <SessionBriefing> en haut
	// de page). Si non câblé, BriefingKPIs reste nil → briefing absent côté front.
	playerMatchesRepo port.PlayerMatchesRepository
	titleSlug         string
	gamertag          string
	// csrThreshold (optionnel) : callback pour résoudre le threshold de
	// placement CSR par saison (5 depuis S3, 10 avant). Si nil, fallback à 5.
	// Utilisé par applyMatchPlacements pour calculer PlacementDone/Total.
	csrThreshold CSRThresholdResolver
	// assetURL (optionnel) : adapter d'URLs d'assets du titre, utilisé pour le
	// lien vers la page publique du match (Waypoint pour Infinite). nil ou titre
	// sans page publique → pas de lien (dégradation gracieuse, F3).
	assetURL games.TitleAssetURLAdapter
	// semantic (optionnel) : adapter sémantique du titre, utilisé pour résoudre les
	// libellés d'outcome depuis outcomes.toml (source de vérité) plutôt qu'en dur (F4),
	// DANS LA LOCALE DE LA REQUÊTE depuis le 2026-09-07. nil → repli FR (outcome_label.go).
	semantic games.TitleSemanticAdapter
	// rankedCapable indique si le titre expose la capability match.skill.snapshot
	// (gate du module classé du briefing Explorer, DEC-7). Injecté par le wiring
	// via WithRankedCapable, jamais dérivé d'un slug (ratchet ADR 0025). Faux par
	// défaut → module classé toujours omis (dégradation propre H5).
	rankedCapable bool
	// playlistDisplay : résolution title-aware du libellé de playlist (strip de
	// catégorie + override playlist_labels.toml), même chokepoint que la Match View
	// et les tuiles home. Zéro-valeur = no-op. Alimente l'Explorer + l'historique.
	playlistDisplay analysis.PlaylistLabelConfig
	// regulationSeconds : temps réglementaire par game_variant_name du TITRE
	// COURANT (regulation.toml, chargé au boot comme les autres mappings). Socle
	// du flag « Prolongation » des lignes Explorer/historique. Nil/vide → aucun
	// flag (titre sans mesure). Jamais de comparaison de slug : la table EST le titre.
	regulationSeconds map[string]int
	// roundsDecide : game_variant_name → le RÉSULTAT se lit en MANCHES (même
	// regulation.toml, table [rounds_decide]). Nil/vide → tout reste en points, le
	// comportement d'avant le 2026-08-29. Jamais de comparaison de slug : la table EST le titre.
	roundsDecide map[string]bool
	// skillBadgeResolver : résolveur d'URL d'image de badge de palier du TITRE
	// courant, injecté par le wiring (jamais dérivé d'un slug ici — ADR 0025).
	// Nil → colonne « Rang » en texte localisé, comme avant (H5, titre sans badge).
	skillBadgeResolver func(tierEN string, subTier int) string
	// weaponKillsRepo / weaponKillsXUID (optionnels) : lecteur des frags par arme du
	// titre et identité du joueur pour qui les lire, injectés ENSEMBLE par le wiring
	// (WithWeaponKillsRepo). Alimentent le module « arme favorite » du briefing
	// Explorer. Le xuid voyage avec le repo parce que le filtre du port se pose sur la
	// colonne xuid des deux lecteurs — jamais sur le gamertag, qui passe par une
	// jointure d'alias. Non câblé → module omis (dégradation propre).
	weaponKillsRepo port.WeaponKillsRepository
	weaponKillsXUID string
	// replaySvc (optionnel) : service de rejeu 2D, appelé UNE FOIS par requête pour
	// lister les matchs ayant un artefact (colonne « Rejeu » + filtre replay_scope).
	// Nil → aucune ligne ne porte de rejeu (titre sans film cuit, dégradation propre).
	replaySvc port.ReplayService
	// replay3D (optionnel) : lecture en mémoire de la scène 3D du bureau (index de la préparation), pour le
	// repère « rejeu 3D » de la colonne « Rejeu » et le filtre « Avec rejeu 3D ». Nil → aucun repère.
	replay3D port.Replay3DAvailabilitySource
	// mapGroups (optionnel) : table des groupes de cartes (une variante est comptée sous sa carte de
	// base). Nil → chaque identifiant de carte reste seul.
	mapGroups port.MapGroupReader
	// mapThumb (optionnel) : résolveur d'URL de la vignette de carte des lignes. Nil -> pas de vignette.
	mapThumb domain.MapThumbURLFunc
	// finalScoreboards / finalScoreboardsXUID (optionnels) : place et titre de fin de match des lignes
	// de la page (match_history_service_placement.go). Nil -> lignes sans place.
	finalScoreboards     port.FinalScoreboardRepository
	finalScoreboardsXUID string
}

// NewMatchHistoryService crée un MatchHistoryService.
func NewMatchHistoryService(repo port.MatchHistoryRepository, waypointPlayer string) *MatchHistoryService {
	return &MatchHistoryService{repo: repo, waypointPlayer: waypointPlayer}
}

// WithAssetURL injecte l'adapter d'URLs d'assets du titre (lien page publique du
// match). Sans injection, aucun lien n'est produit (dégradation gracieuse, F3).
func (s *MatchHistoryService) WithAssetURL(a games.TitleAssetURLAdapter) *MatchHistoryService {
	s.assetURL = a
	return s
}

// WithSemantic injecte l'adapter sémantique du titre (libellés d'outcome résolus
// depuis outcomes.toml, source de vérité). Sans injection, fallback FR canonique. F4.
func (s *MatchHistoryService) WithSemantic(a games.TitleSemanticAdapter) *MatchHistoryService {
	s.semantic = a
	return s
}

// WithPlaylistDisplay injecte la config d'affichage title-aware du libellé de
// playlist (strip catégorie + overrides data-driven). Optionnel : zéro-valeur =
// libellés bruts. Même chokepoint que la Match View et les tuiles home. BUG-5.
func (s *MatchHistoryService) WithPlaylistDisplay(cfg analysis.PlaylistLabelConfig) *MatchHistoryService {
	s.playlistDisplay = cfg
	return s
}

// WithRegulation injecte la table `game_variant_name → temps réglementaire`
// (secondes) du titre courant, socle du flag « Prolongation » des lignes
// Explorer/historique. Sans injection (ou table vide) : aucun flag.
func (s *MatchHistoryService) WithRegulation(regulationSeconds map[string]int) *MatchHistoryService {
	s.regulationSeconds = regulationSeconds
	return s
}

// WithRoundsDecide injecte la table `game_variant_name → le résultat se lit en MANCHES`
// (regulation.toml [rounds_decide]). Sans injection, les lignes affichent le score de
// l'API — jamais une régression.
func (s *MatchHistoryService) WithRoundsDecide(roundsDecide map[string]bool) *MatchHistoryService {
	s.roundsDecide = roundsDecide
	return s
}

// WithSkillBadgeResolver injecte le résolveur d'URL d'image de badge de palier du
// titre courant — même résolveur title-aware que la home (RecentMatchItem.
// skill_rank_image_url). Sans injection : aucune image, la colonne « Rang » reste
// le libellé texte du palier (dégradation gracieuse).
func (s *MatchHistoryService) WithSkillBadgeResolver(f func(tierEN string, subTier int) string) *MatchHistoryService {
	s.skillBadgeResolver = f
	return s
}

// WithReplay injecte le service de rejeu 2D — MÊME service que l'endpoint /replay et
// que la Match View (une seule résolution de chemin dans le dépôt). Seul AvailableSet
// est appelé ici : un listing de dossier par requête, jamais un accès disque par ligne.
// Sans injection : has_replay reste faux partout et le filtre replay_scope ne garde
// rien en mode « avec rejeu » (état d'un titre sans artefact — dégradation gracieuse).
func (s *MatchHistoryService) WithReplay(svc port.ReplayService) *MatchHistoryService {
	s.replaySvc = svc
	return s
}

// WithReplay3D injecte la lecture de la scène 3D : les lignes portent has_replay_3d et le filtre replay_scope
// accepte « with_3d ». Sans injection, ou hors bureau, aucune ligne ne porte le repère.
func (s *MatchHistoryService) WithReplay3D(src port.Replay3DAvailabilitySource) *MatchHistoryService {
	s.replay3D = src
	return s
}

// WithMapGroups injecte le lecteur des groupes de cartes : le taux de victoire par carte et le
// briefing comptent une variante sous sa carte de base. Sans injection, aucune variante n'est regroupée.
func (s *MatchHistoryService) WithMapGroups(r port.MapGroupReader) *MatchHistoryService {
	s.mapGroups = r
	return s
}

// replayAvailability résout UNE FOIS par requête ce que les lignes savent du rejeu : le listing des artefacts 2D
// (un listing de dossier) et la lecture de la scène 3D (en mémoire). Service non câblé ou listing en échec (déjà
// journalisé par le service de rejeu) : rien, la page se sert sans la colonne plutôt qu'en 500.
func (s *MatchHistoryService) replayAvailability(ctx context.Context) *replayPresence {
	if s.replaySvc == nil {
		return nil
	}
	set, err := s.replaySvc.AvailableSet(ctx)
	if err != nil {
		return nil
	}
	p := &replayPresence{twoD: set}
	if s.replay3D != nil {
		p.scene = s.replay3D()
	}
	return p
}

// rowFormatters construit les résolveurs title-agnostic injectés dans
// l'enrichissement d'une ligne : URL de page publique du match (F3, via l'adapter
// d'assets + gamertag) et CLÉ canonique d'outcome (F4, via l'adapter sémantique). Champs
// nil si l'adapter correspondant n'est pas câblé → dégradation gracieuse.
//
// replays : ensemble des matchs ayant un artefact de rejeu, résolu une fois par
// requête par l'appelant (nil = aucun rejeu publié sur les lignes).
func (s *MatchHistoryService) rowFormatters(replays *replayPresence, groups domain.GroupesDeCartes) rowFormatters {
	f := rowFormatters{replays: replays, mapGroups: groups, mapThumb: s.mapThumb}
	// Libellé de playlist résolu via le chokepoint unique (strip + override) —
	// même « Super Fiesta » que la Match View / les tuiles home.
	cfg := s.playlistDisplay
	f.playlistLabel = cfg.DisplayIn
	f.regulation = s.regulationSeconds
	f.roundsDecide = s.roundsDecide
	f.skillBadgeURL = s.skillBadgeResolver
	if s.assetURL != nil {
		gt := s.waypointPlayer
		f.matchURL = func(matchID string) string { return s.assetURL.PlayerMatchWebURL(gt, matchID) }
	}
	// Clé d'issue : traduite depuis le raw_code du TITRE (outcomes.toml), via le chokepoint
	// unique du dépôt. Le jeu d'outcomes est résolu UNE FOIS ici, pas par ligne. Adapter
	// absent ou code non mappé par le titre → repli Halo-only (le code brut reste
	// exploitable ; ce n'est pas un mot fabriqué, juste la MÊME clé qu'un titre Halo aurait
	// mappée).
	outcomes := outcomesOf(s.semantic)
	f.outcomeKey = func(code int) string {
		if key := outcomeKey(outcomes, code); key != "" {
			return key
		}
		return outcomeKeyFromHaloCode(code)
	}
	return f
}

// OutcomeText résout le TEXTE de l'issue depuis le titre, dans la LOCALE de la requête —
// SEULE surface qui a besoin d'un texte rendu côté serveur : l'export CSV
// (handlers/match_history.go, Export) est un fichier direct, sans JS pour localiser. Le
// JSON de l'API sert la clé (MatchHistoryRow.Outcome) ; ici seulement, pour la même raison
// que rowFormatters, le mot vient de outcomes.toml — jamais une map Go (D5, 2026-09-07).
func (s *MatchHistoryService) OutcomeText(ctx context.Context, code int) string {
	return outcomeText(outcomesOf(s.semantic), ctxkeys.Locale(ctx), code)
}

// WithPlayerMatchesRepo injecte le loader canonical-aware utilisé pour calculer
// BriefingKPIs (composant <SessionBriefing> en haut de la page Stats).
// Dégradation gracieuse si non câblé : BriefingKPIs reste nil.
func (s *MatchHistoryService) WithPlayerMatchesRepo(repo port.PlayerMatchesRepository, titleSlug, gamertag string) *MatchHistoryService {
	s.playerMatchesRepo = repo
	s.titleSlug = titleSlug
	s.gamertag = gamertag
	return s
}

// WithCSRThresholds injecte le résolveur season_id → threshold de placement CSR.
// Sans appel, le service utilise le default (5, S3+). Côté tests : laisser nil
// pour valider le fallback ; côté prod : passer (*duckdb.CSRThresholdsRepo).Get.
func (s *MatchHistoryService) WithCSRThresholds(resolver CSRThresholdResolver) *MatchHistoryService {
	s.csrThreshold = resolver
	return s
}

// WithRankedCapable déclare que le titre expose la capability match.skill.snapshot
// (gate du module classé du briefing Explorer, DEC-7). Câblé par le wiring depuis
// titleSupportsLiveCSR. Sans appel : module classé toujours omis.
func (s *MatchHistoryService) WithRankedCapable(capable bool) *MatchHistoryService {
	s.rankedCapable = capable
	return s
}

// WithWeaponKillsRepo injecte le lecteur des frags par arme ET l'identité du joueur
// pour qui les lire (module « arme favorite » du briefing Explorer). Les deux voyagent
// ensemble comme dans WithPlayerMatchesRepo : un repo sans xuid ne sait rien filtrer.
// Sans appel : module omis.
func (s *MatchHistoryService) WithWeaponKillsRepo(repo port.WeaponKillsRepository, xuid string) *MatchHistoryService {
	s.weaponKillsRepo = repo
	s.weaponKillsXUID = xuid
	return s
}

// GetPage charge tous les matchs, applique filtres+pagination et retourne la réponse.
func (s *MatchHistoryService) GetPage(
	ctx context.Context,
	req domain.MatchHistoryQueryRequest,
) (domain.MatchHistoryPageResponse, error) {
	rawRows, err := s.repo.LoadAll(ctx)
	if err != nil {
		return domain.MatchHistoryPageResponse{}, fmt.Errorf("MatchHistoryService.GetPage: %w", err)
	}
	totalUnfiltered := len(rawRows)

	// Rejeu 2D : la présence d'artefact est résolue UNE FOIS pour toute la requête
	// (un listing de dossier), puis consultée en O(1) — par le filtre replay_scope
	// comme par la colonne « Rejeu » de chaque ligne.
	replays := s.replayAvailability(ctx)

	// Placement (X/Y) calculé sur l'ensemble brut AVANT filtrage : la
	// stratégie LUSR (10 plus anciens par chaîne) a besoin de l'ordre
	// chronologique global pour rester stable quels que soient les filtres
	// Explorer appliqués ensuite.
	applyMatchPlacements(ctx, rawRows, s.csrThreshold)

	// Exclusions manuelles — avant tout autre filtrage
	rawRows = filterExcludedRows(rawRows)

	// Filtrage (réutilise la logique pure du FiltersService)
	filtered := filterMatchHistoryRows(rawRows, req.Filters)

	// §5 plan Squad/Sessions : filtre multi-sessions solo (post-FilterContext).
	if len(req.PickedSoloSessionLabels) > 0 || len(req.PickedSquadSessionLabels) > 0 {
		filtered = filterMatchHistoryRowsBySessions(filtered, req.PickedSoloSessionLabels, req.PickedSquadSessionLabels)
	}

	// Capture des rows post-cascade post-PickedSoloSessions, avant tout filtre
	// Explorer (ranked/outcome/skill/perf + Explorer-cascade). C'est la base pour
	// le calcul des "available_*" cascade-aware avec sémantique OR.
	baseForExplorerOptions := filtered

	// Filtres supplémentaires (ranked context, outcome, skill tier, perf tier).
	filtered = filterByRankedContext(filtered, req.RankedContext)
	filtered = filterByOutcome(filtered, req.OutcomeFilter)
	filtered = filterBySkillTier(filtered, req.SkillTiers, req.RankedContext)
	filtered = filterByPerfTiers(filtered, req.PerfTiers)

	// Options Explorer disponibles calculées AVANT les filtres Explorer additionnels.
	availExpTypes, availPlaylists, availMaps, availModes := computeExplorerAvailableOptions(filtered, i18n.FromContext(ctx))
	// GH6-1 : LABEL des types d'expérience localisé (EN sous locale EN), VALUE FR
	// intacte (clé de filtre + cascade front). Miroir GH5-2 (Omnibar).
	availExpTypeOpts := experienceTypeOptionsForLocale(availExpTypes, ctxkeys.Locale(ctx))

	// Options Explorer-spécifiques avec count cascade-aware (sémantique OR au sein
	// d'une dimension, AND entre dimensions). Calculées sur baseForExplorerOptions
	// pour que chaque dimension reflète "ce qu'on aurait si on cochait X".
	availOutcomes := computeAvailableOutcomes(baseForExplorerOptions, req, replays)
	availPerfTiers := computeAvailablePerfTiers(baseForExplorerOptions, req, replays)
	availSkillTiers := computeAvailableSkillTiers(baseForExplorerOptions, req, replays)
	availRankedCtxs := computeAvailableRankedContexts(baseForExplorerOptions, req, replays)
	availSquadScopes := computeAvailableSquadScopes(baseForExplorerOptions, req, replays)

	// Filtres Explorer additionnels (date, experience, playlist, carte, mode, squad, match ID).
	filtered = applyExplorerMatchFilters(filtered, req, replays)

	totalScoped := len(filtered)

	// Calcul win_rate par carte sur l'histotique complet (avant filtre)
	groups := mapgroups.Load(ctx, s.mapGroups)
	mapWinRates := computeMapWinRates(rawRows, groups)

	// Enrichissement
	items := enrichRows(filtered, mapWinRates, s.rowFormatters(replays, groups), i18n.FromContext(ctx))

	// Tri
	sortItems(items, req.SortField, req.SortDir)

	// Pagination
	page, pageItems := paginate(items, req.Pagination)
	s.attachPlacements(ctx, pageItems)

	var exportHint *domain.ExportHint
	if req.IncludeExportHint && totalScoped > 0 {
		exportHint = &domain.ExportHint{
			FileName:      "levelup_matches.csv",
			EstimatedRows: totalScoped,
		}
	}

	// §5 plan Squad/Sessions : sessions dispo dérivées de l'ensemble brut
	// (avant filtrage scope) pour permettre au front de proposer le picker
	// solo/squad indépendamment du filtre période courant.
	sessionLabels := buildMatchHistorySessionLabels(rawRows)

	// Chargement canonical unique du scope → KPIs personnels (BriefingKPIs,
	// consommé par la page Stats à l'identique). Best-effort : nil si indisponible.
	scoped := s.loadCanonicalForScope(ctx, filtered)
	briefingKPIs := s.kpisFromScoped(scoped)

	// Briefing étendu de l'Explorer (mode Matchs) : uniquement sur opt-in de la
	// requête (IncludeExplorerBriefing). La page Historique/Stats ne pose pas le
	// flag → réponse inchangée. Baseline/dimensions/tendance sont bâtis sur les
	// raw rows (libellés FR déjà résolus, post-exclusions = baseline DEC-3) ;
	// socle KPIs + module classé réutilisent les canonical KPIs.
	var briefing *domain.ExplorerBriefing
	if req.IncludeExplorerBriefing {
		briefing = s.buildExplorerBriefing(ctx, filtered, rawRows)
	}

	return domain.MatchHistoryPageResponse{
		Summary: domain.MatchHistoryQuerySummary{
			TotalMatchesScoped:       totalScoped,
			TotalMatchesUnfiltered:   totalUnfiltered,
			PeriodLabel:              buildPeriodLabel(req.Filters),
			ActiveFilterMode:         req.Filters.FilterMode,
			AvailableExperienceTypes: availExpTypeOpts,
			AvailablePlaylists:       availPlaylists,
			AvailableMaps:            availMaps,
			AvailableModes:           availModes,
			AvailableOutcomes:        availOutcomes,
			AvailablePerfTiers:       availPerfTiers,
			AvailableSkillTiers:      availSkillTiers,
			AvailableRankedContexts:  availRankedCtxs,
			AvailableSquadScopes:     availSquadScopes,
		},
		Table: domain.MatchHistoryTable{
			Items:      pageItems,
			Pagination: page,
		},
		AvailableSortFields: availableSortFields,
		AvailableColumns:    availableColumns,
		ExportHint:          exportHint,
		SessionLabels:       sessionLabels,
		BriefingKPIs:        briefingKPIs,
		Briefing:            briefing,
	}, nil
}

// loadCanonicalForScope charge une seule fois les canonical rows du joueur et
// retourne le sous-ensemble dont le match_id appartient au scope filtré. Best-
// effort : nil si le loader canonical n'est pas câblé ou si le chargement échoue
// (le briefing dégrade proprement — socle sans KPIs plutôt que 500).
func (s *MatchHistoryService) loadCanonicalForScope(
	ctx context.Context, filtered []domain.MatchHistoryRawRow,
) []canonical.PlayerMatchRow {
	if s.playerMatchesRepo == nil || s.titleSlug == "" || s.gamertag == "" || len(filtered) == 0 {
		return nil
	}
	canonicalRows, cerr := s.playerMatchesRepo.LoadPlayerMatches(
		ctx, s.titleSlug, s.gamertag, port.PlayerMatchFilters{},
	)
	if cerr != nil {
		slog.WarnContext(ctx, "match_history.briefing_kpis.load_failed", "err", cerr)
		return nil
	}
	keep := make(map[string]struct{}, len(filtered))
	for _, r := range filtered {
		keep[r.MatchID] = struct{}{}
	}
	scoped := make([]canonical.PlayerMatchRow, 0, len(filtered))
	for _, c := range canonicalRows {
		if _, ok := keep[c.Summary.MatchID]; ok {
			scoped = append(scoped, c)
		}
	}
	return scoped
}

// kpisFromScoped agrège les KPIs personnels du scope canonical (BriefingKPIs,
// consommé à l'identique par la page Stats). nil si le scope est vide.
func (s *MatchHistoryService) kpisFromScoped(scoped []canonical.PlayerMatchRow) *domain.KPIStats {
	if len(scoped) == 0 {
		return nil
	}
	kpis := analysis.ComputeKPIStats(scoped, games.EffectiveHpToKill(s.titleSlug))
	return &kpis
}

// filterMatchHistoryRowsBySoloSessions garde les rows dont SessionLabel
// figure dans labels et qui sont des sessions solo (IsWithFriends=FALSE).
// Les rows sans label sont exclues. Comparaison case-sensitive (les labels
// sont des identifiants normalisés côté ingestion).
