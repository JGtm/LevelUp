// Package domain — timeseries.go : types pour la page Timeseries (contrat FastAPI).
//
// Sprint 33 :
//
//	POST /api/v1/players/{slug}/pages/timeseries → TimeseriesPageResponse
//
// Architecture data-only : le Go envoie uniquement les data points bruts.
// Phase 3 P3.B + P3.F+G : le frontend consomme ces points via les wrappers
// ECharts (`HistogramChart`, `ScatterChart`, `Heatmap2DChart`,
// `TimeseriesLineChart`, `TimeseriesCombatYield`, `TimeseriesKdaBars`).
// Les anciens champs `*PlotlyFigurePayload` jamais populés ont été retirés
// en P3 cleanup.
package domain

import "time"

// ---------------------------------------------------------------------------
// Requête
// ---------------------------------------------------------------------------

// TimeseriesQueryRequest est le corps de POST /pages/timeseries.
type TimeseriesQueryRequest struct {
	Filters FilterContextInput `json:"filters"`
	// PrecisionWeapon : clé de l'arme dont la série de précision est servie (champ weapon_id de
	// PrecisionSeries.Weapons). Vide ou inconnue = « Toutes armes ».
	PrecisionWeapon string `json:"precision_weapon,omitempty"`
	// PrecisionRole : clé du rôle (champ roles de PrecisionSeries) dont la série de précision est servie :
	// somme par match des armes de ce rôle. Un rôle inconnu ou sans tir donne une série vide ; vide =
	// « Toutes armes ». Avec PrecisionWeapon, l'arme prime et le rôle est ignoré.
	PrecisionRole string `json:"precision_role,omitempty"`
}

// ---------------------------------------------------------------------------
// Onglets
// ---------------------------------------------------------------------------

// TimeseriesSummaryTab est l'onglet Résumé.
//
// KpiCards retiré le 2026-08-05 : jamais lu côté front (TimeseriesPage.summary.tsx
// construit ses KPI depuis match_rows + le registre de champs, pas depuis ce DTO) —
// seuls des tests e2e vérifiaient la présence structurelle. Struct conservée vide :
// le champ summary_tab reste dans le contrat (hors périmètre de ce retrait).
type TimeseriesSummaryTab struct{}

// TimeseriesWeaponKill agrège les kills d'une arme sur le scope filtré.
// Alimente le chart timeseries.04 (Top weapons by kills).
type TimeseriesWeaponKill struct {
	WeaponID int64  `json:"weapon_id"`
	Label    string `json:"label"`
	Kills    int    `json:"kills"`
	// Class : axe manipulation de l'arme (registre, résolu par ResolveRoles) —
	// recolore chaque barre par classe (cohérence sunburst v2). Vide si non résolu.
	Class string `json:"class,omitempty"`
}

// TimeseriesKillTypes agrège la « répartition des frags » par TYPE sur le scope
// filtré (1er onglet, donut). Types d'arme de base + mécaniques natives Halo 5
// (assassinats + compétences spartiate). Les 3 mécaniques sont 0 pour les titres
// qui ne les fournissent pas ; le donut est capability-gated côté front.
type TimeseriesKillTypes struct {
	TotalKills        int `json:"total_kills"`
	MeleeKills        int `json:"melee_kills"`
	GrenadeKills      int `json:"grenade_kills"`
	PowerWeaponKills  int `json:"power_weapon_kills"`
	Assassinations    int `json:"assassinations"`
	GroundPoundKills  int `json:"ground_pound_kills"`
	ShoulderBashKills int `json:"shoulder_bash_kills"`
}

// OutcomesPeriodPoint agrège les outcomes (V/D/N/X) sur une période (jour/semaine/mois).
// Alimente le chart timeseries.05 (Outcomes over time).
type OutcomesPeriodPoint struct {
	PeriodLabel string `json:"period_label"` // ex. "2025-W42" ou "2025-10"
	StartDate   string `json:"start_date"`   // ISO date début de la période
	Wins        int    `json:"wins"`
	Losses      int    `json:"losses"`
	Ties        int    `json:"ties"`
	DNF         int    `json:"dnf"`
}

// IntensityMatchRow est une ligne du heatmap d'intensité solo (chart
// "Intensité — frags par phase de match"). 1 match × 10 phases normalisées
// (0..1) + label affichable (carte + date).
//
// Format aligné avec domain.SquadIntensityMatchRow pour réutiliser le
// composant SquadIntensityHeatmapChart côté front. Pas de toggle joueur :
// solo n'a qu'un seul "joueur".
type IntensityMatchRow struct {
	MatchID string      `json:"match_id"`
	Label   string      `json:"label"`
	Phases  [10]float64 `json:"phases"`
}

// SoloSessionPerfPoint est l'agrégat par session/semaine/mois pour le chart
// "Performance solo par session" (Synthèse).
//
// Calculé sur la population solo complète (post match_context), indépendant
// des filtres period/sessions/cascade — sinon picker une session ne ramène
// qu'un seul point, ce qui défait l'intérêt du chart.
type SoloSessionPerfPoint struct {
	SessionLabel string   `json:"session_label"`
	StartedAtUTC string   `json:"started_at_utc"` // ISO date pour tri chronologique
	MatchCount   int      `json:"match_count"`
	Wins         int      `json:"wins"`
	WinRate      float64  `json:"win_rate"`               // 0..1
	PerfAvg      *float64 `json:"perf_avg,omitempty"`     // moyenne PerfScoreComputed
	TeamMMRAvg   *float64 `json:"team_mmr_avg,omitempty"` // moyenne TeamMMR
}

// LeadSharePeriodPoint est la Mainmise moyenne d'un mois : la moyenne des parts des matchs MESURÉS
// (un match non mesuré n'entre ni au numérateur ni au dénominateur), FRACTION 0..1.
type LeadSharePeriodPoint struct {
	Month     string `json:"month"`      // "2026-10"
	StartDate string `json:"start_date"` // ISO, premier jour du mois
	// LeadShare : absent quand aucun match du mois n'est mesuré.
	LeadShare       *float64 `json:"lead_share,omitempty"`
	MeasuredMatches int      `json:"measured_matches"`
	Matches         int      `json:"matches"`
}

// ObjectiveKillsSeries est la série des éliminations liées à l'objectif par période : la granularité
// choisie selon la durée du périmètre (celle de OutcomesOverTime) et un point par période.
type ObjectiveKillsSeries struct {
	Granularity string                      `json:"granularity" enum:"day,week,month" doc:"Largeur d'une période : jour, semaine ISO ou mois."`
	Points      []ObjectiveKillsPeriodPoint `json:"points" doc:"Une période par élément, du plus ancien au plus récent."`
}

// ObjectiveKillsPeriodPoint est, pour une période (jour, semaine ou mois : la même granularité que
// OutcomesOverTime), les éliminations liées à l'objectif du joueur suivi, tous modes réunis, ramenées au
// nombre de matchs à objectif de la période.
type ObjectiveKillsPeriodPoint struct {
	StartDate string `json:"start_date" doc:"Premier jour de la période (AAAA-MM-JJ)."`
	// Matches : tous les matchs du périmètre dans la période, à objectif ou non.
	Matches int `json:"matches"`
	// MeasuredMatches : les matchs de la période dont les éliminations d'objectif sont mesurées.
	MeasuredMatches int `json:"measured_matches"`
	// Kills : somme des cinq éliminations liées à l'objectif sur ces matchs (aides sur le VIP exclues).
	Kills int `json:"kills"`
	// PerMatch : Kills / MeasuredMatches, arrondi à deux décimales ; absent quand aucun match n'est mesuré
	// (la courbe s'interrompt, elle ne tombe pas à zéro).
	PerMatch *float64 `json:"per_match,omitempty"`
}

// SoloSessionPerfBlock contient les points + leur granularité (session, week,
// month) pour permettre au frontend de labelliser correctement.
type SoloSessionPerfBlock struct {
	// Granularity : "session" | "week" | "month" — choisie automatiquement
	// selon la densité (≤30 points → session, sinon week, sinon month).
	Granularity string                 `json:"granularity"`
	Points      []SoloSessionPerfPoint `json:"points"`
}

// TimeseriesCumulTab est l'onglet Cumul.
type TimeseriesCumulTab struct {
	CumulativeKD  []CumulativePoint `json:"cumulative_kd"`
	CumulativeNet []CumulativePoint `json:"cumulative_net"`
	RollingKD     []CumulativePoint `json:"rolling_kd"`
}

// TimeseriesIntensityTab est l'onglet Intensité.
type TimeseriesIntensityTab struct {
	HeatmapData     []IntensityHeatmapPoint `json:"heatmap_data"`
	ScorePerMinData []CumulativePoint       `json:"score_per_min_data"`
}

// IntensityHeatmapPoint est un point de la heatmap jour×heure.
type IntensityHeatmapPoint struct {
	DayOfWeek int     `json:"day_of_week"` // 0=lundi, 6=dimanche
	Hour      int     `json:"hour"`        // 0-23
	Count     int     `json:"count"`
	AvgKD     float64 `json:"avg_kd"`
}

// TimeseriesDistributionsTab est l'onglet Distributions.
type TimeseriesDistributionsTab struct {
	KDABuckets         []DistributionBucket `json:"kda_buckets"`
	KillsBuckets       []DistributionBucket `json:"kills_buckets"`
	AccuracyBuckets    []DistributionBucket `json:"accuracy_buckets"`
	ScorePerMinBuckets []DistributionBucket `json:"score_per_min_buckets"`
	RollingWRBuckets   []DistributionBucket `json:"rolling_wr_buckets"`
	// LifeBuckets : distribution de la durée de vie moyenne par match. Source =
	// avg_life_seconds (valeur RÉELLE de l'API) ; repli sur le proxy
	// time_played_seconds / (deaths + 1) quand elle est absente (matchAvgLifeSeconds,
	// même helper que CorrelationPoints ci-dessous — D-09 V721-14a). Bins de 5
	// secondes. Alimente l'histogramme "Average life" timeseries.09.
	LifeBuckets []DistributionBucket `json:"life_buckets"`
	// PerfScoreBuckets : distribution du performance_score par match
	// (PerfScoreComputed du sync). Bins de 5 points sur [0, 100].
	// Alimente l'histogramme "Performance" timeseries.09.
	PerfScoreBuckets []DistributionBucket `json:"perf_score_buckets"`
	// PersonalScoreBuckets : distribution du score personnel par match
	// (PersonalScore — synced depuis match_participants). Bins de 250 points.
	PersonalScoreBuckets []DistributionBucket `json:"personal_score_buckets"`
	// MaxKillingSpreeBuckets : distribution du max killing spree par match
	// (MaxKillingSpree — synced depuis match_participants). Bin = 1 (entiers).
	MaxKillingSpreeBuckets []DistributionBucket  `json:"max_killing_spree_buckets"`
	CorrelationPoints      []CorrelationDataPair `json:"correlation_points"`
}

// DistributionBucket est un bucket pour un histogramme de distribution.
//
// P7.1 (revue 2026-04-29) : champs renommés `BinStart/BinEnd` (terme ECharts)
// → `BucketLower/BucketUpper` (sémantique métier). Le bucket représente une
// tranche [BucketLower, BucketUpper) d'une métrique (KDA, kills, accuracy…) ;
// les noms ECharts ne portaient pas cette intention.
type DistributionBucket struct {
	BucketLower float64 `json:"bucket_lower"`
	BucketUpper float64 `json:"bucket_upper"`
	Count       int     `json:"count"`
}

// CorrelationDataPair est une paire (x, y) pour un scatter plot de corrélation.
//
// P7.1 (revue 2026-04-29) : champs renommés vers une sémantique métier.
// `Label` (composite ECharts "kills_vs_kd") → couple `MetricXKey/MetricYKey`
// (clés canoniques séparées) ; `X/Y` (axes ECharts) → `XValue/YValue` (valeurs
// pour ces deux métriques).
//
// Exemples MetricXKey/MetricYKey : ("kills","kd_ratio"), ("lifespan","kills"),
// ("accuracy","kda"), ("kills","deaths"), ("mmr_team","mmr_enemy").
type CorrelationDataPair struct {
	MetricXKey string  `json:"metric_x_key"`
	MetricYKey string  `json:"metric_y_key"`
	XValue     float64 `json:"x_value"`
	YValue     float64 `json:"y_value"`
	Outcome    *int    `json:"outcome"` // nil si inconnu ; 2=victoire, 3=défaite, 1=égalité
}

// TimeseriesMatchRow est une ligne de données par match pour les charts timeline.
// Fourni dans TimeseriesPageResponse.MatchRows pour permettre au frontend de
// construire les graphes K/D/A, assists, dégâts, perf score, etc.
type TimeseriesMatchRow struct {
	MatchID   string    `json:"match_id"`
	Index     int       `json:"index"`
	StartTime time.Time `json:"start_time"`
	Kills     int       `json:"kills"`
	Deaths    int       `json:"deaths"`
	Assists   int       `json:"assists"`
	// KDA et KDRatio exposés par P2.5 (revue 2026-04-29 ADR 0006).
	// Ils débloquent la suppression du recompute K/D côté front
	// (TimeseriesKdaBars.tsx:78 — voir B3).
	KDA           *float64 `json:"kda,omitempty"`
	KDRatio       *float64 `json:"kd_ratio,omitempty"`
	Accuracy      *float64 `json:"accuracy"`
	Outcome       *int     `json:"outcome"`
	PersonalScore *int     `json:"personal_score"`
	// CareerXPEstimated — XP de carrière (Career Rank) ESTIMÉE gagnée sur ce match :
	// multiplicateur d'éra × personal_score (analysis.EstimateCareerXP). nil hors
	// titre à capability analytics.career_xp_estimate (Infinite), match Firefight, ou
	// personal_score absent → le point est exclu de la série « XP de carrière (estimée) ».
	CareerXPEstimated *int     `json:"career_xp_estimated,omitempty"`
	DamageDealt       *float64 `json:"damage_dealt"`
	DamageTaken       *float64 `json:"damage_taken"`
	PerfScore         *float64 `json:"perf_score"`
	Rank              *int     `json:"rank"`
	PlaylistName      string   `json:"playlist_name"`
	TimePlayedSeconds *int     `json:"time_played_seconds"`
	// AvgLifeSeconds : durée de vie moyenne RÉELLE du match (match_participants.
	// avg_life_seconds, API native). Remplace l'estimation historique
	// `time_played / (morts + 1)` côté front et côté buckets. nil sur les matchs
	// antérieurs à la colonne / titres sans la métrique → le consommateur reprend
	// le proxy (repli tracé, cf. service.matchAvgLifeSeconds).
	AvgLifeSeconds *float64 `json:"avg_life_seconds,omitempty"`
	// DominanceFlag : badge narratif du match — 0=aucun, 1=domination,
	// 2=humiliation, 3=remontada, 4=débandade, 5=contre-remontada
	// (cf. canonical.DominanceFlag). `omitempty` : 0 disparaît du JSON, le front
	// ne dessine alors aucun marqueur sur la bande de résultats (titre sans
	// timeline de score, ex. Halo 5 → dégradation silencieuse et correcte).
	DominanceFlag int `json:"dominance_flag,omitempty"`
	// Métriques alimentant les charts Forme (timeseries.16) — sync depuis
	// match_participants (max_killing_spree, headshot_kills, perfect_kills).
	MaxKillingSpree *int `json:"max_killing_spree,omitempty"`
	HeadshotKills   *int `json:"headshot_kills,omitempty"`
	PerfectKills    *int `json:"perfect_kills,omitempty"`
	// Nom de carte pour les étiquettes X compactes (timeseries.14 "Stats par minute"
	// reprend le format `#N\nMap` de la page Contributions Squad), dans la langue de la
	// requête (repli sur la langue de repli).
	MapName string `json:"map_name,omitempty"`
	// MapLabel : le nom de la carte dans la langue de la requête, vide quand la carte n'a pas
	// de nom dans cette langue (MapName rend alors le nom de repli).
	MapLabel string `json:"map_label,omitempty"`
	// Skill rank (CSR ou LUSR) — rating brut + type + contexte playlist/saison.
	SkillRatingValue          *float64 `json:"skill_rating_value,omitempty"`
	SkillRatingType           string   `json:"skill_rating_type,omitempty"`
	SkillPlaylistGroup        *string  `json:"skill_playlist_group,omitempty"`
	SkillSeasonID             *string  `json:"skill_season_id,omitempty"`
	SkillMeasurementRemaining *int     `json:"skill_measurement_remaining,omitempty"`
	// Session de rattachement — alimente l'agrégat "Performance solo par session".
	SessionLabel *string `json:"session_label,omitempty"`
	// MMR équipe — alimente le chart "Performance par session" (axe MMR moyen).
	TeamMMR *float64 `json:"team_mmr,omitempty"`
	// Stats attendues (écart au FDA attendu, chart « Écart au FDA attendu »).
	// KdaExpected = kills_expected + assists_expected/3 − deaths_expected
	// (analysis.ExpectedFDA). Tous nil hors titre à CapExpectedStats (Halo 5) ou
	// match sans attendu → le chart est gaté par la capability côté front.
	KillsExpected   *float64 `json:"kills_expected,omitempty"`
	DeathsExpected  *float64 `json:"deaths_expected,omitempty"`
	AssistsExpected *float64 `json:"assists_expected,omitempty"`
	KdaExpected     *float64 `json:"kda_expected,omitempty"`
}

// ---------------------------------------------------------------------------
// Réponse
// ---------------------------------------------------------------------------

// TimeseriesPageResponse est la réponse de POST /pages/timeseries.
type TimeseriesPageResponse struct {
	TotalMatches int                  `json:"total_matches"`
	MatchRows    []TimeseriesMatchRow `json:"match_rows"`
	SummaryTab   TimeseriesSummaryTab `json:"summary_tab"`
	CumulTab     TimeseriesCumulTab   `json:"cumul_tab"`

	IntensityTab     TimeseriesIntensityTab     `json:"intensity_tab"`
	DistributionsTab TimeseriesDistributionsTab `json:"distributions_tab"`
	// TopWeapons : top 10 armes par kills sur le scope filtré (chart .04).
	// Vide si WeaponKillsRepository non câblé ou aucun kill enregistré.
	TopWeapons []TimeseriesWeaponKill `json:"top_weapons"`
	// KillTypes : « répartition des frags » par TYPE sur la période (1er onglet,
	// donut). Types d'arme + mécaniques natives Halo 5. Nil si aucun match.
	// Capability-gated côté front (donut masqué hors h5).
	KillTypes *TimeseriesKillTypes `json:"kill_types,omitempty"`
	// ObjectiveStats : cumul CTF/Zones/Oddball du joueur suivi sur le scope (carte
	// « Objectifs » sobre du bandeau). nil pour un titre sans capability
	// match.objective.stats (Halo 5) ou un scope sans match à objectif. Choix P4 :
	// KPI agrégé de scope (pas de champs par-match sur TimeseriesMatchRow) — cf.
	// PLAN_V72_OBJECTIVE_STATS.md, Journal P4.
	ObjectiveStats *ObjectiveAggregate `json:"objective_stats,omitempty"`
	// ObjectiveKillsOverTime : éliminations liées à l'objectif par match à objectif, par période (même
	// granularité que OutcomesOverTime). Même condition que ObjectiveStats ; absent quand aucun match du
	// périmètre n'a d'élimination d'objectif mesurée.
	ObjectiveKillsOverTime *ObjectiveKillsSeries `json:"objective_kills_over_time,omitempty"`
	// OutcomesOverTime : V/D/N/X agrégés par période (chart .05).
	// La granularité (jour/semaine/mois) est choisie automatiquement selon
	// la durée du scope : <=14j → jour, <=120j → semaine, sinon mois.
	OutcomesOverTime []OutcomesPeriodPoint `json:"outcomes_over_time"`
	// RolesOverTime : temps passé MVP, LVP et classé par période, aux périodes de OutcomesOverTime,
	// sur les matchs MESURÉS (rôles MVP et LVP dans le temps). Absent quand aucun ne l'est ou que le
	// titre ne les mesure pas.
	RolesOverTime *RolesOverTime `json:"roles_over_time,omitempty"`
	// MapBreakdown : stats par carte — session courante (filtrée) avec leurs
	// pendants historiques (tous matchs solo). Alimente teammates.02 (bullet
	// winrate) et teammates.13 (grouped-bar perf) sur la page Stats. Vide si
	// aucun match dans le scope.
	MapBreakdown []MapBreakdownRow `json:"map_breakdown"`
	// FirstBlood : premiers frag/mort PAR MATCH du joueur suivi (une seule série
	// en solo), alimenté via highlight_events. Vide si HighlightEventsRepo absent
	// ou aucun event dans le scope.
	FirstBlood []FirstBloodPlayerSeries `json:"first_blood,omitempty"`
	// IntensityRows : 1 ligne par match × 10 phases normalisées (0..1) — frags
	// du joueur sur la timeline du match, source highlight_events.
	IntensityRows []IntensityMatchRow `json:"intensity_rows,omitempty"`
	// IntensityRowsTeam / IntensityRowsLobby : les deux COURBES DE RÉFÉRENCE du même
	// profil (2026-09-19) — les frags de l'ÉQUIPE ALLIÉE du joueur, et ceux de TOUT le
	// lobby. Même forme, même normalisation, même producteur que `IntensityRows` : seule
	// la population de tueurs retenue change. `IntensityRowsTeam` est absent quand le
	// titre ne publie pas ses participants — la courbe manque alors, jamais à plat.
	IntensityRowsTeam  []IntensityMatchRow `json:"intensity_rows_team,omitempty"`
	IntensityRowsLobby []IntensityMatchRow `json:"intensity_rows_lobby,omitempty"`
	// SoloSessionPerf : agrégat par session/semaine/mois sur la population
	// solo complète (ignore filtres period/sessions/cascade). Alimente
	// "Performance solo par session" sur l'onglet Synthèse. Granularité
	// auto-adaptative selon la densité.
	SoloSessionPerf *SoloSessionPerfBlock `json:"solo_session_perf,omitempty"`
	// LeadShareByMonth : la MAINMISE par mois sur la population solo complète (comme SoloSessionPerf :
	// ignore filtres period/sessions/cascade) — moyenne des matchs MESURÉS du mois. Vide sans match.
	LeadShareByMonth []LeadSharePeriodPoint `json:"lead_share_by_month,omitempty"`
	// BriefingKPIs alimente le composant <SessionBriefing> en haut de la page
	// (mode solo : pas de squad verdict). Calcule sur les memes match_ids que
	// les autres onglets (apres filtres). Nil si aucun match.
	BriefingKPIs *KPIStats `json:"briefing_kpis,omitempty"`
	// FragDistribution : répartition hiérarchique classe→rôle (sunburst v2) sur le
	// scope filtré. Réutilise le builder partagé buildFragDistribution (classes API
	// melee/grenade/spartan + total, classes gun depuis le registre). Nil si aucun
	// frag. Title-agnostic (spartan_ability capability-gated native_kill_mechanics).
	FragDistribution *FragDistribution `json:"frag_distribution,omitempty"`
	// PrecisionSeries : précision par match sur le périmètre filtré (une ligne de points par arme tirée,
	// « Toutes armes » comprise). Les points portent la ligne de l'arme choisie par
	// TimeseriesQueryRequest.PrecisionWeapon ; la liste des armes porte tous les choix. Nil pour un titre
	// sans précision par arme.
	PrecisionSeries *PrecisionSeries `json:"precision_series,omitempty"`
	// WeaponRange : portée et dénivelé des engagements (mes frags ET mes morts, par arme),
	// sur le MÊME scope filtré que le reste de la page. Section déplacée de la Synthèse vers
	// l'onglet Résumé le 2026-09-13 ; même producteur, même contrat de dégradation :
	// nil (champ omis) pour un titre sans positions par kill, un scope non décodé ou une
	// lecture en échec — jamais une section vide. Gated côté front par la capability
	// produit `weapon_range`. Cf. service/synthesis_weapon_range.go.
	WeaponRange *SynthesisWeaponRange `json:"weapon_range,omitempty"`
	// RangeProfiles : le nuage des RÔLES DE PORTÉE du joueur consulté (lot U, décision
	// D23-a) — un profil par match de la fenêtre filtrée, portant la médiane du joueur et
	// celle du LOBBY ENTIER du match, qui en est le référentiel.
	//
	// AUTRE QUESTION QUE `WeaponRange`, qui l'accompagne : celle-ci donne des mètres PAR
	// ARME, celui-là une position relative DANS LE TEMPS (« quel joueur suis-je devenu sur
	// cette période »). MÊME producteur et MÊME DTO que la page Sessions et l'Escouade —
	// les trois pages se lisent avec la même grammaire (service/match_range_block.go).
	//
	// Nil (champ omis) pour un titre sans décodeur de film, un scope non décodé ou une
	// lecture en échec — jamais un bloc vide.
	RangeProfiles *MatchRangeBlock `json:"range_profiles,omitempty"`
	// Emprise : l'onglet « Usages » — l'Emprise appliquée aux matchs solo de la fenêtre
	// (solo_emprise.go). Nil quand la fenêtre n'a aucun match ; sans film, seule la feuille de
	// match (frags aux armes spéciales) y est servie et FilmUnavailable dit pourquoi.
	Emprise *SoloEmpriseBlock `json:"emprise,omitempty"`
	// PlayerEmblemURL : l'emblème du joueur consulté (fiche « Ma part à l'objectif ») ; vide quand
	// il n'est pas connu — le web pose alors l'initiale.
	PlayerEmblemURL string `json:"player_emblem_url,omitempty"`
	// LivesNearTeammate : « Mes vies : près d'un coéquipier ou seul » (timeseries_lives.go). Nil sans
	// `film.kill_positions`, sur lecture en échec ou sans aucune vie du joueur sur la fenêtre.
	LivesNearTeammate *TimeseriesLivesNearTeammate `json:"lives_near_teammate,omitempty"`
	// Coordination : le bloc « Appui reçu » DANS LE TEMPS (lot N1, décisions D22) — les
	// mêmes grandeurs que la page Sessions, groupées PAR SOIRÉE (`sessions`), sur le MÊME
	// scope filtré que le reste de la page.
	//
	// LA SOIRÉE, PAS LE MATCH : à l'échelle d'un match, les dénominateurs des parts d'appui
	// (frags du joueur, assistances de l'équipe) comptent quelques unités — une part bouge de
	// plusieurs points pour un seul événement, et la frise par match dessinerait le bruit.
	//
	// MÊME producteur que la page Sessions (service/coordination_block.go), même contrat
	// de dégradation : nil sans match, Available=false avec raison machine sinon.
	Coordination *CoordinationBlock `json:"coordination,omitempty"`

	// SquadFormes : bloc « Les formes retenues » — la matière des cartes d'objectif de l'onglet
	// « Usages » (rapport de force par famille de mode, ma part à l'objectif). MÊME producteur que
	// l'Escouade (`squadagg.BuildSquadFormesBlock`) et MÊME scope que le reste de la page —
	// aucune seconde doctrine de périmètre. nil quand le scope est
	// vide ; Available=false avec raison machine pour un titre sans film.usage_summary.
	SquadFormes *SquadFormesBlock `json:"formes_retenues,omitempty"`
}
