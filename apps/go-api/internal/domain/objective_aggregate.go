package domain

// ObjectiveAggregate — cumul des stats objectifs (CTF/Zones/Oddball) d'un joueur
// sur un ENSEMBLE de matchs (agrégat à la lecture, SUM sur match_objective_stats_latest).
// Sert les KPI « Objectifs » sobres des pages Synthèse et Escouade. Un scope peut
// mêler plusieurs modes → plusieurs blocs non nuls (le front n'affiche que les KPI
// pertinents, valeur > 0). Durées en secondes (cumul). Tous les champs omitempty :
// une valeur zéro disparaît du JSON (le front la traite comme absente / non pertinente).
type ObjectiveAggregate struct {
	// CTF (cumul)
	FlagCaptures       int     `json:"flag_captures,omitempty"`
	FlagReturns        int     `json:"flag_returns,omitempty"`
	FlagSteals         int     `json:"flag_steals,omitempty"`
	FlagCarrierSeconds float64 `json:"flag_carrier_seconds,omitempty"`
	// Zones (cumul)
	ZoneCaptures int     `json:"zone_captures,omitempty"`
	ZoneSecures  int     `json:"zone_secures,omitempty"`
	ZoneSeconds  float64 `json:"zone_seconds,omitempty"`
	// Oddball (cumul)
	SkullGrabs          int     `json:"skull_grabs,omitempty"`
	SkullCarrierSeconds float64 `json:"skull_carrier_seconds,omitempty"`
	// Éliminations liées à l'objectif (cumul) : porteurs et rapatrieurs de drapeau, attaquants et
	// défenseurs de zone, porteurs du crâne. Les aides sur le VIP restent à part : ce sont des aides,
	// elles n'entrent pas dans [ObjectiveMatchKills.Kills].
	FlagCarriersKilled  int `json:"flag_carriers_killed,omitempty"`
	FlagReturnersKilled int `json:"flag_returners_killed,omitempty"`
	ZoneOffensiveKills  int `json:"zone_offensive_kills,omitempty"`
	ZoneDefensiveKills  int `json:"zone_defensive_kills,omitempty"`
	SkullCarriersKilled int `json:"skull_carriers_killed,omitempty"`
	VipAssists          int `json:"vip_assists,omitempty"`
}

// IsEmpty indique qu'aucune stat objectif n'est présente (tous les cumuls à zéro)
// → le caller sert nil (bloc omis, section masquée côté front).
func (o ObjectiveAggregate) IsEmpty() bool {
	return o.FlagCaptures == 0 && o.FlagReturns == 0 && o.FlagSteals == 0 &&
		o.FlagCarrierSeconds == 0 && o.ZoneCaptures == 0 && o.ZoneSecures == 0 &&
		o.ZoneSeconds == 0 && o.SkullGrabs == 0 && o.SkullCarrierSeconds == 0 &&
		o.FlagCarriersKilled == 0 && o.FlagReturnersKilled == 0 && o.ZoneOffensiveKills == 0 &&
		o.ZoneDefensiveKills == 0 && o.SkullCarriersKilled == 0 && o.VipAssists == 0
}

// WithoutKillTotals rend le cumul sans les six totaux d'élimination liés à l'objectif (porteurs et rapatrieurs de
// drapeau, attaque et défense de zone, porteurs du crâne, aides sur le VIP) : la projection servie à la Synthèse,
// dont les KPI « Objectifs » ne lisent que les actions et les durées. Les Séries temporelles, Sessions et
// Escouade les servent en entier.
func (o ObjectiveAggregate) WithoutKillTotals() ObjectiveAggregate {
	o.FlagCarriersKilled, o.FlagReturnersKilled, o.ZoneOffensiveKills = 0, 0, 0
	o.ZoneDefensiveKills, o.SkullCarriersKilled, o.VipAssists = 0, 0, 0
	return o
}

// ObjectiveMatchKills est, pour UN match, la somme des cinq éliminations liées à l'objectif du joueur
// (porteurs et rapatrieurs de drapeau, attaquants et défenseurs de zone, porteurs du crâne). Measured
// dit que l'une au moins des cinq colonnes est renseignée : un match de Chasse au VIP ou d'Extraction
// a une ligne d'objectif sans aucune d'elles, il ne compte pas comme « match à objectif » d'une moyenne
// d'éliminations (un zéro inventé la tirerait vers le bas).
type ObjectiveMatchKills struct {
	Kills    int
	Measured bool
}
