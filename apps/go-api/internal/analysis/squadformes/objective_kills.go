package squadformes

// objective_kills.go — LES ÉLIMINATIONS LIÉES À L'OBJECTIF de chaque joueur du bloc (Sessions, Escouade),
// lues dans les feuilles d'objectif du scope. Même grandeur, même liste de colonnes et même cumul que les
// Séries temporelles : narrative.ObjectiveKillsOf, narrative.AddObjectiveValues, domain.ObjectiveAggregate.

import (
	"math"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/domain"
)

// buildObjectiveKills rend, par joueur du bloc (le joueur de la page seul quand `squad` est vide) qui a une
// feuille sur au moins un match à objectif, son cumul et ses éliminations par match à objectif mesuré. `order`
// : les matchs à objectif du scope, dans l'ordre d'affichage. Nil quand aucun match n'a ses éliminations
// mesurées : il n'y a rien à dire (la carte garde son état vide).
func buildObjectiveKills(
	mainXUID string, squad []domain.SessionUsageSquadPlayer, order []domain.SquadFormesMatch, rows []ObjectiveColumnRow,
) []domain.SquadFormesObjectiveKills {
	xuids := make([]string, 0, len(squad)+1)
	for _, p := range squad {
		xuids = append(xuids, p.XUID)
	}
	if len(xuids) == 0 && mainXUID != "" {
		xuids = append(xuids, mainXUID)
	}
	type key struct{ match, xuid string }
	byRow := make(map[key]ObjectiveColumnRow, len(rows))
	for _, r := range rows {
		byRow[key{r.MatchID, r.XUID}] = r
	}

	var out []domain.SquadFormesObjectiveKills
	anyMeasured := false
	for _, xuid := range xuids {
		entry := domain.SquadFormesObjectiveKills{XUID: xuid, Matches: []domain.SquadFormesObjectiveKillsMatch{}}
		played := false
		for _, m := range order {
			r, ok := byRow[key{m.MatchID, xuid}]
			if !ok {
				continue
			}
			played = true
			narrative.AddObjectiveValues(&entry.Totals, r.Values)
			if !narrative.ObjectiveFamilyMeasuresKills(r.Family) {
				continue
			}
			k := narrative.ObjectiveKillsOf(r.Values)
			entry.MeasuredMatches++
			entry.Kills += k
			entry.Matches = append(entry.Matches, domain.SquadFormesObjectiveKillsMatch{MatchID: m.MatchID, Kills: k})
		}
		if !played {
			continue
		}
		if entry.MeasuredMatches > 0 {
			anyMeasured = true
			v := math.Round(float64(entry.Kills)/float64(entry.MeasuredMatches)*100) / 100
			entry.PerMatch = &v
		}
		out = append(out, entry)
	}
	if !anyMeasured {
		return nil
	}
	return out
}
