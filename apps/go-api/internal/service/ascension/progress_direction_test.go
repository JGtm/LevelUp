package ascension

import (
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

// Un objectif « au plus » est jugé dans son sens : sous la cible = atteint, au-dessus = avancement cible / valeur.
func TestPaceState_AuPlus(t *testing.T) {
	exp := progressNow.Add(5 * 24 * time.Hour)
	created := progressNow.Add(-5 * 24 * time.Hour) // mi-parcours
	dir := prestige.DirectionAtMost
	cases := []struct {
		name string
		o    port.ProgressObjective
		want string
	}{
		{"sous la cible", port.ProgressObjective{Value: 9, Target: 10, Direction: dir}, domain.PaceReached},
		{"pas mesuré", port.ProgressObjective{Value: 0, Target: 10, Direction: dir, ExpiresAt: &exp, CreatedAt: created}, domain.PaceNotStarted},
		{"sans échéance", port.ProgressObjective{Value: 14, Target: 10, Direction: dir}, domain.PaceOpen},
		{"dans les temps", port.ProgressObjective{Value: 12, Target: 10, Direction: dir, ExpiresAt: &exp, CreatedAt: created}, domain.PaceOnTrack},
		{"en retard", port.ProgressObjective{Value: 40, Target: 10, Direction: dir, ExpiresAt: &exp, CreatedAt: created}, domain.PaceBehind},
	}
	for _, c := range cases {
		if got := paceState(c.o, progressNow); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestProgress_AuPlus_SertLeSensEtLAvancementDeLArc(t *testing.T) {
	svc := NewProgressService(ProgressDeps{
		Objectives: fakeProgressObjectives{o: port.ProgressObjectives{
			Active: []port.ProgressObjective{{ID: "c", Label: "Distance", Value: 16, Target: 8, Direction: prestige.DirectionAtMost,
				CreatedAt: progressNow.AddDate(0, 0, -1)}},
			Arc: &port.ProgressArc{Label: "Arc", Steps: []port.ProgressArcStep{
				{Label: "A", Status: port.ProgressStepActive, Value: 16, Target: 8, Direction: prestige.DirectionAtMost},
			}},
		}},
	})
	out, err := svc.Progress(t.Context(), "jgtm", "halo_infinite", progressNow)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.Objectives[0].Direction; got != "at_most" {
		t.Errorf("sens servi %q, attendu at_most", got)
	}
	if got := out.Arc.Steps[0].Progress; got != 0.5 {
		t.Errorf("avancement de l'étape %v, attendu 0.5 (cible 8 sur valeur 16)", got)
	}
}

func TestJourneyReachedDetail_AuPlus(t *testing.T) {
	o := port.JourneyObjective{Target: 8.5, Direction: prestige.DirectionAtMost}
	if got := journeyReachedDetail(o, i18n.Locale("fr")); got != "Cible atteinte : sous 8,5" {
		t.Errorf("fr : %q", got)
	}
	if got := journeyReachedDetail(o, i18n.Locale("en")); got != "Target reached: under 8.5" {
		t.Errorf("en : %q", got)
	}
}

// Le rang de chaque étape de l'arc est servi : le web s'en sert pour donner à une étape ajoutée le plus grand rang + 1.
func TestProgressArc_ServiLeRangDesEtapes(t *testing.T) {
	arc := progressArc(&port.ProgressArc{ID: "a", Steps: []port.ProgressArcStep{
		{Label: "A", Position: 1, Status: port.ProgressStepCompleted}, {Label: "B", Position: 3, Status: port.ProgressStepActive, Target: 1},
	}})
	if len(arc.Steps) != 2 || arc.Steps[0].Position != 1 || arc.Steps[1].Position != 3 {
		t.Errorf("rangs servis = %+v, attendu 1 et 3", arc.Steps)
	}
}
