// Package service — SessionPageService : page détail de session avec suggestion de comparaison.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/legacymatch"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
)

// errCodeSessionNotFound est le code machine renvoyé quand une session
// explicitement demandée est introuvable (ADR 0029, Couche B).
const errCodeSessionNotFound = "session_not_found"

// SessionPageService construit la page de détail d'une session.
type SessionPageService struct {
	statsRepo port.StatsRepository
	// playerMatchesRepo (P4.1, ADR 0011) : loader canonical-aware optionnel.
	// TODO P4.3 : retirer le converter quand les analyses session_page
	// (extractSessionLabels, buildCompareEntry, buildSessionDetailRows, etc.)
	// consommeront canonical.
	playerMatchesRepo port.PlayerMatchesRepository
	titleSlug         string
	gamertag          string
	// weaponKillsRepo (P5) : loader weapon_kills agrégé pour la répartition des frags
	// (sunburst v2) de la session. Optionnel — nil → FragDistribution best-effort
	// (classes API servies, ventilation gun retombant dans « Non attribué »).
	weaponKillsRepo port.WeaponKillsRepository
	// mapThumb (optionnel) : résolveur d'URL de la vignette de carte des lignes de match. Nil -> pas de vignette.
	mapThumb domain.MapThumbURLFunc
	// weaponAccuracyRepo : loader weapon_accuracy agrégé pour le graphe « Précision
	// par arme » de la session (Halo 5 natif, MIROIR de weaponKillsRepo). Optionnel —
	// nil ou capability absente (Infinite) → WeaponAccuracy best-effort nil (le front
	// retombe sur « Détails des frags »).
	weaponAccuracyRepo port.WeaponAccuracyRepository
	// csrThreshold (optionnel) : résolveur season_id → seuil placement CSR (5 ou 10).
	// Sans lui, applyMatchPlacements retombe sur le défaut (5). Cf. match_history_placement.go.
	csrThreshold CSRThresholdResolver
	// expectedAssistsModels / expectedAssistsCoefs (optionnels) : résolution des
	// assists attendus (chaîne personnel → populationnel) pour l'écart cumulé au FDA
	// attendu. nil → AssistsExpected nil (l'attendu dégrade en K/D pur).
	expectedAssistsModels assistsModelReader
	expectedAssistsCoefs  assistsCoefReader
	// highlightEventsRepo / playerXUID (optionnels) : events kill horodatés + xuid du
	// joueur suivi, pour le profil d'intensité (frags par phase) — MIROIR du wiring
	// Timeseries. nil / xuid vide → IntensityRows reste nil (dégradation gracieuse).
	highlightEventsRepo highlightEventsLoader
	playerXUID          string
	// finalScoreboards (optionnel) : tableaux finaux des matchs de la page, d'où vient la taille du
	// lobby (la même que l'Explorateur). nil → pas de taille, le front retombe sur la place la plus
	// haute observée.
	finalScoreboards port.FinalScoreboardRepository
	// objectiveTeam / objectiveXUID (optionnels) : lignes d'objectif des deux camps des matchs pour
	// l'axe « Objectif » du profil de participation (note d'objectif moyenne). Câblé gated par la
	// capability match.objective.stats (jamais slug==) ; nil → axe retiré.
	objectiveTeam port.ObjectiveTeamRepository
	objectiveXUID string
	// sessionBlocksDeps : les sources des blocs du film de la colonne (résumé d'usage, Emprise,
	// vies, objectif, emblème, véhicules, scores) — session_page_blocks.go.
	sessionBlocksDeps
	// matchRangeRepo / matchRangeXUID (optionnels) : le bloc « portée des engagements »
	// de la session (lot N2, D22-4). Le repo lit les frags mesurés de TOUT le lobby de
	// chaque match — le référentiel sans lequel une médiane de portée n'est pas lisible.
	// nil / xuid vide → bloc omis (dégradation gracieuse). Cf. session_page_range.go.
	matchRangeRepo port.MatchRangeRepository
	matchRangeXUID string
	// coordTactical / coordAppuis / coordCaps (optionnels) : bloc « Coordination »
	// (riposte + appui recu) de la session, lot N1. Le journal des morts vient du MEME
	// lecteur que l'onglet Tactique et la page Escouade ; les appuis de leur lecteur
	// dedie. Cables gated par la capability du journal des morts (jamais slug==) ;
	// tactical nil -> bloc Available=false avec raison machine.
	// Cf. service/coordination_block.go.
	coordTactical port.TacticalRepository
	coordAppuis   port.CoordinationRepository
	coordCaps     games.CapabilityMap
}

// NewSessionPageService crée un SessionPageService.
func NewSessionPageService(statsRepo port.StatsRepository) *SessionPageService {
	return &SessionPageService{statsRepo: statsRepo}
}

// WithPlayerMatchesRepo (P4.1, ADR 0011) injecte le loader canonical-aware.
func (s *SessionPageService) WithPlayerMatchesRepo(repo port.PlayerMatchesRepository, titleSlug, gamertag string) *SessionPageService {
	s.playerMatchesRepo = repo
	s.titleSlug = titleSlug
	s.gamertag = gamertag
	return s
}

// WithFinalScoreboards branche la lecture des tableaux finaux, source unique de la taille du lobby
// (celle de l'Explorateur, `MatchHistoryService.WithFinalScoreboards`).
func (s *SessionPageService) WithFinalScoreboards(repo port.FinalScoreboardRepository) *SessionPageService {
	s.finalScoreboards = repo
	return s
}

// WithCSRThresholds injecte le résolveur de seuil placement CSR (cf. l'Explorer /
// match-history). Permet à la colonne "Rang" d'afficher "X/Y" en phase de placement.
func (s *SessionPageService) WithCSRThresholds(resolver CSRThresholdResolver) *SessionPageService {
	s.csrThreshold = resolver
	return s
}

func (s *SessionPageService) WithWeaponKillsRepo(repo port.WeaponKillsRepository) *SessionPageService {
	s.weaponKillsRepo = repo
	return s
}

// WithWeaponAccuracyRepo injecte le loader weapon_accuracy alimentant le graphe
// « Précision par arme » de la session (Halo 5 natif, MIROIR de WithWeaponKillsRepo).
// Optionnel — nil / capability absente (Infinite) → WeaponAccuracy best-effort nil.
func (s *SessionPageService) WithWeaponAccuracyRepo(repo port.WeaponAccuracyRepository) *SessionPageService {
	s.weaponAccuracyRepo = repo
	return s
}

// WithExpectedAssists injecte les résolveurs du modèle d'assists attendus (personnel
// via player DB + populationnel via metadata) pour l'écart cumulé au FDA attendu de
// la session. Optionnel — nil → AssistsExpected nil (l'attendu dégrade en K/D pur).
func (s *SessionPageService) WithExpectedAssists(models assistsModelReader, coefs assistsCoefReader) *SessionPageService {
	s.expectedAssistsModels = models
	s.expectedAssistsCoefs = coefs
	return s
}

// WithHighlightEventsRepo injecte le repo highlight_events + le xuid du joueur suivi
// pour le profil d'intensité de la session (MIROIR du wiring Timeseries). Optionnel —
// nil / xuid vide → IntensityRows reste nil (dégradation gracieuse, front en état vide).
func (s *SessionPageService) WithHighlightEventsRepo(repo highlightEventsLoader, xuid string) *SessionPageService {
	s.highlightEventsRepo = repo
	s.playerXUID = xuid
	return s
}

// WithObjectiveTeamRepo injecte le repo des lignes d'objectif des deux camps
// (match_objective_stats_latest) + le xuid du joueur suivi, pour l'axe « Objectif » du profil de
// participation. Optionnel — capability-gated au wiring ; nil → l'axe Objectif est retiré du
// profil (pas de 0 trompeur).
func (s *SessionPageService) WithObjectiveTeamRepo(repo port.ObjectiveTeamRepository, xuid string) *SessionPageService {
	s.objectiveTeam = repo
	s.objectiveXUID = xuid
	return s
}

// GetPage retourne la page détail d'une session avec suggestion de comparaison.
func (s *SessionPageService) GetPage(
	ctx context.Context,
	req domain.SessionPageRequest,
) (domain.SessionPageResponse, error) {
	if err := req.Validate(); err != nil {
		return domain.SessionPageResponse{}, fmt.Errorf("SessionPageService.GetPage validate: %w", err)
	}

	// P4.3 finale (ADR 0011) : path canonical exclusif.
	if s.playerMatchesRepo == nil || s.titleSlug == "" || s.gamertag == "" {
		return domain.SessionPageResponse{}, fmt.Errorf("SessionPageService: PlayerMatchesRepo non câblé (P4.3 finale exige le wiring DI)")
	}
	stop := timing.FromContext(ctx).Section("player_matches")
	canonicalRows, err := s.playerMatchesRepo.LoadPlayerMatches(
		ctx, s.titleSlug, s.gamertag, port.PlayerMatchFilters{},
	)
	stop()
	if err != nil {
		return domain.SessionPageResponse{}, fmt.Errorf("SessionPageService.GetPage: %w", err)
	}
	hp := games.EffectiveHpToKill(s.titleSlug)
	rows := analysis.StatsMatchRowsFromCanonical(canonicalRows, hp)
	// Placement X/Y : calculé sur TOUS les matchs (le LUSR a besoin de l'ordre global
	// par chaîne) ; appliqué ensuite par match dans buildSessionDetailRows.
	placements := s.computeSessionPlacements(ctx, rows)

	filtered := filterStatsMatchRows(rows, req.Filters)

	// Deep-link (ADR 0029, Couche B) : une session explicitement demandée doit
	// exister dans le périmètre filtré (TOUTES sessions, mono-match incluses) —
	// sinon 404 explicite au lieu d'une page vide 200 trompeuse.
	allLabels := extractSessionLabels(filtered)
	if lbl := derefString(req.SessionLabel); lbl != "" && indexOfSessionLabel(allLabels, lbl) == -1 {
		slog.InfoContext(ctx, "session page: session demandée introuvable", "requested_session", lbl)
		return domain.SessionPageResponse{}, &domain.APIError{
			Code:    errCodeSessionNotFound,
			Message: "session introuvable : " + lbl,
		}
	}

	// Sessions d'un seul match exclues de la liste/navigation (cf. minListedSessionMatches).
	// Comptage sur `rows` (historique complet) = taille BRUTE de la session : une session de
	// 2 matchs resserrée à 1 par le filtre période reste listée. Un deep-link vers une session
	// d'un seul match reste résoluble via req.SessionLabel (lastOrNil court-circuite la liste).
	labels := keepMultiMatchSessionLabels(allLabels, rows)
	if len(labels) == 0 {
		slog.InfoContext(ctx, "session page: no sessions after filtering")
		return domain.SessionPageResponse{
			AvailableSessions: []string{},
			Matches:           []domain.SessionDetailMatchRow{},
			CompareMatches:    []domain.SessionDetailMatchRow{},
			CompareMetrics:    []domain.SessionCompareMetricRow{},
		}, nil
	}

	provideSpree := games.ProvidesMaxKillingSpree(s.titleSlug)
	// XP de carrière estimée (V72-13, MIROIR du wiring Timeseries) : gatée par la
	// capability analytics.career_xp_estimate (jamais slug==). Titre sans capability
	// → éras nil → CareerXPEstimated reste nil par ligne (dégradation silencieuse,
	// le front masque le chart faute de données — cf. TimeseriesPage.progression).
	var careerXPEras []mappings.CareerXPEra
	if games.ProvidesCareerXPEstimate(s.titleSlug) {
		careerXPEras = games.CareerXPErasFor(s.titleSlug)
	}
	currentLabel := lastOrNil(labels, req.SessionLabel)
	currentMatches := filterBySession(filtered, currentLabel)
	currentEntry := buildCompareEntryWithObjectives(currentMatches, currentLabel, s.objectiveFor(ctx, currentMatches), hp, provideSpree)
	if currentEntry == nil {
		slog.WarnContext(ctx, "session page: current session not found after filtering",
			"requested_session", derefString(req.SessionLabel),
			"resolved_session", currentLabel,
		)
		return domain.SessionPageResponse{
			AvailableSessions: labels,
			Matches:           []domain.SessionDetailMatchRow{},
			CompareMatches:    []domain.SessionDetailMatchRow{},
			CompareMetrics:    []domain.SessionCompareMetricRow{},
		}, nil
	}

	// Vivier de comparaison ÉLARGI : sessions de même catégorie, hors isolation
	// période/session (cf. comparePoolFilters). Le bouton Comparer, le dropdown et
	// la suggestion s'appuient dessus → ils restent disponibles même quand le filtre
	// L2 a été resserré sur UNE seule session pour la vue principale.
	compareScope := filterStatsMatchRows(rows, comparePoolFilters(req.Filters))
	compareLabels := keepMultiMatchSessionLabels(extractSessionLabels(compareScope), rows)
	suggestion, candidateCount := buildSessionCompareSuggestion(compareLabels, currentLabel, compareScope)
	compareLabel := resolveRequestedCompareLabel(req, suggestion)
	compareEnabled := req.EnableCompare && compareLabel != "" && compareLabel != currentLabel

	// Navigation prev/next : reste sur le périmètre resserré (la vue principale).
	prevLabel, nextLabel := neighboringSessionLabels(labels, currentLabel)

	// Assists attendus (is_me) résolus une fois par mode — écart cumulé au FDA attendu
	// (le cumul est fait côté front sur les rows de la session courante).
	currentAssistsExpected := computeExpectedAssistsBatch(ctx, s.expectedAssistsModels, s.expectedAssistsCoefs, currentMatches)

	resp := domain.SessionPageResponse{
		CurrentSession:       currentEntry,
		AvailableSessions:    compareLabels,
		Matches:              buildSessionDetailRows(currentMatches, currentEntry.DominantCategory, req.Locale, currentAssistsExpected, careerXPEras),
		SuggestedCompare:     suggestion,
		CompareEnabled:       compareEnabled,
		CompareMatches:       []domain.SessionDetailMatchRow{},
		CompareMetrics:       []domain.SessionCompareMetricRow{},
		PreviousSessionLabel: prevLabel,
		NextSessionLabel:     nextLabel,
	}

	attachSessionMapThumbs(resp.Matches, currentMatches, s.mapThumb)

	// Répartition des frags (sunburst v2) de la session courante — nouveau chemin de
	// données P5 (weapon_kills + compteurs kill-type canoniques du scope session).
	s.attachSessionFragDistribution(ctx, resp.CurrentSession, canonicalRows, matchIDsFromStatsRows(currentMatches))

	if compareEnabled {
		// Matchs de la session comparée : depuis le vivier élargi, pour qu'une session
		// hors du filtre resserré ait bien ses matchs (sinon filterBySession sur le
		// périmètre resserré renverrait vide).
		compareMatches := filterBySession(compareScope, compareLabel)
		resp.CompareSession = buildCompareEntryWithObjectives(compareMatches, compareLabel, s.objectiveFor(ctx, compareMatches), hp, provideSpree)
		if resp.CompareSession != nil {
			resp.CompareMetrics = buildCompareMetrics(currentMatches, compareMatches)
			resp.CompareMatches = buildSessionDetailRows(compareMatches, resp.CompareSession.DominantCategory, req.Locale,
				computeExpectedAssistsBatch(ctx, s.expectedAssistsModels, s.expectedAssistsCoefs, compareMatches), careerXPEras)
			attachSessionMapThumbs(resp.CompareMatches, compareMatches, s.mapThumb)
			s.attachSessionFragDistribution(ctx, resp.CompareSession, canonicalRows, matchIDsFromStatsRows(compareMatches))
		} else {
			resp.CompareEnabled = false
			slog.WarnContext(ctx, "session page: compare session missing after filtering",
				"current_session", currentLabel,
				"compare_session", compareLabel,
			)
		}
	}

	// Blocs event-based (profil d'intensité + premier frag/première mort) — session
	// courante + comparée. compareMatches vide (pas de comparaison) → seuls les
	// champs de la session courante sont renseignés.
	var compareMatchesForEvents []legacymatch.StatsMatchRow
	if resp.CompareEnabled {
		compareMatchesForEvents = filterBySession(compareScope, compareLabel)
	}
	s.attachSessionEventBlocks(ctx, &resp, canonicalRows, currentMatches, compareMatchesForEvents)

	// Placement X/Y dans la colonne Rang (matchs de placement) — appliqué aux deux
	// tableaux (session + comparée), comme l'Explorer.
	applyPlacementsToRows(resp.Matches, placements)
	applyPlacementsToRows(resp.CompareMatches, placements)
	appliquerScoresEtDominance(&resp, canonicalRows, s.roundsDecide) // session_page_match_scores.go
	appliquerDureeDeJeu(&resp, canonicalRows)                        // session_page_match_duration.go

	// Taille de lobby (lignes du tableau final, comme l'Explorateur) pour le breakdown
	// des placements — best-effort, dégrade gracieusement si le lecteur n'est pas câblé.
	s.attachLobbySizes(ctx, resp.Matches, resp.CompareMatches)

	// Blocs du film et « Coordination » — session courante ET session comparée (D8),
	// best-effort, cf. session_page_blocks.go et session_page_coordination.go.
	// compareMatchesForEvents : le même sous-ensemble que les blocs event-based, donc les
	// deux colonnes du drawer parlent bien des mêmes matchs. `filtered` est la PÉRIODE DE
	// RÉFÉRENCE du repère d'habituel (celle du filtre de la page, toutes sessions).
	blocsScope := sessionBlocksScope{
		Matches: currentMatches, CompareMatches: compareMatchesForEvents,
		ReferenceMatches: filtered, MatchContext: req.Filters.MatchContext, Locale: req.Locale,
	}
	s.attachSessionBlocks(ctx, &resp, blocsScope, canonicalRows)

	// Blocs « portée des engagements » (D22-4) et « période de référence » (D23-4) : même
	// périmètre de matchs que les deux blocs ci-dessus, et la MÊME période de référence,
	// best-effort, cf. session_page_range.go.
	s.attachSessionRange(ctx, &resp, blocsScope)

	slog.InfoContext(ctx, "session page generated",
		"resolved_session", currentLabel,
		"view_sessions", len(labels),
		"compare_pool_sessions", len(compareLabels),
		"current_match_count", len(currentMatches),
		"suggestion", suggestionLabel(suggestion),
		"suggestion_candidates", candidateCount,
		"compare_enabled", resp.CompareEnabled,
		"compare_session", compareLabel,
		"compare_match_count", len(resp.CompareMatches),
		"previous_session_label", derefString(prevLabel),
		"next_session_label", derefString(nextLabel),
	)

	return resp, nil
}

// attachSessionEventBlocks calcule les blocs dérivés des events horodatés pour la
// session courante et, en mode comparaison, pour la session comparée :
//   - le profil d'intensité (frags par phase de match) — MIROIR de buildIntensityRows ;
//   - le « premier frag / première mort » par match — MIROIR de buildSoloFirstBlood.
//
// Best-effort : sans repo highlight events ni xuid, ou en cas d'erreur/absence
// d'events, les champs restent nil (le front affiche l'état vide). Les events des
// deux sessions ET des deux blocs sont chargés en UN seul appel (kill + death) ; les
// timelines T0 sont construites une fois sur l'historique canonical complet (même
// source que le calcul Timeseries, scoping garanti identique).
func (s *SessionPageService) attachSessionEventBlocks(
	ctx context.Context,
	resp *domain.SessionPageResponse,
	canonicalRows []canonical.PlayerMatchRow,
	currentMatches, compareMatches []legacymatch.StatsMatchRow,
) {
	defer timing.FromContext(ctx).Section("event_blocks")()
	if s.highlightEventsRepo == nil || s.playerXUID == "" || len(currentMatches) == 0 {
		return
	}
	ids := matchIDsFromStatsRows(currentMatches)
	ids = append(ids, matchIDsFromStatsRows(compareMatches)...)
	filters := port.HighlightEventFilters{
		MatchIDs: ids,
		// Les morts (death / first_death) servent au bloc « premier frag / première
		// mort » ; l'intensité n'exploite que les frags (filtrage interne).
		EventTypes: []canonical.HighlightEventType{
			canonical.EventKill, canonical.EventFirstKill,
			canonical.EventDeath, canonical.EventFirstDeath,
		},
	}
	if err := filters.Validate(); err != nil {
		slog.WarnContext(ctx, "session page: event blocks filters invalid", "err", err)
		return
	}
	events, err := s.highlightEventsRepo.Load(ctx, filters)
	if err != nil {
		slog.WarnContext(ctx, "session page: highlight events load failed (event blocks)", "err", err)
		return
	}
	if len(events) == 0 {
		return
	}
	// T0 (référentiel gameplay) : timelines depuis l'historique canonical complet,
	// puis correction unique des events (comme timeseries_service.go).
	timelines := timeline.BuildTimelinesFromPlayerMatches(canonicalRows)
	corrected := timeline.CorrectEvents(events, timelines)
	durations := timeline.GameplayDurationsMS(timelines)
	loc := i18n.FromContext(ctx)
	// buildIntensityRows produit une ligne pour CHAQUE match présent dans les events
	// (le paramètre matches ne sert qu'aux libellés) : on scinde donc les events par
	// session AVANT chaque appel, sinon les matchs de la session comparée fuiteraient
	// dans le profil de la session courante (et inversement).
	currentEvents := filterHighlightEventsByMatches(corrected, currentMatches)
	resp.IntensityRows = buildIntensityRows(intensityScope{currentEvents, currentMatches, durations, loc}, s.playerXUID)
	resp.FirstBlood = buildSoloFirstBlood(s.gamertag, narrative.ComputeFirstEventsPerMatch(
		currentEvents, s.playerXUID, matchIDsFromStatsRows(currentMatches)), currentMatches, loc)
	if len(compareMatches) > 0 {
		compareEvents := filterHighlightEventsByMatches(corrected, compareMatches)
		resp.CompareIntensityRows = buildIntensityRows(intensityScope{compareEvents, compareMatches, durations, loc}, s.playerXUID)
		resp.CompareFirstBlood = buildSoloFirstBlood(s.gamertag, narrative.ComputeFirstEventsPerMatch(
			compareEvents, s.playerXUID, matchIDsFromStatsRows(compareMatches)), compareMatches, loc)
	}
}

// filterHighlightEventsByMatches ne garde que les events dont le match_id figure
// dans `matches` (scoping strict par session avant buildIntensityRows).
func filterHighlightEventsByMatches(
	events []canonical.HighlightEvent,
	matches []legacymatch.StatsMatchRow,
) []canonical.HighlightEvent {
	ids := make(map[string]struct{}, len(matches))
	for i := range matches {
		ids[matches[i].MatchID] = struct{}{}
	}
	out := make([]canonical.HighlightEvent, 0, len(events))
	for _, e := range events {
		if _, ok := ids[e.MatchID]; ok {
			out = append(out, e)
		}
	}
	return out
}

// objectiveFor calcule l'axe « Objectif » des matchs fournis pour le joueur suivi : les lignes des DEUX
// camps de tous les matchs se lisent en UNE requête, la note moyenne vient de
// narrative.ObjectiveParticipation. Matches == 0 si le repo n'est pas câblé (titre sans capability
// match.objective.stats), si le xuid est inconnu, ou en cas d'erreur (journalisée) → l'axe est retiré.
func (s *SessionPageService) objectiveFor(ctx context.Context, matches []legacymatch.StatsMatchRow) sessionObjective {
	defer timing.FromContext(ctx).Section("objective_score")()
	if s.objectiveTeam == nil || s.objectiveXUID == "" || len(matches) == 0 {
		return sessionObjective{}
	}
	ids := make([]string, 0, len(matches))
	for i := range matches {
		ids = append(ids, matches[i].MatchID)
	}
	rows, err := s.objectiveTeam.LoadObjectiveTeamRows(ctx, ids)
	if err != nil {
		slog.WarnContext(ctx, "session page: lignes d'objectif indisponibles, axe Objectif retiré", "err", err)
		return sessionObjective{}
	}
	score, n := narrative.ObjectiveParticipation(rows, s.objectiveXUID)
	return sessionObjective{Score: score, Matches: n}
}

// attachLobbySizes renseigne LobbySize sur chaque ligne : la taille du lobby est celle de l'Explorateur,
// le nombre de lignes du tableau final du match (bots et partants compris, fantômes écartés), lue par
// le même port (`port.FinalScoreboard.LobbySize`). Best-effort : no-op sans lecteur câblé, et une lecture
// en échec est journalisée sans bloquer la page.
func (s *SessionPageService) attachLobbySizes(ctx context.Context, rowSets ...[]domain.SessionDetailMatchRow) {
	defer timing.FromContext(ctx).Section("lobby_sizes")()
	if s.finalScoreboards == nil {
		return
	}
	idSet := make(map[string]struct{})
	for _, rows := range rowSets {
		for i := range rows {
			idSet[rows[i].MatchID] = struct{}{}
		}
	}
	if len(idSet) == 0 {
		return
	}
	ids := make([]string, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	boards, err := s.finalScoreboards.LoadFinalScoreboards(ctx, ids)
	if err != nil {
		slog.WarnContext(ctx, "session page: tableaux finaux illisibles, taille du lobby omise", "err", err)
		return
	}
	for _, rows := range rowSets {
		for i := range rows {
			if fs, ok := boards[rows[i].MatchID]; ok && fs.LobbySize > 0 {
				n := fs.LobbySize
				rows[i].LobbySize = &n
			}
		}
	}
}

type sessionCandidate struct {
	Label    string
	Category string
	IsRanked bool
	// IsSquad : composition approximée (majorité de matchs avec des amis). On
	// préfère comparer une session escouade à une autre escouade (et solo↔solo).
	IsSquad bool
	Count   int
	Index   int
}

// comparePoolFilters dérive le périmètre du VIVIER de comparaison à partir des
// filtres de la page. On conserve les filtres de CATÉGORIE (cascade maps/modes/
// playlists + match_context solo/squad) mais on neutralise ce qui ISOLE une session
// (période + sélection de session). Sans ça, resserrer le filtre L2 pour afficher
// UNE session vide le vivier → le bouton Comparer disparaît alors que d'autres
// sessions comparables existent. La session affichée provient toujours du filtre
// resserré ; seul le vivier (dropdown + suggestion + visibilité bouton) est élargi.
func comparePoolFilters(f domain.FilterContextInput) domain.FilterContextInput {
	f.Period = domain.PeriodInput{}
	f.Sessions = domain.SessionsFilter{}
	return f
}

func buildSessionCompareSuggestion(
	labels []string,
	currentLabel string,
	rows []legacymatch.StatsMatchRow,
) (*domain.SessionCompareSuggestion, int) {
	currentIndex := indexOfSessionLabel(labels, currentLabel)
	if currentIndex == -1 {
		return nil, 0
	}

	currentMatches := filterBySession(rows, currentLabel)
	current := makeSessionCandidate(currentLabel, currentMatches, currentIndex)

	best := sessionCandidate{}
	bestScore := math.MinInt
	candidateCount := 0
	for i := currentIndex - 1; i >= 0; i-- {
		label := labels[i]
		candidate := makeSessionCandidate(label, filterBySession(rows, label), i)
		if candidate.Count == 0 {
			continue
		}
		candidateCount++
		score := scoreSessionCandidate(current, candidate)
		if score > bestScore {
			bestScore = score
			best = candidate
		}
	}

	if candidateCount == 0 {
		return nil, 0
	}

	strategy := "chronological-fallback"
	if best.Category == current.Category && best.IsRanked == current.IsRanked {
		strategy = "category-ranked-volume"
		if best.Count != current.Count {
			strategy = "category-ranked-close-volume"
		}
	}

	return &domain.SessionCompareSuggestion{
		SessionLabel: best.Label,
		Strategy:     strategy,
		Reason:       buildSuggestionReason(current, best),
	}, candidateCount
}

// sessionPlacement : progression placement X/Y d'un match. `done/total` = placement
// LUSR/CSR (colonne Rang) ; `perfDone/perfTotal` = placement de la chaîne de
// PERFORMANCE (colonnes Perf/ΔPerf), 0 si le match n'est pas en placement perf.
type sessionPlacement struct {
	done, total         int
	perfDone, perfTotal int
}

// computeSessionPlacements calcule le placement X/Y par match en RÉUTILISANT la
// logique de l'Explorer (applyMatchPlacements) — cohérence garantie avec l'app. On
// convertit tous les matchs en MatchHistoryRawRow : le label CSR de placement
// (domain.PlacementLabel) est synthétisé depuis MeasurementRemaining ; LUSR dérivé des 10 plus
// vieux par chaîne. `rows` DOIT contenir TOUS les matchs (pas que la session) pour
// que le calcul LUSR (chronologique global par chaîne) soit correct.
func (s *SessionPageService) computeSessionPlacements(ctx context.Context, rows []legacymatch.StatsMatchRow) map[string]sessionPlacement {
	defer timing.FromContext(ctx).Section("placements")()
	if len(rows) == 0 {
		return nil
	}
	raw := make([]domain.MatchHistoryRawRow, len(rows))
	for i := range rows {
		src := &rows[i]
		st := src.StartTime
		mr := domain.MatchHistoryRawRow{
			MatchID:   src.MatchID,
			StartTime: &st,
			SeasonID:  src.SkillSeasonID,
			// Champs requis par applyPerfPlacements (classification + éligibilité de la
			// chaîne de performance) — miroir du batch perf (outcome != DNF, perf_score).
			IsRanked:         src.IsRanked,
			IsFirefight:      src.IsFirefight,
			PerformanceScore: src.PerfScoreComputed,
		}
		if src.Outcome != nil {
			mr.Outcome = *src.Outcome
		}
		if en := src.PairName[i18n.Fallback]; en != "" {
			mr.PairName = i18n.FromColumns(en, "")
		}
		if src.SkillRatingType != "" {
			rt := strings.ToUpper(src.SkillRatingType) // "csr"/"lusr" → "CSR"/"LUSR"
			mr.SkillRatingType = &rt
			// CSR en placement : applyCSRPlacements lit le libellé stocké ; on le reconstruit
			// depuis MeasurementRemaining (la valeur N) par la même fonction que l'écriture.
			if rt == "CSR" && src.SkillMeasurementRemaining != nil && *src.SkillMeasurementRemaining > 0 {
				lbl := domain.PlacementLabel(*src.SkillMeasurementRemaining)
				mr.SkillStoredLabel = &lbl
			}
		}
		raw[i] = mr
	}
	applyMatchPlacements(ctx, raw, s.csrThreshold)
	out := make(map[string]sessionPlacement, 8)
	for i := range raw {
		r := &raw[i]
		var p sessionPlacement
		hasAny := false
		if r.PlacementDone != nil && r.PlacementTotal != nil {
			p.done, p.total = *r.PlacementDone, *r.PlacementTotal
			hasAny = true
		}
		if r.PerfPlacementDone != nil && r.PerfPlacementTotal != nil {
			p.perfDone, p.perfTotal = *r.PerfPlacementDone, *r.PerfPlacementTotal
			hasAny = true
		}
		if hasAny {
			out[r.MatchID] = p
		}
	}
	return out
}

// applyPlacementsToRows renseigne PlacementDone/Total sur les lignes dont le match
// est en phase de placement (map calculée par computeSessionPlacements). Étape
// séparée de la construction des lignes → buildSessionDetailRows garde sa signature.
func applyPlacementsToRows(rows []domain.SessionDetailMatchRow, placements map[string]sessionPlacement) {
	if len(placements) == 0 {
		return
	}
	for i := range rows {
		p, ok := placements[rows[i].MatchID]
		if !ok {
			continue
		}
		if p.total > 0 {
			d, tot := p.done, p.total
			rows[i].PlacementDone, rows[i].PlacementTotal = &d, &tot
		}
		if p.perfTotal > 0 {
			pd, pt := p.perfDone, p.perfTotal
			rows[i].PerfPlacementDone, rows[i].PerfPlacementTotal = &pd, &pt
		}
	}
}

// sessionModeUI résout le libellé de mode d'une ligne dans la langue `loc`. Repli GameVariant
// (localisé) quand la cascade pair n'a pas de nom dans cette langue : même repli que le converter
// Home. Il ne se déclenche que si le GameVariant est réellement localisé (≠ langue de repli) → n'écrase
// jamais une résolution déjà correcte.
func sessionModeUI(loc i18n.Locale, row legacymatch.StatsMatchRow) string {
	modeUI := derefString(analysis.ResolveModeUIIn(loc, row.PairName))
	if !row.PairName.Has(loc) && row.GameVariantName.Has(loc) &&
		!strings.EqualFold(row.GameVariantName[loc], row.GameVariantName[i18n.Fallback]) {
		if localized := derefString(analysis.ResolveModeUIIn(loc, row.GameVariantName)); localized != "" {
			modeUI = localized
		}
	}
	return modeUI
}

func buildSessionDetailRows(
	rows []legacymatch.StatsMatchRow,
	dominantCategory *string,
	locale string,
	assistsExpected map[string]*float64,
	careerXPEras []mappings.CareerXPEra,
) []domain.SessionDetailMatchRow {
	// Locale-aware (aligné Home/Explorer) : la langue de la requête (i18n.Parse : inconnue ou vide,
	// la langue par défaut). Sans ça les cartes/modes/playlists restaient figés (FR si trad présente,
	// sinon EN) quelle que soit la locale sélectionnée par l'utilisateur.
	loc := i18n.Parse(locale)
	out := make([]domain.SessionDetailMatchRow, 0, len(rows))
	for _, row := range rows {
		mapName := row.MapName.Pick(loc)
		playlist := row.PlaylistName.Pick(loc)
		var deltaMMR *float64
		if row.TeamMMR != nil && row.EnemyMMR != nil {
			d := *row.TeamMMR - *row.EnemyMMR
			deltaMMR = &d
		}
		perfTier := 0
		if row.PerfScoreComputed != nil {
			perfTier = int(analysis.PerfTier(*row.PerfScoreComputed))
		}
		modeUI := sessionModeUI(loc, row)
		// Libellé du palier ("Or III", "Diamant V"…) déduit du code comme l'Explorer —
		// la colonne "Rang" affiche le palier, pas la valeur brute. Nil si non rankée.
		skillTierLabel := analysis.SkillTierDisplayLabelPtr(row.SkillTierCode, row.SkillSubTier, loc)
		assistsExp := assistsExpected[row.MatchID]
		kdaExp := analysis.ExpectedFDA(row.KillsExpected, row.DeathsExpected, assistsExp)
		// XP de carrière estimée (V72-13) : MIROIR EXACT du calcul Timeseries
		// (estimateMatchCareerXP, timeseries_service_tabs.go) — nil hors capability
		// (careerXPEras vide), match Firefight, ou personal_score absent.
		careerXP := estimateMatchCareerXP(row, careerXPEras)
		out = append(out, domain.SessionDetailMatchRow{
			MatchID:           row.MatchID,
			StartTime:         row.StartTime,
			Outcome:           row.Outcome,
			PlaylistName:      playlist,
			PairName:          row.PairName.Pick(loc),
			IsRanked:          row.IsRanked,
			Kills:             row.Kills,
			Deaths:            row.Deaths,
			Assists:           row.Assists,
			KDA:               effectiveKDA(row),
			Accuracy:          row.Accuracy,
			PersonalScore:     row.PersonalScore,
			PerformanceScore:  row.PerfScoreComputed,
			SessionLabel:      row.SessionLabel,
			DominantCategory:  dominantCategory,
			OffensiveConv:     row.OffensiveConversion,
			DefensiveResist:   row.DefensiveResistance,
			DamageDealt:       row.DamageDealt,
			DamageTaken:       row.DamageTaken,
			Placement:         row.Rank,
			MapName:           mapName,
			DurationSeconds:   row.TimePlayedSeconds,
			TeamMMR:           row.TeamMMR,
			EnemyMMR:          row.EnemyMMR,
			DeltaMMR:          deltaMMR,
			PerfTier:          perfTier,
			SkillRatingType:   row.SkillRatingType,
			SkillRatingValue:  row.SkillRatingValue,
			SkillRatingDelta:  row.SkillRatingDelta,
			SkillTierLabel:    skillTierLabel,
			ModeUI:            modeUI,
			KillsExpected:     row.KillsExpected,
			DeathsExpected:    row.DeathsExpected,
			AssistsExpected:   assistsExp,
			KdaExpected:       kdaExp,
			CareerXPEstimated: careerXP,
		})
	}
	return out
}

func makeSessionCandidate(label string, rows []legacymatch.StatsMatchRow, index int) sessionCandidate {
	return sessionCandidate{
		Label:    label,
		Category: dominantSessionCategory(rows),
		IsRanked: sessionIsRanked(rows),
		IsSquad:  sessionIsSquad(rows),
		Count:    len(rows),
		Index:    index,
	}
}

func scoreSessionCandidate(current, candidate sessionCandidate) int {
	score := 0
	// Composition (escouade/solo) : dimension la plus déterminante pour comparer
	// une session escouade — on lui donne le poids le plus fort.
	if current.IsSquad == candidate.IsSquad {
		score += 8
	}
	if current.Category == candidate.Category {
		score += 6
	}
	if current.IsRanked == candidate.IsRanked {
		score += 3
	}
	diff := absInt(current.Count - candidate.Count)
	switch {
	case diff == 0:
		score += 4
	case diff == 1:
		score += 3
	case diff == 2:
		score += 2
	case diff <= 4:
		score += 1
	}
	indexGap := absInt(current.Index - candidate.Index)
	if indexGap == 1 {
		score += 2
	} else if indexGap <= 3 {
		score += 1
	}
	return score
}

func buildSuggestionReason(current, candidate sessionCandidate) string {
	parts := make([]string, 0, 4)
	if current.IsSquad == candidate.IsSquad {
		if candidate.IsSquad {
			parts = append(parts, "même composition (escouade)")
		} else {
			parts = append(parts, "même composition (solo)")
		}
	}
	if current.Category == candidate.Category {
		parts = append(parts, fmt.Sprintf("même catégorie %s", strings.ToLower(candidate.Category)))
	}
	if current.IsRanked == candidate.IsRanked {
		if candidate.IsRanked {
			parts = append(parts, "même statut classé")
		} else {
			parts = append(parts, "même statut social")
		}
	}
	diff := absInt(current.Count - candidate.Count)
	if diff == 0 {
		parts = append(parts, "même volume")
	} else {
		parts = append(parts, fmt.Sprintf("écart de %d match(s)", diff))
	}
	if len(parts) == 0 {
		return "session chronologiquement proche"
	}
	return strings.Join(parts, " · ")
}

func resolveRequestedCompareLabel(
	req domain.SessionPageRequest,
	suggestion *domain.SessionCompareSuggestion,
) string {
	if req.CompareSessionLabel != nil && *req.CompareSessionLabel != "" {
		return *req.CompareSessionLabel
	}
	if suggestion == nil {
		return ""
	}
	return suggestion.SessionLabel
}

func suggestionLabel(s *domain.SessionCompareSuggestion) string {
	if s == nil {
		return ""
	}
	return s.SessionLabel
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func indexOfSessionLabel(labels []string, target string) int {
	for index, label := range labels {
		if label == target {
			return index
		}
	}
	return -1
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// neighboringSessionLabels retourne les labels chronologiquement adjacents à
// `currentLabel` dans `labels`. labels[i-1] = session précédente (plus ancienne),
// labels[i+1] = session suivante (plus récente). Retourne (nil, nil) si la
// session courante est aux bornes ou absente.
func neighboringSessionLabels(labels []string, currentLabel string) (*string, *string) {
	idx := indexOfSessionLabel(labels, currentLabel)
	if idx == -1 {
		return nil, nil
	}
	var prev, next *string
	if idx-1 >= 0 {
		v := labels[idx-1]
		prev = &v
	}
	if idx+1 < len(labels) {
		v := labels[idx+1]
		next = &v
	}
	return prev, next
}
