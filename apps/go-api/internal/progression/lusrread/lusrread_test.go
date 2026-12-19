package lusrread

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/port"
)

var testNow = time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

type fakeSource struct {
	lusr       port.ProfileLUSR
	lusrErr    error
	series     []float64
	seriesErr  error
	count      int
	countErr   error
	components []port.ProfileComponentAggregate
	compErr    error
}

func (f *fakeSource) LatestLUSR(context.Context) (port.ProfileLUSR, error) { return f.lusr, f.lusrErr }
func (f *fakeSource) LUSRSeries(context.Context, time.Time, time.Time) ([]float64, error) {
	return f.series, f.seriesErr
}
func (f *fakeSource) CountWindowMatches(context.Context, string, time.Time, time.Time) (int, error) {
	return f.count, f.countErr
}
func (f *fakeSource) LUSRComponents(context.Context) ([]port.ProfileComponentAggregate, error) {
	return f.components, f.compErr
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// Les sorties attendues sont celles de l'ancien profil (Load) sur les mêmes entrées, relevées avant sa
// suppression : note, prochain sous-palier, tendance.
func TestLoadCoachInput_MemesSortiesQueLAncienProfil(t *testing.T) {
	cases := []struct {
		name       string
		lusr       port.ProfileLUSR
		series     []float64
		wantLabel  string
		wantLower  float64
		wantTrend  bool
		wantSlope  float64
		wantWindow int
	}{
		{"nominal", port.ProfileLUSR{Mu: 1510, MatchesCount: 15}, []float64{1500, 1501, 1502, 1503, 1504, 1520, 1510, 1530}, "Gold V", 1533.3333333333333, true, 30, 8},
		{"moins de dix matchs notes", port.ProfileLUSR{Mu: 1510, MatchesCount: 9}, []float64{1500, 1501, 1502, 1503}, "", 0, false, 0, 0},
		{"serie trop courte", port.ProfileLUSR{Mu: 1510, MatchesCount: 15}, []float64{1500, 1501}, "Gold V", 1533.3333333333333, false, 0, 0},
		{"note sous l'echelle", port.ProfileLUSR{Mu: -5000, MatchesCount: 15}, []float64{1, 2, 3}, "Bronze I", 1000, true, 2, 3},
		{"note au-dessus de l'echelle", port.ProfileLUSR{Mu: 99999, MatchesCount: 15}, []float64{3, 2, 1, 0}, "Bronze I", 1000, true, -3, 4},
		{"baisse", port.ProfileLUSR{Mu: 1400, MatchesCount: 40}, []float64{1600, 1580, 1560, 1540, 1500, 1450, 1400, 1390, 1380, 1370}, "Gold II", 1433.3333333333333, true, -230, 10},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			snap, trends, err := LoadCoachInput(context.Background(), &fakeSource{lusr: c.lusr, series: c.series}, 30, testNow)
			if err != nil {
				t.Fatal(err)
			}
			if snap.Mu != c.lusr.Mu || snap.NextTierName != c.wantLabel || !near(snap.NextTierMu, c.wantLower) {
				t.Errorf("snapshot = %+v, attendu mu %v, %q, %v", snap, c.lusr.Mu, c.wantLabel, c.wantLower)
			}
			if !c.wantTrend {
				if len(trends) != 0 {
					t.Errorf("tendance = %+v, attendu aucune", trends)
				}
				return
			}
			if len(trends) != 1 || trends[0].Component != "mu" || !near(trends[0].Slope, c.wantSlope) || trends[0].Window != c.wantWindow {
				t.Errorf("tendance = %+v, attendu mu %v sur %d points", trends, c.wantSlope, c.wantWindow)
			}
		})
	}
}

func TestLoadCoachInput_UneLectureEnEchecRemonte(t *testing.T) {
	boom := errors.New("lecture impossible")
	if _, _, err := LoadCoachInput(context.Background(), &fakeSource{lusrErr: boom}, 30, testNow); !errors.Is(err, boom) {
		t.Errorf("note illisible : err = %v", err)
	}
	src := &fakeSource{lusr: port.ProfileLUSR{Mu: 1510, MatchesCount: 15}, seriesErr: boom}
	if _, _, err := LoadCoachInput(context.Background(), src, 30, testNow); !errors.Is(err, boom) {
		t.Errorf("série illisible : err = %v", err)
	}
}

func ptr(v float64) *float64 { return &v }

func sampleComponents() []port.ProfileComponentAggregate {
	return []port.ProfileComponentAggregate{
		{Name: "kills_vs_expected", Avg: ptr(0.52), Top20: ptr(0.78), N: 50},
		{Name: "deaths_vs_expected", Avg: ptr(0.40), Top20: ptr(0.70), N: 50},
		{Name: "accuracy_delta", Avg: ptr(0.61), Top20: ptr(0.8), N: 50},
		{Name: "win_factor", Avg: ptr(0.30), Top20: ptr(0.6), N: 50},
		{Name: "medal_exploit", N: 0},
	}
}

// Mêmes entrées que l'ancien profil complet : composantes et ordre relevés avant sa suppression.
func TestLoadPerformance_MemesSortiesQueLAncienProfil(t *testing.T) {
	rated := port.ProfileLUSR{Mu: 1510, Sigma: 90, MatchesCount: 15}
	comps, err := LoadPerformance(context.Background(), &fakeSource{count: 30, lusr: rated, components: sampleComponents()}, "u", testNow)
	if err != nil {
		t.Fatal(err)
	}
	want := []Component{
		{"kills_vs_expected", 0.27, 0.52}, {"deaths_vs_expected", 0.24, 0.4}, {"offensive_conversion", 0.16, 0},
		{"accuracy_delta", 0.1, 0.61}, {"damage_efficiency", 0.1, 0}, {"defensive_resistance", 0.06, 0},
		{"win_factor", 0.05, 0.3}, {"medal_exploit", 0.04, 0},
	}
	if !slices.Equal(comps, want) {
		t.Errorf("composantes = %+v, attendu %+v", comps, want)
	}

	// Aucune composante mesurée : les huit valent 0.
	empty, err := LoadPerformance(context.Background(), &fakeSource{count: 60, lusr: rated}, "u", testNow)
	if err != nil || len(empty) != 8 {
		t.Fatalf("sans mesure : %d composantes, err %v", len(empty), err)
	}
}

func TestLoadPerformance_NonLisible(t *testing.T) {
	rated := port.ProfileLUSR{Mu: 1510, Sigma: 90, MatchesCount: 15}
	cases := map[string]*fakeSource{
		"29 matchs dans la fenetre": {count: 29, lusr: rated, components: sampleComponents()},
		"9 matchs notes":            {count: 60, lusr: port.ProfileLUSR{Mu: 1510, MatchesCount: 9}, components: sampleComponents()},
		"note sous l'echelle":       {count: 60, lusr: port.ProfileLUSR{Mu: -5000, MatchesCount: 20}, components: sampleComponents()},
	}
	for name, src := range cases {
		comps, err := LoadPerformance(context.Background(), src, "u", testNow)
		if err != nil || comps != nil {
			t.Errorf("%s : (%v, %v), attendu (nil, nil)", name, comps, err)
		}
	}
	boom := errors.New("lecture impossible")
	for name, src := range map[string]*fakeSource{
		"compte illisible":      {countErr: boom, lusr: rated},
		"note illisible":        {count: 60, lusrErr: boom},
		"composantes illisible": {count: 60, lusr: rated, compErr: boom},
	} {
		if comps, err := LoadPerformance(context.Background(), src, "u", testNow); !errors.Is(err, boom) || comps != nil {
			t.Errorf("%s : (%v, %v), attendu une erreur", name, comps, err)
		}
	}
}

func TestNextSubTier(t *testing.T) {
	cases := []struct {
		name      string
		mu        float64
		wantLabel string
		wantLower float64
	}{
		{"sous-palier suivant du meme palier", 1050, "Bronze III", 1000 + 200.0/6*2},
		{"dernier sous-palier : premier du palier suivant", 1190, "Silver I", 1200},
		{"au sommet de l'echelle", 2500, "", 0},
		{"note sous l'echelle : premier sous-palier", 500, "Bronze I", 1000},
		{"note au-dessus de l'echelle : premier sous-palier", 99999, "Bronze I", 1000},
	}
	for _, c := range cases {
		label, lower := nextSubTier(c.mu)
		if label != c.wantLabel || !near(lower, c.wantLower) {
			t.Errorf("%s : nextSubTier(%v) = (%q, %v), attendu (%q, %v)", c.name, c.mu, label, lower, c.wantLabel, c.wantLower)
		}
	}
}

func TestSubTierLabel(t *testing.T) {
	cases := []struct {
		name string
		sub  int
		want string
	}{
		{"Onyx", 0, "Onyx"}, {"Onyx", -1, "Onyx"}, {"Diamond", 3, "Diamond III"},
		{"Bronze", 1, "Bronze I"}, {"Gold", 6, "Gold VI"}, {"Gold", 7, "Gold"},
	}
	for _, c := range cases {
		if got := subTierLabel(c.name, c.sub); got != c.want {
			t.Errorf("subTierLabel(%q, %d) = %q, attendu %q", c.name, c.sub, got, c.want)
		}
	}
}

func TestLusrTrend(t *testing.T) {
	if _, ok := lusrTrend([]float64{1, 2}); ok {
		t.Error("sous trois points : aucune tendance attendue")
	}
	if tr, ok := lusrTrend([]float64{1000, 1010, 1020, 1030, 1040, 1050, 1060, 1070}); !ok || tr.Slope <= 0 || tr.Window != 8 || tr.Component != "mu" {
		t.Errorf("série croissante : %+v (%v)", tr, ok)
	}
	if tr, ok := lusrTrend([]float64{1100, 1090, 1080, 1070, 1060, 1050}); !ok || tr.Slope >= 0 {
		t.Errorf("série décroissante : %+v (%v)", tr, ok)
	}
	if tr, ok := lusrTrend([]float64{1500, 1500, 1500, 1500, 1500}); !ok || math.Abs(tr.Slope) > 1e-9 {
		t.Errorf("série plate : %+v (%v)", tr, ok)
	}
	nan := math.NaN()
	if _, ok := lusrTrend([]float64{nan, nan, nan, nan}); ok {
		t.Error("série de NaN : aucune tendance attendue")
	}
}
