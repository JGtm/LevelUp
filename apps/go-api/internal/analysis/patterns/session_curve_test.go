package patterns

import (
	"testing"
	"time"
)

func curveRow(session string, at time.Time, fda float64) MatchRow {
	return MatchRow{SessionID: session, PlayedAt: at, KDA: fda}
}

func TestSessionCurve_MoyenneParRangEtArretAuRangRare(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	var rows []MatchRow
	// Trois sessions de 3 matchs et une de 4 : le rang 4 n'est atteint que par une session.
	for s, base := range []float64{10, 4, 1} {
		day := t0.AddDate(0, 0, s)
		for i := 0; i < 3; i++ {
			rows = append(rows, curveRow(string(rune('a'+s)), day.Add(time.Duration(i)*10*time.Minute), base-float64(i)))
		}
	}
	for i := 0; i < 4; i++ {
		rows = append(rows, curveRow("d", t0.AddDate(0, 0, 5).Add(time.Duration(i)*10*time.Minute), 0))
	}
	// Ordre d'arrivée inversé : la courbe ne doit pas dépendre de l'ordre des lignes.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}

	got := SessionCurve(rows)
	if len(got) != 3 {
		t.Fatalf("points = %d, attendu 3 (le rang 4 n'a qu'une session)", len(got))
	}
	// Rang 1 : (10 + 4 + 1 + 0) / 4 ; rang 3 : (8 + 2 + -1 + 0) / 4.
	if got[0].Rank != 1 || got[0].FDA != 15.0/4 || got[0].SessionsAt != 4 {
		t.Errorf("rang 1 = %+v", got[0])
	}
	if got[2].FDA != 9.0/4 {
		t.Errorf("rang 3 = %+v", got[2])
	}
}

func TestSessionCurve_TropPeuDeSessions(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	rows := []MatchRow{curveRow("a", t0, 1), curveRow("a", t0.Add(time.Minute), 2), curveRow("b", t0.AddDate(0, 0, 1), 3)}
	if got := SessionCurve(rows); len(got) != 0 {
		t.Fatalf("deux sessions : aucune courbe attendue, reçu %+v", got)
	}
}
