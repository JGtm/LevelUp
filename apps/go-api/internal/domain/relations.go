// Package domain — relations.go : types de la page Communauté > Relations
// (hub des joueurs récurrents). Aucune logique, uniquement des structs +
// la ligne brute repo (RelationRawRow). La réponse JSON {overview, relations[]}
// est consommée par apps/web/src/features/palmares/PalmaresRelationsPage.tsx.
package domain

import "time"

// RelationRawRow : ligne brute de la requête Relations (Q28). Une ligne par
// joueur récurrent (>= 2 matchs communs). first_seen / last_seen sont des
// time.Time zéro quand match_registry n'a pas de start_time pour ces matchs.
type RelationRawRow struct {
	XUID           string
	Gamertag       string
	TotalMatches   int
	TeammateCount  int
	EnemyCount     int
	TeammateWins   int
	TeammateLosses int
	EnemyWins      int
	EnemyLosses    int
	KillsDealt     int
	DeathsSuffered int
	AvgKDAWith     *float64 // KDA moyen sur les matchs en allié (nil si aucun)
	AvgKDAAgainst  *float64 // KDA moyen sur les matchs en ennemi (nil si aucun)
	FirstSeen      time.Time
	LastSeen       time.Time
}

// RelationBadge : badge résolu pour une relation. Style "tinted" (badges
// narratifs existants, fond teinté) ou "solid" (nouveaux badges, fond plein +
// texte blanc côté front).
type RelationBadge struct {
	LabelKey   string         `json:"label_key"`
	ColorToken string         `json:"color_token"`
	Style      string         `json:"style"` // "tinted" | "solid"
	Detail     map[string]any `json:"detail,omitempty"`
}

// RelationInsight : une relation enrichie (un joueur récurrent), prête à être
// affichée dans le tableau du hub.
type RelationInsight struct {
	XUID     string `json:"xuid"`
	Gamertag string `json:"gamertag"`

	TotalMatches int `json:"total_matches"`

	TeammateMatches int      `json:"teammate_matches"`
	TeammateWins    int      `json:"teammate_wins"`
	TeammateWinRate *float64 `json:"teammate_win_rate"`

	EnemyMatches int      `json:"enemy_matches"`
	EnemyWins    int      `json:"enemy_wins"`
	EnemyWinRate *float64 `json:"enemy_win_rate"`

	AvgKDAWith    *float64 `json:"avg_kda_with"`
	AvgKDAAgainst *float64 `json:"avg_kda_against"`

	KillsDealt     int      `json:"kills_dealt"`
	DeathsSuffered int      `json:"deaths_suffered"`
	DuelRatio      *float64 `json:"duel_ratio"`

	// Assists : assistances échangées sur les matchs mesurés joués ensemble (même
	// équipe). Absent (nil) = aucun match mesuré ensemble — l'écran affiche « — », jamais 0.
	Assists *RelationAssists `json:"assists,omitempty"`

	FirstSeenAt *string `json:"first_seen_at"`
	LastSeenAt  *string `json:"last_seen_at"`

	Category string          `json:"category"` // "ally" | "enemy" | "mixed"
	IsCore   bool            `json:"is_core"`  // noyau dur (source unique : analysis/relations.IsCore)
	Badges   []RelationBadge `json:"badges"`
}

// RelationCSR : snapshot CSR courant (le plus récent) d'une relation classée, lu
// best-effort depuis la vue append-only match_csrs_latest (règle ART n°2). Sert le
// contexte CSR de la bête noire (lot relations-G). Tous les champs sont optionnels :
// nil = donnée absente. Un *RelationCSR nil (au niveau RelationRef) signifie qu'AUCUNE
// ligne CSR n'existe pour ce joueur (relation social, ou classé non collecté) → rien
// n'est affiché côté front (dégradation gracieuse, pas de « N/A »).
type RelationCSR struct {
	Tier        *string  `json:"tier"`         // nom de palier EN canonique ("Onyx", "Diamond"…), nil si absent
	SubTier     *int     `json:"sub_tier"`     // sous-palier 1..6 (0/nil pour Onyx, palier ouvert)
	RatingValue *float64 `json:"rating_value"` // CSR numérique (utile pour Onyx), nil si absent
}

// RelationRef : référence légère vers une relation (KPI hero binôme/bête noire).
type RelationRef struct {
	Gamertag string   `json:"gamertag"`
	WinRate  *float64 `json:"win_rate"`
	Matches  int      `json:"matches"`

	// CSR : snapshot CSR courant de la bête noire (lot relations-G, best-effort).
	// Peuplé UNIQUEMENT pour top_nemesis quand une ligne CSR existe dans
	// match_csrs_latest ; nil sinon (top_ally, ou nemesis social/non classé) —
	// dégradation gracieuse, rien à afficher.
	CSR *RelationCSR `json:"csr,omitempty"`
}

// RelationsOverview : KPI agrégés du hub Relations.
type RelationsOverview struct {
	DistinctPlayers int          `json:"distinct_players"`
	AlliesCount     int          `json:"allies_count"`
	RivalsCount     int          `json:"rivals_count"`
	CoreCount       int          `json:"core_count"`
	TopAlly         *RelationRef `json:"top_ally"`
	TopNemesis      *RelationRef `json:"top_nemesis"`

	// PlayerWinRate : taux de victoire HISTORIQUE (tout-temps) du joueur, 0..1,
	// nil si aucun match décisif. Référence stable du « lift » de la carte Noyau
	// dur (WR ensemble − moyenne perso historique). Volontairement NON scopé :
	// le lift mesure l'écart à la moyenne de carrière, pas à la fenêtre filtrée.
	PlayerWinRate *float64 `json:"player_win_rate"`

	// CoreRecentForm : issue (« win » | « loss » | « other ») des N derniers
	// matchs du joueur joués À CÔTÉ d'au moins un membre du noyau dur, ordonnés
	// ancien→récent. Frise unifiée (pas par joueur) : gère le fait que les
	// fidèles ne se croisent pas forcément. Vide si pas de noyau / pas de donnée.
	CoreRecentForm []string `json:"core_recent_form"`

	// TopAllyRecentForm : même chose mais pour le SEUL binôme (top_ally),
	// alimente la sparkline de la carte binôme. Vide si pas de binôme / pas de
	// donnée. Enrichissement additif (best-effort).
	TopAllyRecentForm []string `json:"top_ally_recent_form"`

	// TopNemesisRecentForm : miroir ennemi de TopAllyRecentForm — issues des N
	// derniers matchs joués CONTRE la bête noire (top_nemesis, équipe adverse),
	// ancien→récent. Alimente la sparkline « Derniers matchs » de la carte bête
	// noire. Vide si pas de bête noire / pas de donnée. Additif (best-effort).
	TopNemesisRecentForm []string `json:"top_nemesis_recent_form"`
}

// CoreEngagement : agrégats joueur-centriques de la carte résumé du noyau dur,
// renvoyés en un seul appel repo (limite la surface d'interface) :
//   - PlayerWinRate : WR historique (tout-temps) du joueur — référence du lift.
//   - RecentForm : issues des N derniers matchs joués avec un membre du noyau
//     (ancien→récent, « win » | « loss » | « other »).
type CoreEngagement struct {
	PlayerWinRate *float64
	RecentForm    []string
}

// RelationsPageResponse : réponse complète de
// GET /players/{slug}/pages/palmares/relations.
type RelationsPageResponse struct {
	Overview  RelationsOverview `json:"overview"`
	Relations []RelationInsight `json:"relations"`
}

// ---------------------------------------------------------------------------
// Phase 3a — Moments & Rivalités (sous-endpoint dédié /relations/moments)
// ---------------------------------------------------------------------------

// RelationHeatmapRawRow : ligne brute du heatmap relation × heure
// (top-N relations par matchs communs). Heure/jour en fuseau utilisateur (session).
type RelationHeatmapRawRow struct {
	XUID     string
	Gamertag string
	Hour     int // 0..23 (fuseau utilisateur, session DuckDB)
	Dow      int // 0=dimanche … 6=samedi (fuseau utilisateur)
	Count    int // matchs communs sur cette (heure, jour)
}

// RelationHeatmapCell : une cellule du heatmap agrégé « Quand tu les croises »
// (une relation × une heure 0..23). Intensity = count de matchs communs.
type RelationHeatmapCell struct {
	XUID     string `json:"xuid"`
	Gamertag string `json:"gamertag"`
	Hour     int    `json:"hour"` // 0..23 (fuseau utilisateur)
	Count    int    `json:"count"`
}

// RelationHeatmapDowCell : variante par JOUR DE SEMAINE du heatmap « Quand tu
// les croises » (une relation × un jour). DayOfWeek : 0=dimanche … 6=samedi (fuseau utilisateur).
type RelationHeatmapDowCell struct {
	XUID      string `json:"xuid"`
	Gamertag  string `json:"gamertag"`
	DayOfWeek int    `json:"day_of_week"`
	Count     int    `json:"count"`
}

// RelationHeatmapDayMomentCell : variante par JOUR ET MOMENT du heatmap « Quand tu
// les croises » (une relation × un jour × un des quatre moments). DayOfWeek : 0=dimanche
// … 6=samedi, comme RelationHeatmapDowCell. Moment : 0=matin (6-12 h), 1=après-midi
// (12-18 h), 2=soir (18-24 h), 3=nuit (0-6 h, rattachée au jour d'AVANT : un match du
// lundi à 2 h compte dans « dimanche, nuit »). Fuseau utilisateur.
type RelationHeatmapDayMomentCell struct {
	XUID      string `json:"xuid"`
	Gamertag  string `json:"gamertag"`
	DayOfWeek int    `json:"day_of_week"`
	Moment    int    `json:"moment"`
	Count     int    `json:"count"`
}

// RelationDuelRawRow : ligne brute de la timeline d'un rival (un match commun
// joué en ennemi), ordonnée ancien→récent. Result est title-aware (1=win,
// 2=loss, 0=autre), décidé en SQL via outcomeSQLEq (jamais 2/3 en dur).
type RelationDuelRawRow struct {
	MatchID       string
	StartTime     time.Time
	Result        int // 1=win, 2=loss, 0=non décisif (analysis/relations.Result*)
	KillsOnRival  int
	DeathsByRival int
	Mode          string // mode du match dans la langue de la requête (repli : pair_name du registre), '' si absent
	MapName       string // carte dans la langue de la requête (repli : registre), '' si absent
}

// RelationDuelEntry : un duel exposé dans la frise (DTO JSON).
type RelationDuelEntry struct {
	MatchID       string  `json:"match_id"`
	StartedAt     *string `json:"started_at"` // RFC3339 UTC (nil si start_time absent)
	Outcome       string  `json:"outcome"`    // "win" | "loss" | "other"
	KillsOnRival  int     `json:"kills_on_rival"`
	DeathsByRival int     `json:"deaths_by_rival"`
	Mode          string  `json:"mode"`     // mode du match, dans la langue de la requête, '' si absent
	MapName       string  `json:"map_name"` // carte du match, dans la langue de la requête, '' si absent
}

// RelationRivalry : une carte revanche (bête noire + autres rivaux). Frise des
// duels + taux de victoire glissant + KPIs (récent vs global, série en cours,
// écart de frags cumulé).
type RelationRivalry struct {
	XUID         string `json:"xuid"`
	Gamertag     string `json:"gamertag"`
	EnemyMatches int    `json:"enemy_matches"`

	Duels []RelationDuelEntry `json:"duels"` // ancien→récent

	// RollingWinRate : un point par duel (ancien→récent), aligné sur Duels.
	// nil ⇒ aucun duel décisif dans la fenêtre se terminant à ce point.
	RollingWinRate []*float64 `json:"rolling_win_rate"`
	RollingWindow  int        `json:"rolling_window"`

	RecentWinRate *float64 `json:"recent_win_rate"`
	GlobalWinRate *float64 `json:"global_win_rate"`
	CurrentStreak int      `json:"current_streak"` // >0 victoires, <0 défaites
	FragGap       int      `json:"frag_gap"`       // kills cumulés − morts cumulées
}

// RelationsMomentsResponse : réponse du sous-endpoint « Moments & Rivalités ».
type RelationsMomentsResponse struct {
	Heatmap    []RelationHeatmapCell    `json:"heatmap"`
	HeatmapDow []RelationHeatmapDowCell `json:"heatmap_dow"` // même top-N, agrégé par jour de semaine
	// HeatmapDayMoment : même top-N, agrégé par jour de semaine et moment de la journée.
	HeatmapDayMoment []RelationHeatmapDayMomentCell `json:"heatmap_day_moment"`
	Rivalries        []RelationRivalry              `json:"rivalries"`
	TopRelations     int                            `json:"top_relations"` // N relations dans le heatmap
}

// RivalEncounter : un nouveau duel (match en ennemi) détecté en post-sync contre
// un top rival du joueur (lot relations-E). Sert la notification « rival croisé ».
// Aucun JSON tag : type interne (jamais exposé par un endpoint) consommé par la
// closure post-sync qui l'émet en notification.
type RivalEncounter struct {
	XUID          string
	Gamertag      string
	MatchID       string
	StartedAt     time.Time
	Outcome       string // "win" | "loss" | "other" (canonical duel, cf. RelationDuelEntry.Outcome)
	KillsOnRival  int
	DeathsByRival int
}
