package patterns

import "sort"

// Bornes de la courbe de session : un rang n'est servi que si assez de sessions l'atteignent, et la courbe
// s'arrête au rang maximal, au-delà duquel les sessions sont trop rares pour une moyenne.
const (
	MinSessionsForCurvePoint = 3
	MaxSessionCurveRank      = 12
)

// SessionCurvePoint est le FDA net moyen des matchs joués au rang `Rank` d'une session (1 = premier match).
type SessionCurvePoint struct {
	Rank       int
	FDA        float64
	SessionsAt int
}

// SessionCurve moyenne le FDA net par rang de match dans la session, sur toutes les sessions des lignes.
// Les sessions suivent groupBySessions (identifiant de session, sinon proximité de 30 minutes) ; les
// lignes peuvent arriver dans n'importe quel ordre. Un rang atteint par moins de MinSessionsForCurvePoint
// sessions n'est pas rendu, ni les suivants (la courbe s'arrête au premier rang trop rare).
func SessionCurve(rows []MatchRow) []SessionCurvePoint {
	sorted := append([]MatchRow(nil), rows...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].PlayedAt.Before(sorted[j].PlayedAt) })
	sessions := groupBySessions(sorted, DefaultPatternConfig())
	var out []SessionCurvePoint
	for rank := 1; rank <= MaxSessionCurveRank; rank++ {
		sum, n := 0.0, 0
		for _, s := range sessions {
			if len(s) >= rank {
				sum += s[rank-1].KDA
				n++
			}
		}
		if n < MinSessionsForCurvePoint {
			break
		}
		out = append(out, SessionCurvePoint{Rank: rank, FDA: sum / float64(n), SessionsAt: n})
	}
	return out
}
