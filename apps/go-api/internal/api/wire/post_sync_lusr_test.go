package wire

import (
	"context"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/progression/coach"
)

// alertTypes rend les types d'alerte du coach pour une note LUSR et une tendance données.
func alertTypes(lusr *coachLUSRInput) []coach.AlertType {
	deps := ProgressionDeps{CoachGenerator: coach.NewGenerator()}
	alerts := generateCoachAlerts(context.Background(), deps, "xuid", "halo_infinite",
		time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC), &ProgressionResult{}, comebackContext{}, lusr, nil)
	types := make([]coach.AlertType, 0, len(alerts))
	for _, a := range alerts {
		types = append(types, a.Type)
	}
	return types
}

// Les signaux de note transmis au coach après une synchronisation : le palier proche (à moins de dix points)
// et la tendance, dans les deux sens, quand elle repose sur au moins la fenêtre d'observation du coach.
func TestGenerateCoachAlerts_SignauxDeLaNoteLUSR(t *testing.T) {
	near := coach.LUSRSnapshot{Mu: 1525, NextTierName: "Gold V", NextTierMu: 1533.3333333333333}
	far := coach.LUSRSnapshot{Mu: 1510, NextTierName: "Gold V", NextTierMu: 1533.3333333333333}
	down := coach.LOWESSTrend{Component: "mu", Slope: -230, Window: coach.LOWESSObservationWindow}
	up := coach.LOWESSTrend{Component: "mu", Slope: 30, Window: coach.LOWESSObservationWindow}
	short := coach.LOWESSTrend{Component: "mu", Slope: -230, Window: coach.LOWESSObservationWindow - 1}

	cases := []struct {
		name string
		lusr *coachLUSRInput
		want []coach.AlertType
	}{
		{"note non lue", nil, nil},
		{"palier proche", &coachLUSRInput{snapshot: near}, []coach.AlertType{coach.AlertTypeLUSRTierApproach}},
		{"palier lointain", &coachLUSRInput{snapshot: far}, nil},
		{"hausse soutenue", &coachLUSRInput{snapshot: far, trends: []coach.LOWESSTrend{up}}, []coach.AlertType{coach.AlertTypeLOWESSPositive}},
		{"baisse soutenue", &coachLUSRInput{snapshot: far, trends: []coach.LOWESSTrend{down}}, []coach.AlertType{coach.AlertTypeLOWESSSoftNegative}},
		{"tendance sur trop peu de points", &coachLUSRInput{snapshot: far, trends: []coach.LOWESSTrend{short}}, nil},
		{"palier proche et baisse", &coachLUSRInput{snapshot: near, trends: []coach.LOWESSTrend{down}},
			[]coach.AlertType{coach.AlertTypeLUSRTierApproach, coach.AlertTypeLOWESSSoftNegative}},
	}
	for _, c := range cases {
		if got := alertTypes(c.lusr); !slices.Equal(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
			t.Errorf("%s : alertes %v, attendu %v", c.name, got, c.want)
		}
	}
}
