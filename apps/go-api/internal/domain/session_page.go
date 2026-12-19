// Package domain — session_page.go : types pour la page détail de session.
package domain

import (
	"fmt"
	timepkg "time"
)

// SessionPageRequest est le body de POST .../pages/sessions/detail.
type SessionPageRequest struct {
	Filters             FilterContextInput `json:"filters,omitempty"`
	SessionLabel        *string            `json:"session_label,omitempty"`
	CompareSessionLabel *string            `json:"compare_session_label,omitempty"`
	EnableCompare       bool               `json:"enable_compare,omitempty"`
	// Locale ("fr" | "en") pour la résolution des libellés cartes/modes/playlists
	// (aligné Home/Explorer). Vide → FR par défaut.
	Locale string `json:"locale,omitempty"`
}

// Validate valide les paramètres de SessionPageRequest.
func (r SessionPageRequest) Validate() error {
	if err := r.Filters.Validate(); err != nil {
		return err
	}
	if r.SessionLabel != nil && *r.SessionLabel == "" {
		return fmt.Errorf("SessionPageRequest: session_label vide")
	}
	if r.CompareSessionLabel != nil && *r.CompareSessionLabel == "" {
		return fmt.Errorf("SessionPageRequest: compare_session_label vide")
	}
	return nil
}

// SessionDetailMatchRow représente une ligne détaillée de match au sein d'une session.
type SessionDetailMatchRow struct {
	MatchID          string       `json:"match_id"`
	StartTime        timepkg.Time `json:"start_time"`
	Outcome          *int         `json:"outcome,omitempty"`
	PlaylistName     string       `json:"playlist_name"`
	PairName         string       `json:"pair_name"`
	IsRanked         bool         `json:"is_ranked"`
	Kills            int          `json:"kills"`
	Deaths           int          `json:"deaths"`
	Assists          int          `json:"assists"`
	KDA              *float64     `json:"kda,omitempty"`
	Accuracy         *float64     `json:"accuracy,omitempty"`
	PersonalScore    *int         `json:"personal_score,omitempty"`
	PerformanceScore *float64     `json:"performance_score,omitempty"`
	SessionLabel     *string      `json:"session_label,omitempty"`
	DominantCategory *string      `json:"dominant_category,omitempty"`
	OffensiveConv    *float64     `json:"offensive_conversion,omitempty"`
	DefensiveResist  *float64     `json:"defensive_resistance,omitempty"`
	// Dégâts infligés / subis du match (pour la barre composite par match).
	DamageDealt *float64 `json:"damage_dealt,omitempty"`
	DamageTaken *float64 `json:"damage_taken,omitempty"`
	// Placement du joueur (rang API, = "Rang" du scoreboard) + taille du lobby : le nombre de lignes du
	// tableau des scores du match (bots et partants compris, fantômes écartés), la même que l'Explorateur
	// (`MatchPlacementFields.LobbySize`) — pour le breakdown des placements.
	Placement *int `json:"placement,omitempty"`
	LobbySize *int `json:"lobby_size,omitempty"`
	// Champs enrichis pour le tableau détail (Phase 3), projetés depuis StatsMatchRow.
	MapName     string  `json:"map_name,omitempty"`
	MapThumbURL *string `json:"map_thumb_url,omitempty"` // vignette de la carte (route /thumb) ; nil sans la capability map.derived_images
	// DurationSeconds : temps JOUÉ par le joueur, dénominateur des cadences par minute. Ce n'est pas la durée
	// du match : un joueur arrivé après le coup d'envoi en a une plus courte (voir GameplayDurationSeconds).
	DurationSeconds *int `json:"duration_seconds,omitempty"`
	// GameplayDurationSeconds : durée de JEU du match (durée du registre moins le coup d'envoi, timeline.ForMatch),
	// la même que l'en-tête de la page du match ; la colonne « Durée » du tableau la lit.
	GameplayDurationSeconds *int     `json:"gameplay_duration_seconds,omitempty"`
	TeamMMR                 *float64 `json:"team_mmr,omitempty"`
	EnemyMMR                *float64 `json:"enemy_mmr,omitempty"`
	DeltaMMR                *float64 `json:"delta_mmr,omitempty"`
	PerfTier                int      `json:"perf_tier,omitempty"`
	SkillRatingType         string   `json:"skill_rating_type,omitempty"`
	SkillRatingValue        *float64 `json:"skill_rating_value,omitempty"`
	SkillRatingDelta        *float64 `json:"skill_rating_delta,omitempty"` // gain/perte de rating du match
	// SkillTierLabel : libellé du palier ranked/LUSR (ex. "Or III", "Diamant V"),
	// construit comme l'Explorer (analysis.BuildSkillTierLabel). Nil si non rankée /
	// placement. La colonne "Rang" du tableau affiche ça (pas la valeur brute).
	SkillTierLabel *string `json:"skill_tier_label,omitempty"`
	// PlacementDone/PlacementTotal : progression de placement (X/Y). Si présents,
	// la colonne "Rang" affiche "X/Y" à la place du palier (comme l'Explorer).
	PlacementDone  *int `json:"placement_done,omitempty"`
	PlacementTotal *int `json:"placement_total,omitempty"`
	// PerfPlacementDone/PerfPlacementTotal : placement de la chaîne de performance
	// (colonnes Perf/ΔPerf), distinct de PlacementDone/Total (colonne Rang).
	// Voir ExplorerMatchesRow.PerfPlacementDone.
	PerfPlacementDone  *int `json:"perf_placement_done,omitempty"`
	PerfPlacementTotal *int `json:"perf_placement_total,omitempty"`
	// ModeUI : libellé de mode normalisé + traduit (comme l'Explorer), via analysis.ResolveModeUI.
	ModeUI string `json:"mode_ui,omitempty"`
	// Stats attendues (écart CUMULÉ au FDA attendu sur la session). KdaExpected =
	// kills_expected + assists_expected/3 − deaths_expected (analysis.ExpectedFDA).
	// Tous nil hors titre à CapExpectedStats (Halo 5) ou match sans attendu → chart
	// gaté par la capability côté front.
	KillsExpected   *float64 `json:"kills_expected,omitempty"`
	DeathsExpected  *float64 `json:"deaths_expected,omitempty"`
	AssistsExpected *float64 `json:"assists_expected,omitempty"`
	KdaExpected     *float64 `json:"kda_expected,omitempty"`
	// CareerXPEstimated — XP de carrière (Career Rank) ESTIMÉE gagnée sur ce match,
	// MIROIR EXACT du calcul Timeseries (analysis.EstimateCareerXP via
	// estimateMatchCareerXP, capability analytics.career_xp_estimate). nil hors
	// capability / match Firefight / personal_score absent (V72-13).
	CareerXPEstimated *int `json:"career_xp_estimated,omitempty"`
	// ScoreLabel : score d'équipe « X - Y » (manches pour une variante qui se décide en manches,
	// ADR 0032 ; analysis.ScoreLabelCanonical). Vide sans score lisible.
	ScoreLabel string `json:"score_label,omitempty"`
	// DominanceFlag : enrichissement narratif du match (canonical.DominanceFlag) ; 0 = aucun.
	DominanceFlag int `json:"dominance_flag,omitempty"`
	// LeadShare : la MAINMISE du match — part de la durée jouée passée EN TÊTE du score par l'équipe du
	// joueur, FRACTION 0..1 (ADR 0006). ABSENT = non mesuré (mode à peu de points, score non couvert,
	// film absent) : jamais zéro. LeadChanges : retournements du match, absent avec LeadShare.
	LeadShare   *float64 `json:"lead_share,omitempty"`
	LeadChanges *int     `json:"lead_changes,omitempty"`
}

// SessionCompareSuggestion décrit la session proposée pour une comparaison rapide.
type SessionCompareSuggestion struct {
	SessionLabel string `json:"session_label"`
	Strategy     string `json:"strategy"`
	Reason       string `json:"reason"`
}

// SessionPageResponse est la réponse de POST .../pages/sessions/detail.
//
// CompareMatches : rows détaillées de la session comparée (alimente les charts
// du drawer compare côté front). Vide si compare_enabled = false.
// PreviousSessionLabel / NextSessionLabel : navigation chronologique dans
// available_sessions (older/newer) pour les boutons ←/→ du drawer.
type SessionPageResponse struct {
	CurrentSession       *SessionCompareEntry      `json:"current_session"`
	AvailableSessions    []string                  `json:"available_sessions"`
	Matches              []SessionDetailMatchRow   `json:"matches"`
	SuggestedCompare     *SessionCompareSuggestion `json:"suggested_compare,omitempty"`
	CompareEnabled       bool                      `json:"compare_enabled"`
	CompareSession       *SessionCompareEntry      `json:"compare_session,omitempty"`
	CompareMatches       []SessionDetailMatchRow   `json:"compare_matches"`
	CompareMetrics       []SessionCompareMetricRow `json:"compare_metrics"`
	PreviousSessionLabel *string                   `json:"previous_session_label,omitempty"`
	NextSessionLabel     *string                   `json:"next_session_label,omitempty"`
	// IntensityRows / CompareIntensityRows : profil d'intensité (frags par phase de
	// match) de la session courante et de la session comparée — MIROIR du calcul
	// Timeseries (buildIntensityRows). Best-effort : nil si le repo highlight events
	// n'est pas câblé ou sans events (le front affiche l'état vide). Alimente le chart
	// « Intensité » (profil médian + enveloppe P25–P75) du drawer et de la vue principale.
	IntensityRows        []IntensityMatchRow `json:"intensity_rows,omitempty"`
	CompareIntensityRows []IntensityMatchRow `json:"compare_intensity_rows,omitempty"`
	// FirstBlood / CompareFirstBlood : premiers frag/mort PAR MATCH du joueur suivi
	// sur la session courante et sur la session comparée (une seule série en solo).
	// Alimente le chart « Premier frag / première mort » (lanes) de la pile de
	// graphes — MIROIR du bloc Timeseries. Vide sans repo highlight events ni event.
	FirstBlood        []FirstBloodPlayerSeries `json:"first_blood,omitempty"`
	CompareFirstBlood []FirstBloodPlayerSeries `json:"compare_first_blood,omitempty"`
	// RangeProfiles / CompareRangeProfiles : bloc « portée des engagements » (D22-4) —
	// un profil par match de la session, portant la médiane de portée du joueur consulté
	// et celle du LOBBY ENTIER du match, qui en est le référentiel. MIROIR d'IntensityRows /
	// CompareIntensityRows : les deux colonnes du drawer parlent des mêmes matchs. Nil (jamais un
	// bloc vide) quand le titre n'a pas de décodeur de film, quand la lecture échoue ou
	// quand aucun match de la session ne porte de frag mesuré.
	RangeProfiles        *MatchRangeBlock `json:"range_profiles,omitempty"`
	CompareRangeProfiles *MatchRangeBlock `json:"compare_range_profiles,omitempty"`
	// RangeReference : la PÉRIODE DE RÉFÉRENCE de la portée (lot U, décision D23-4) — les
	// mêmes profils, du seul joueur consulté, sur les matchs du FILTRE de la page (la MÊME
	// référence que l'habituel des usages et de la coordination), plus les bandes de rôle
	// et la médiane de la période. Un SEUL bloc pour les deux colonnes du drawer : la
	// référence ne dépend pas de la session affichée, elle dépend du filtre.
	RangeReference *RangeReferenceBlock `json:"range_reference,omitempty"`
	// Coordination : le bloc « Appui reçu » de la session (lot N1, décisions D22) — mes frags
	// préparés, ma part des appuis distribués dans mon camp, plus une case par match pour la
	// bande de régularité.
	//
	// UNE SECTION DE PLUS DE LA COLONNE, SERVIE PAR LE MÊME APPEL (pas un endpoint) : nil si la
	// session n'a aucun match, Available=false avec raison machine si le titre ne nomme pas le
	// tueur de chaque mort ou si la lecture échoue. MÊME producteur que le bloc de la page Séries
	// temporelles (service/coordination_block.go).
	//
	// CompareCoordination est le MÊME bloc pour la session COMPARÉE, produit par le même
	// producteur sur les matchs de cette session — miroir de RangeProfiles / CompareRangeProfiles.
	// Nil hors comparaison : c'est cette absence, et non un drapeau, qui dit au client de ne rien
	// rendre à droite.
	Coordination        *CoordinationBlock `json:"coordination,omitempty"`
	CompareCoordination *CoordinationBlock `json:"compare_coordination,omitempty"`
	// Emprise / CompareEmprise : l'Emprise du joueur de la page sur les matchs de la session
	// affichée et de la session comparée (un seul joueur des fiches, sans habitude ni grille par
	// carte : `maps` reste nul). Nil sans match ou sans joueur.
	Emprise        *SoloEmpriseBlock `json:"emprise,omitempty"`
	CompareEmprise *SoloEmpriseBlock `json:"compare_emprise,omitempty"`
	// LivesNearTeammate / CompareLivesNearTeammate : « Mes vies : près d'un coéquipier ou seul » sur
	// chaque session. Nil sans `film.kill_positions`, en échec de lecture ou sans vie lue.
	LivesNearTeammate        *TimeseriesLivesNearTeammate `json:"lives_near_teammate,omitempty"`
	CompareLivesNearTeammate *TimeseriesLivesNearTeammate `json:"compare_lives_near_teammate,omitempty"`
	// FormesRetenues / CompareFormesRetenues : la feuille d'objectif de chaque session (le joueur
	// seul en escouade, les deux camps). Nil sans match.
	FormesRetenues        *SquadFormesBlock `json:"formes_retenues,omitempty"`
	CompareFormesRetenues *SquadFormesBlock `json:"compare_formes_retenues,omitempty"`
	// PlayerEmblemURL : l'emblème du joueur de la page (fiche « Ma part à l'objectif »). Vide =
	// initiale côté web.
	PlayerEmblemURL string `json:"player_emblem_url,omitempty"`
}
