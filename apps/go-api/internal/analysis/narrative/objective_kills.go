package narrative

import "levelup/go-api/internal/domain"

// objective_kills.go — LES ÉLIMINATIONS LIÉES À L'OBJECTIF : la liste des cinq colonnes de
// `match_objective_stats` que la grandeur additionne, source unique de ses deux lectures (le SQL par match
// des Séries temporelles, la somme par ligne de la feuille d'objectif de Sessions et d'Escouade).
//
// Cinq colonnes : porteurs et rapatrieurs de drapeau, attaquants et défenseurs de zone, porteurs du crâne.
// Les aides sur le VIP n'en font pas partie (des aides, pas des éliminations) ; les porteurs de graine du
// Stockpile non plus (grandeur de ce mode seul, décision de B.3).

// objectiveKillColumns : les colonnes additionnées, dans l'ordre de leur famille.
var objectiveKillColumns = []string{
	objectiveColFlagCarriersKilled,
	objectiveColFlagReturnersKilled,
	objectiveColZoneOffensiveKills,
	objectiveColZoneDefensiveKills,
	objectiveColSkullCarriersKilled,
}

// ObjectiveKillColumns rend une copie des cinq colonnes d'élimination liées à l'objectif.
func ObjectiveKillColumns() []string { return append([]string(nil), objectiveKillColumns...) }

// ObjectiveKillsOf somme les cinq colonnes d'une feuille de valeurs (une colonne absente vaut zéro).
func ObjectiveKillsOf(values map[string]float64) int {
	var total float64
	for _, c := range objectiveKillColumns {
		total += values[c]
	}
	return int(total)
}

// AddObjectiveValues ajoute une feuille de valeurs (une ligne de `match_objective_stats` projetée, les
// colonnes absentes valant zéro) au cumul d'objectif d'un joueur : le MÊME agrégat que servent les Séries
// temporelles et la Synthèse (domain.ObjectiveAggregate), rempli depuis la feuille d'un match de Sessions
// ou d'Escouade.
func AddObjectiveValues(agg *domain.ObjectiveAggregate, values map[string]float64) {
	agg.FlagCaptures += int(values[objectiveColFlagCaptures])
	agg.FlagReturns += int(values[objectiveColFlagReturns])
	agg.FlagSteals += int(values[objectiveColFlagSteals])
	agg.FlagCarrierSeconds += values[objectiveColTimeAsFlagCarrier]
	agg.ZoneCaptures += int(values[objectiveColZoneCaptures])
	agg.ZoneSecures += int(values[objectiveColZoneSecures])
	agg.ZoneSeconds += values[objectiveColTimeInZones]
	agg.SkullGrabs += int(values[objectiveColSkullGrabs])
	agg.SkullCarrierSeconds += values[objectiveColTimeAsSkullCarrier]
	agg.FlagCarriersKilled += int(values[objectiveColFlagCarriersKilled])
	agg.FlagReturnersKilled += int(values[objectiveColFlagReturnersKilled])
	agg.ZoneOffensiveKills += int(values[objectiveColZoneOffensiveKills])
	agg.ZoneDefensiveKills += int(values[objectiveColZoneDefensiveKills])
	agg.SkullCarriersKilled += int(values[objectiveColSkullCarriersKilled])
	agg.VipAssists += int(values[objectiveColVipAssists])
}
