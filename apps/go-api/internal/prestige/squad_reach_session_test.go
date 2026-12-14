package prestige

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// squadTestDay : le jour i après une date fixe (un match par jour = une session par match).
func squadTestDay(i int) time.Time {
	return time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC).AddDate(0, 0, i)
}

// squadSessionMatches fabrique des sessions de `perSession` matchs (espacés de 10 min) un jour sur deux,
// dont les `hits` plus récentes cumulent `hitValue` par match et par membre, les autres `missValue`.
func squadSessionMatches(sessions, perSession, hits int, hitValue, missValue float64) []SquadMatchMetric {
	var out []SquadMatchMetric
	for s := sessions - 1; s >= 0; s-- { // du plus récent au plus ancien, comme la lecture
		v := missValue
		if sessions-1-s < hits {
			v = hitValue
		}
		for k := perSession - 1; k >= 0; k-- {
			out = append(out, SquadMatchMetric{
				MatchID:   fmt.Sprintf("s%d-m%d", s, k),
				StartTime: squadTestDay(2 * s).Add(time.Duration(k) * 10 * time.Minute),
				Xuids:     []string{xA, xB},
				Values:    map[string]float64{xA: v, xB: v},
			})
		}
	}
	return out
}

func squadCumulativeFixture(matches []SquadMatchMetric, tpl Template) *service {
	svc, scRepo, _, tplRepo, prov := squadEvalFixture()
	scRepo.listBySquad = nil
	tplRepo.templates = []Template{tpl}
	prov.matches = matches
	return svc
}

func TestSquadSessions_UseProjectSessionSplit(t *testing.T) {
	// Deux matchs à 100 min d'écart restent dans la session (écart <= 120 min), le troisième à 130 min
	// ouvre la suivante : le découpage est celui de analysis.ComputeSessions.
	t0 := squadTestDay(0)
	got := squadSessions([]SquadMatchMetric{
		{MatchID: "c", StartTime: t0.Add(230 * time.Minute), Values: map[string]float64{xA: 1}},
		{MatchID: "b", StartTime: t0.Add(100 * time.Minute), Values: map[string]float64{xA: 2}},
		{MatchID: "a", StartTime: t0, Values: map[string]float64{xA: 4}},
	}, false)
	if len(got) != 2 || got[0].matches != 2 || got[0].sums[xA] != 6 || got[1].matches != 1 || got[1].sums[xA] != 1 {
		t.Fatalf("sessions = %+v, want [2 matchs cumul 6, 1 match cumul 1]", got)
	}
}

func TestSquadProposals_CumulativeJudgedPerSession(t *testing.T) {
	tpl := Template{ID: "t-kills", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 30,
		WindowType: WindowSession, WindowValue: "3"}
	// 3 matchs par session ; cible 30 sur 3 sessions = 10 par session ; une session qui atteint
	// 12 par match (36 cumulés) est un coup au but, 2 par match (6) non.
	cases := []struct {
		name string
		hits int
		want int
	}{
		{"deux coups au but : hors de portée", 2, 0},
		{"cinq coups au but sur vingt sessions", 5, 1},
		{"douze coups au but : borne haute", 12, 1},
		{"treize coups au but : trop facile", 13, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := squadCumulativeFixture(squadSessionMatches(20, 3, tc.hits, 12, 2), tpl)
			got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
			if err != nil || len(got) != tc.want {
				t.Fatalf("got=%+v err=%v, want %d", got, err, tc.want)
			}
			if tc.want == 1 {
				r := got[0].Reach
				if r.Hits != tc.hits || r.Of != 20 || r.Unit != ReachPerSession {
					t.Errorf("preuve = %+v, want %d sur 20 par session", r, tc.hits)
				}
			}
		})
	}
}

func TestSquadProposals_CumulativeTargetIsSplitOverSessions(t *testing.T) {
	// Cumul par session : 3 matchs x 12 = 36, atteint par 5 sessions sur 20. Une cible de 108 tenue en une
	// seule session (fenêtre inconnue) est hors de portée ; la même cible sur 3 sessions fait 36 par session.
	matches := squadSessionMatches(20, 3, 5, 12, 2)
	ctx := context.Background()
	one := squadCumulativeFixture(matches, Template{ID: "t", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 108})
	if got, err := one.SquadProposals(ctx, "sq1", "alice"); err != nil || len(got) != 0 {
		t.Fatalf("cible de 108 en une session : got=%+v err=%v, want aucune proposition", got, err)
	}
	three := squadCumulativeFixture(matches, Template{ID: "t", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 108,
		WindowType: WindowSession, WindowValue: "3"})
	got, err := three.SquadProposals(ctx, "sq1", "alice")
	if err != nil || len(got) != 1 || got[0].Reach.Hits != 5 || got[0].Reach.Of != 20 {
		t.Fatalf("cible de 108 sur 3 sessions : got=%+v err=%v, want 5 sur 20", got, err)
	}
}

func TestSquadProposals_CumulativeRollingDaysUsesSquadRhythm(t *testing.T) {
	// 20 sessions sur 40 jours = une session tous les 2 jours ; fenêtre de 10 jours = 5 sessions ;
	// cible 50 = 10 par session.
	tpl := Template{ID: "t", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 50,
		WindowType: WindowRollingDays, WindowValue: "10"}
	matches := squadSessionMatches(20, 1, 5, 12, 2)
	sessions := squadSessions(matches, false)
	now := squadTestDay(40)
	if n := sessionsPerObjective(tpl, sessions, len(matches), now); n != 5 {
		t.Fatalf("sessions par objectif = %d, want 5", n)
	}
	if r := squadSessionReach([]string{xA, xB}, matches, tpl, now); r.Hits != 5 || r.Of != 20 {
		t.Errorf("preuve = %+v, want 5 sur 20", r)
	}
	// Escouade rare : une seule session sur la durée, plancher à 1.
	if n := sessionsPerObjective(tpl, sessions[:1], 1, squadTestDay(400)); n != 1 {
		t.Errorf("rythme très lent : %d, want 1 (plancher)", n)
	}
}

func TestSquadProposals_CumulativeLastNMatchesUsesMatchesPerSession(t *testing.T) {
	tpl := Template{ID: "t", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 60,
		WindowType: WindowLastNMatches, WindowValue: "12"}
	matches := squadSessionMatches(10, 3, 5, 12, 2) // 3 matchs par session : 12 matchs = 4 sessions
	if n := sessionsPerObjective(tpl, squadSessions(matches, false), len(matches), squadTestDay(30)); n != 4 {
		t.Errorf("sessions par objectif = %d, want 4", n)
	}
}

func TestSquadProposals_NonCumulativeStaysPerMatch(t *testing.T) {
	svc := squadCumulativeFixture(nil, Template{ID: "t-th", Metric: "kills", EvalType: EvalThreshold, NormalTarget: 10})
	// Trois matchs d'une même session : par match, trois coups au but ; par session, un seul.
	svc.deps.SquadMatches.(*fakeSquadMatchProvider).matches = squadSessionMatches(1, 3, 1, 12, 2)
	members, _ := svc.deps.Squads.ListMembers(context.Background(), "sq1")
	tplTh := Template{ID: "t-th", Metric: "kills", EvalType: EvalThreshold, NormalTarget: 10}
	common := svc.readCommonMatches(context.Background(), members, []Template{tplTh})
	r, ok := svc.squadReachable(context.Background(), members, tplTh, common[reachLimit(tplTh)][tplTh.Metric])
	if r.Unit != ReachPerMatch || r.Hits != 3 || r.Of != 3 || ok {
		t.Fatalf("preuve = %+v ok=%v, want 3 sur 3 par match (trop facile, écartée)", r, ok)
	}
}
