package analysis

import (
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

func mesure(t time.Time, kills int) ObjectiveKillsMatch {
	return ObjectiveKillsMatch{StartTime: t, Kills: domain.ObjectiveMatchKills{Kills: kills, Measured: true}}
}

func sansObjectif(t time.Time) ObjectiveKillsMatch { return ObjectiveKillsMatch{StartTime: t} }

func TestObjectiveKillsPerPeriod_MoyenneParMatchAObjectif(t *testing.T) {
	oct := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	nov := time.Date(2026, 11, 3, 20, 0, 0, 0, time.UTC)
	res := ObjectiveKillsPerPeriod([]ObjectiveKillsMatch{
		mesure(oct, 4), mesure(oct.Add(time.Hour), 5), sansObjectif(oct.Add(2 * time.Hour)),
		mesure(nov, 3),
	}, PeriodWeekMaxDays+1)

	if res == nil || res.Granularity != PeriodMonth {
		t.Fatalf("série = %+v, want la granularité mois (périmètre de plus de 120 jours)", res)
	}
	got := res.Points
	if len(got) != 2 || got[0].StartDate != "2026-10-01" || got[1].StartDate != "2026-11-01" {
		t.Fatalf("points = %+v, want octobre puis novembre", got)
	}
	o := got[0]
	if o.Matches != 3 || o.MeasuredMatches != 2 || o.Kills != 9 || o.PerMatch == nil || *o.PerMatch != 4.5 {
		t.Errorf("octobre = %+v, want 3 matchs dont 2 à objectif, 9 éliminations, 4,5 par match (le match sans objectif hors dénominateur)", o)
	}
	if n := got[1]; n.PerMatch == nil || *n.PerMatch != 3 || n.Matches != 1 {
		t.Errorf("novembre = %+v, want 3 par match", n)
	}
}

func TestObjectiveKillsPerPeriod_UnZeroMesureEstUneMesure(t *testing.T) {
	at := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	res := ObjectiveKillsPerPeriod([]ObjectiveKillsMatch{mesure(at, 0), mesure(at.Add(time.Hour), 3)}, 121)
	if res == nil || len(res.Points) != 1 || res.Points[0].PerMatch == nil || *res.Points[0].PerMatch != 1.5 {
		t.Errorf("série = %+v, want 1,5 (deux matchs mesurés dont un à zéro)", res)
	}
}

func TestObjectiveKillsPerPeriod_PeriodeSansMatchAObjectifGardeSonPointSansMoyenne(t *testing.T) {
	oct := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	nov := time.Date(2026, 11, 3, 20, 0, 0, 0, time.UTC)
	res := ObjectiveKillsPerPeriod([]ObjectiveKillsMatch{mesure(oct, 2), sansObjectif(nov)}, 121)
	if res == nil || len(res.Points) != 2 {
		t.Fatalf("série = %+v, want 2 périodes", res)
	}
	if v := res.Points[1]; v.PerMatch != nil || v.Matches != 1 || v.MeasuredMatches != 0 {
		t.Errorf("novembre = %+v, want un point sans moyenne (la courbe s'interrompt, jamais un zéro)", v)
	}
}

func TestObjectiveKillsPerPeriod_AucunMatchMesureRendNil(t *testing.T) {
	at := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	if got := ObjectiveKillsPerPeriod([]ObjectiveKillsMatch{sansObjectif(at)}, 1); got != nil {
		t.Errorf("série = %+v, want nil (aucune série à tracer)", got)
	}
	if got := ObjectiveKillsPerPeriod(nil, 1); got != nil {
		t.Errorf("série = %+v, want nil", got)
	}
}

func TestObjectiveKillsPerPeriod_ArrondiADeuxDecimales(t *testing.T) {
	at := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	res := ObjectiveKillsPerPeriod([]ObjectiveKillsMatch{mesure(at, 1), mesure(at, 0), mesure(at, 0)}, 1)
	if res == nil || res.Granularity != PeriodDay || res.Points[0].PerMatch == nil || *res.Points[0].PerMatch != 0.33 {
		t.Errorf("série = %+v, want 0,33 par match, granularité jour", res)
	}
}
