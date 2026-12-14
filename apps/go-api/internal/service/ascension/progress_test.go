package ascension

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

type fakeProgressFocus struct {
	f   *port.ProgressFocus
	err error
}

func (s fakeProgressFocus) Focus(context.Context, string, string, time.Time) (*port.ProgressFocus, error) {
	return s.f, s.err
}

type fakeProgressObjectives struct {
	o   port.ProgressObjectives
	err error
}

func (s fakeProgressObjectives) Objectives(context.Context, string, string) (port.ProgressObjectives, error) {
	return s.o, s.err
}

type fakeProgressProposals struct {
	p   []domain.AscensionProposal
	err error
}

func (s fakeProgressProposals) Proposals(context.Context, string, string) ([]domain.AscensionProposal, error) {
	return s.p, s.err
}

var progressNow = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func fptr(v float64) *float64 { return &v }

func TestProgress_Complet(t *testing.T) {
	expires := progressNow.Add(5 * 24 * time.Hour)
	svc := NewProgressService(ProgressDeps{
		Focus: fakeProgressFocus{f: &port.ProgressFocus{
			ID: "k1", Status: "paused", Axis: "survival", StartedAt: progressNow.AddDate(0, 0, -10),
			Start: fptr(48), Current: fptr(55), Series: []float64{50, 52, 55},
		}},
		Objectives: fakeProgressObjectives{o: port.ProgressObjectives{
			Active: []port.ProgressObjective{
				{ID: "c0", Label: "Libre", Source: "user", Tier: "normal", Points: 60, Value: 0, Target: 3, CreatedAt: progressNow.AddDate(0, 0, -1)},
				{ID: "c1", Label: "1,4 par match", Source: "coach", Tier: "heroic", Points: 150, Value: 1.1, Target: 1.4, Dimension: "survival",
					CreatedAt: progressNow.Add(-5 * 24 * time.Hour), ExpiresAt: &expires},
			},
			Arc: &port.ProgressArc{Label: "Survivant", Steps: []port.ProgressArcStep{
				{Label: "A", Status: port.ProgressStepCompleted},
				{Label: "B", Status: port.ProgressStepActive, Value: 6, Target: 10},
				{Label: "C", Status: port.ProgressStepDraft},
				{Label: "D", Status: port.ProgressStepExpired},
			}},
		}},
		Proposals: fakeProgressProposals{p: []domain.AscensionProposal{{ID: "p1", Label: "L", Why: "W", Tier: "heroic", Points: 150,
			Measure: &domain.AscensionLabeled{Key: "accuracy", Label: "Précision"}, Reach: &domain.AscensionReach{Hits: 6, Of: 20}}}},
	})
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, err := svc.Progress(ctx, "jgtm", "halo_infinite", progressNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.Focus == nil || got.Focus.ID != "k1" || got.Focus.Status != "paused" || got.Focus.Axis.Key != "survival" || got.Focus.Axis.Label != "Survie" || got.Focus.Target == nil ||
		got.Focus.Target.Label != "1,4 par match" || got.Focus.Target.Value != 1.1 || got.Focus.Target.Target != 1.4 || got.Focus.Target.Direction != "at_least" {
		t.Fatalf("cap: %+v", got.Focus)
	}
	if len(got.Focus.Series) != 3 || *got.Focus.Start != 48 || *got.Focus.Current != 55 {
		t.Errorf("cap valeurs: %+v", got.Focus)
	}
	if len(got.Objectives) != 2 || got.Objectives[0].Pace.State != domain.PaceNotStarted || got.Objectives[1].Pace.State != domain.PaceOnTrack {
		t.Fatalf("objectifs: %+v", got.Objectives)
	}
	if got.Objectives[1].Pace.Label == "" || got.Objectives[1].Points != 150 || got.Objectives[1].Source != "coach" {
		t.Errorf("objectif coach: %+v", got.Objectives[1])
	}
	if got.Arc == nil || got.Arc.Label != "Survivant" || len(got.Arc.Steps) != 4 {
		t.Fatalf("arc: %+v", got.Arc)
	}
	want := []struct {
		s string
		p float64
	}{{domain.ArcStepDone, 1}, {domain.ArcStepCurrent, 0.6}, {domain.ArcStepUpcoming, 0}, {domain.ArcStepMissed, 0}}
	for i, w := range want {
		if got.Arc.Steps[i].Status != w.s || got.Arc.Steps[i].Progress != w.p {
			t.Errorf("étape %d: %+v", i, got.Arc.Steps[i])
		}
	}
	if len(got.Proposals) != 1 || got.Proposals[0].Why != "W" {
		t.Errorf("propositions: %+v", got.Proposals)
	}
}

func TestProgress_Vide(t *testing.T) {
	svc := NewProgressService(ProgressDeps{Focus: fakeProgressFocus{}, Objectives: fakeProgressObjectives{}, Proposals: fakeProgressProposals{}})
	got, err := svc.Progress(context.Background(), "jgtm", "halo_infinite", progressNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.Focus != nil || got.Arc != nil || got.Objectives == nil || len(got.Objectives) != 0 || got.Proposals == nil || len(got.Proposals) != 0 {
		t.Fatalf("réponse vide attendue avec listes non nulles: %+v", got)
	}
	// Sans aucune source.
	if got, err := NewProgressService(ProgressDeps{}).Progress(context.Background(), "x", "t", progressNow); err != nil || got.Objectives == nil {
		t.Fatalf("sans source: %+v %v", got, err)
	}
}

func TestProgress_SourceEnEchecRetireSonBloc(t *testing.T) {
	svc := NewProgressService(ProgressDeps{
		Focus:      fakeProgressFocus{err: errors.New("boom")},
		Objectives: fakeProgressObjectives{err: errors.New("boom")},
		Proposals:  fakeProgressProposals{p: []domain.AscensionProposal{{ID: "p1"}}},
	})
	got, err := svc.Progress(context.Background(), "jgtm", "halo_infinite", progressNow)
	if err != nil || got.Focus != nil || len(got.Objectives) != 0 || len(got.Proposals) != 1 {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestProgress_JoueurIntrouvable(t *testing.T) {
	nf := &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: errors.New("nope")}
	svc := NewProgressService(ProgressDeps{Objectives: fakeProgressObjectives{err: nf}})
	if _, err := svc.Progress(context.Background(), "x", "t", progressNow); !isPlayerNotFound(err) {
		t.Fatalf("err: %v", err)
	}
}

func TestPaceState(t *testing.T) {
	exp := progressNow.Add(5 * 24 * time.Hour)
	created := progressNow.Add(-5 * 24 * time.Hour) // mi-parcours
	cases := []struct {
		name string
		o    port.ProgressObjective
		want string
	}{
		{"atteint", port.ProgressObjective{Value: 3, Target: 3}, domain.PaceReached},
		{"pas commencé", port.ProgressObjective{Value: 0, Target: 3, ExpiresAt: &exp, CreatedAt: created}, domain.PaceNotStarted},
		{"sans échéance", port.ProgressObjective{Value: 1, Target: 3}, domain.PaceOpen},
		{"dans les temps", port.ProgressObjective{Value: 2, Target: 4, ExpiresAt: &exp, CreatedAt: created}, domain.PaceOnTrack},
		{"en retard", port.ProgressObjective{Value: 1, Target: 4, ExpiresAt: &exp, CreatedAt: created}, domain.PaceBehind},
	}
	for _, c := range cases {
		if got := paceState(c.o, progressNow); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

// Le cap porte les mêmes clés et les mêmes libellés que le Profil, dans la langue de la requête.
func TestFocusAxisLabelsAreTheProfileDimensions(t *testing.T) {
	labels := map[string][2]string{
		"shooting": {"Tir", "Shooting"}, "survival": {"Survie", "Survival"}, "duels": {"Duels", "Duels"},
		"teamplay": {"Jeu d'équipe", "Teamplay"}, "objective": {"Objectif", "Objective"}, "resources": {"Ressources", "Resources"},
	}
	for _, d := range playerdims.AllDimensions() {
		want, ok := labels[string(d)]
		if !ok {
			t.Fatalf("dimension %s absente du test", d)
		}
		for i, loc := range []i18n.Locale{"fr", "en"} {
			if got := i18n.Msg(loc, "ascension.dim."+string(d), nil); got != want[i] {
				t.Errorf("%s/%s : %q, attendu %q", d, loc, got, want[i])
			}
			got := progressFocus(&port.ProgressFocus{Axis: string(d)}, nil, loc)
			if got.Axis.Key != string(d) || got.Axis.Label != want[i] {
				t.Errorf("cap %s/%s : %+v", d, loc, got.Axis)
			}
		}
	}
}

func focusTargetOf(active []port.ProgressObjective) *domain.AscensionFocusTarget {
	return progressFocus(&port.ProgressFocus{Axis: "duels"}, active, i18n.Locale("fr")).Target
}

// La cible du cap est l'objectif en cours du coach qui porte sur sa dimension ; sans lui, elle est absente.
func TestFocusTarget_CoachObjectiveOnTheCapDimension(t *testing.T) {
	older := progressNow.AddDate(0, 0, -6)
	newer := progressNow.AddDate(0, 0, -2)
	got := focusTargetOf([]port.ProgressObjective{
		{ID: "a", Label: "ancien", Source: "coach", Dimension: "duels", Value: 1, Target: 3, CreatedAt: older},
		{ID: "b", Label: "récent", Source: "coach", Dimension: "duels", Value: 2, Target: 5, CreatedAt: newer},
		{ID: "c", Label: "autre dimension", Source: "coach", Dimension: "survival", Value: 9, Target: 9, CreatedAt: progressNow},
		{ID: "d", Label: "libre", Source: "user", Dimension: "duels", Value: 9, Target: 9, CreatedAt: progressNow},
		{ID: "e", Label: "sans dimension", Source: "coach", Value: 9, Target: 9, CreatedAt: progressNow},
	})
	if got == nil || got.Label != "récent" || got.Value != 2 || got.Target != 5 {
		t.Fatalf("cible = %+v, attendu l'objectif coach le plus récent sur les duels", got)
	}
}

func TestFocusTarget_AbsentWithoutMatchingObjective(t *testing.T) {
	if got := focusTargetOf(nil); got != nil {
		t.Errorf("sans objectif : %+v", got)
	}
	other := []port.ProgressObjective{
		{ID: "c", Source: "coach", Dimension: "survival", Value: 1, Target: 2},
		{ID: "d", Source: "user", Dimension: "duels", Value: 1, Target: 2},
	}
	if got := focusTargetOf(other); got != nil {
		t.Errorf("objectifs hors dimension ou hors coach : %+v", got)
	}
}

func TestFocusTarget_DirectionAtMost(t *testing.T) {
	got := focusTargetOf([]port.ProgressObjective{{ID: "a", Source: "coach", Dimension: "duels", Value: 8, Target: 6, Direction: prestige.DirectionAtMost}})
	if got == nil || got.Direction != "at_most" {
		t.Errorf("cible = %+v, attendu le sens at_most", got)
	}
	got = focusTargetOf([]port.ProgressObjective{{ID: "a", Source: "coach", Dimension: "duels", Value: 8, Target: 6}})
	if got == nil || got.Direction != "at_least" {
		t.Errorf("sans sens posé : %+v, attendu at_least", got)
	}
}
