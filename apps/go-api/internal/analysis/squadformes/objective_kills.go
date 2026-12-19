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
// feuille sur au moins un match du scope, son cumul et ses éliminations par match à objectif mesuré. `order` :
// les matchs du scope, dans l'ordre d'affichage (tous, y compris ceux dont les valeurs sont nulles : un zéro
// mesuré est une mesure). Un match est mesuré quand l'une des cinq colonnes est renseignée
// ([ObjectiveColumnRow.KillsMeasured]). Nil quand aucun match n'a ses éliminations mesurées : il n'y a rien à
// dire (la carte garde son état vide). notPlayed (nil : aucun) écarte la ligne d'un joueur inscrit à un match
// sans y avoir joué : ce match n'est ni mesuré ni cumulé pour lui.
func buildObjectiveKills(
	mainXUID string, squad []domain.SessionUsageSquadPlayer, order []MatchMeta, rows []ObjectiveColumnRow,
	notPlayed func(matchID, xuid string) bool,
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
			if !ok || (notPlayed != nil && notPlayed(m.MatchID, xuid)) {
				continue
			}
			played = true
			narrative.AddObjectiveValues(&entry.Totals, r.Values)
			if !r.KillsMeasured {
				continue
			}
			k := narrative.ObjectiveKillsOf(r.Values)
			entry.MeasuredMatches++
			entry.Kills += k
			entry.Matches = append(entry.Matches, domain.SquadFormesObjectiveKillsMatch{
				MatchID: m.MatchID, Kills: k, StartTime: m.StartTime, ModeLabel: m.ModeLabel,
			})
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
