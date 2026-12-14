package ascension

import (
	"levelup/go-api/internal/analysis/playerdims"
	"math"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

func hoursAgo(n int, step time.Duration, from time.Duration) []time.Time {
	out := make([]time.Time, n)
	for i := range out {
		out[i] = testNow.Add(-from - time.Duration(i)*step)
	}
	return out
}

func historyOf(p *domain.AscensionProfile, dim string) *domain.AscensionDimensionHistory {
	for i := range p.DimensionHistory {
		if p.DimensionHistory[i].Dimension.Key == dim {
			return &p.DimensionHistory[i]
		}
	}
	return nil
}

func dimPosition(p *domain.AscensionProfile, dim string) float64 {
	for _, d := range p.Dimensions {
		if d.Key == dim && d.Position != nil {
			return *d.Position
		}
	}
	return -1
}

// Une seule tranche porte les matchs : sa valeur est celle de la dimension sur la fenêtre.
func TestProfile_HistoriqueUneTrancheEgaleLaValeurDeFenetre(t *testing.T) {
	f := &fakeDims{varied: true, times: hoursAgo(40, 8*time.Hour, time.Hour)}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	h := historyOf(got, "shooting")
	if h == nil || h.Dimension.Label != "Tir" || len(h.Points) != 1 {
		t.Fatalf("historique du tir = %+v, attendu un point", h)
	}
	want := dimPosition(got, "shooting")
	if want <= 0 || want >= 100 || math.Abs(h.Points[0].Value-want) > 1e-9 || h.Points[0].Matches != 40 {
		t.Errorf("point = %+v, attendu la valeur de fenêtre %v sur 40 matchs", h.Points[0], want)
	}
	if len(got.DimensionHistory) != len(got.Dimensions) {
		t.Errorf("une entrée par dimension : %d contre %d", len(got.DimensionHistory), len(got.Dimensions))
	}
}

// 65 matchs : trois tranches de 30 jours (30, 5 et 30 matchs) ; la tranche de 5 matchs est absente.
func TestProfile_HistoriqueTranchePauvreAbsente(t *testing.T) {
	var times []time.Time
	times = append(times, hoursAgo(30, 8*time.Hour, time.Hour)...)       // dernière tranche : 30 matchs
	times = append(times, hoursAgo(5, 24*time.Hour, 45*24*time.Hour)...) // tranche du milieu : 5 matchs
	times = append(times, hoursAgo(30, 8*time.Hour, 65*24*time.Hour)...) // première tranche : 30 matchs
	got, err := newService(&fakeDims{varied: true, times: times}).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	h := historyOf(got, "shooting")
	if h == nil || len(h.Points) != 2 {
		t.Fatalf("historique = %+v, attendu deux tranches", h)
	}
	slice := got.Window.To.Sub(got.Window.From) / 3
	for i, idx := range []int{0, 2} {
		wantFrom := got.Window.From.Add(time.Duration(idx) * slice)
		if !h.Points[i].From.Equal(wantFrom) || h.Points[i].Matches != 30 {
			t.Errorf("point %d = %+v, attendu la tranche %d de 30 matchs", i, h.Points[i], idx)
		}
	}
}

// Le nombre de tranches suit le volume : 20 matchs par tranche au moins, 2 tranches au minimum, plafond 6.
func TestProfile_HistoriqueTranchesSelonLeVolume(t *testing.T) {
	for _, c := range []struct{ matches, points int }{{45, 2}, {130, 6}, {30, 0}} {
		times := hoursAgo(c.matches, 89*24*time.Hour/time.Duration(c.matches), time.Hour)
		got, err := newService(&fakeDims{varied: true, times: times}).Profile(frCtx(), "joueur", "90d", testNow)
		if err != nil {
			t.Fatal(err)
		}
		h := historyOf(got, "shooting")
		if c.matches < playerdims.MinMatchesForProfile {
			if got.EnoughData || len(got.DimensionHistory) != 0 {
				t.Errorf("%d matchs : profil en construction attendu", c.matches)
			}
			continue
		}
		if h == nil || len(h.Points) != c.points {
			t.Errorf("%d matchs : historique %+v, attendu %d tranches", c.matches, h, c.points)
		}
	}
}

// Sous 40 matchs, le profil existe (30 suffisent) mais l'historique est vide.
func TestProfile_HistoriqueVideSous40Matchs(t *testing.T) {
	times := hoursAgo(35, 2*24*time.Hour, time.Hour)
	got, err := newService(&fakeDims{varied: true, times: times}).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	h := historyOf(got, "shooting")
	if !got.EnoughData || h == nil || len(h.Points) != 0 {
		t.Errorf("profil %v, historique %+v : attendu un profil et une liste de points vide", got.EnoughData, h)
	}
}

func TestProfile_HistoriqueSansAssezDeMatchs(t *testing.T) {
	got, err := newService(&fakeDims{n: 12}).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.DimensionHistory == nil || len(got.DimensionHistory) != 0 {
		t.Errorf("historique = %+v, attendu une liste vide", got.DimensionHistory)
	}
}
