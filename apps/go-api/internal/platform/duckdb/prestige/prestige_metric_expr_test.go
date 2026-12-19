package prestige

import (
	"context"
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/pelletier/go-toml/v2"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/progression/coachadvisor"
)

const (
	exprXUID  = "2533274800000101"
	exprDecoy = "2533274800000102"
	exprTitle = "halo_infinite"
	exprMedal = 7
)

// exprNow : fin de la dernière période des mesures par tranches.
var exprNow = time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)

// exprSharedReader sert une base en mémoire comme base partagée.
type exprSharedReader struct{ db *sql.DB }

func (r *exprSharedReader) Get(_ context.Context) (*sql.DB, func(), error) {
	return r.db, func() {}, nil
}

// newExprReader sème quatre matchs du joueur (du plus ancien m1 au plus récent m4) et un leurre.
//
//	m1 09-01 carte M1 mode V1 classé victoire  frags 10/8 attendus, morts 5/10, assist 3
//	m2 09-02 carte M2 mode V1 classé défaite   frags 4/4,  morts 4/4
//	m3 09-03 carte M1 mode V2 classé victoire  frags 6/6,  morts 2/2
//	m4 09-04 carte M2 mode V1 hors classé défaite, frags attendus infinis, 0 mort, temps 0
func newExprReader(t *testing.T) *exprSharedReader {
	t.Helper()
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	stmts := []string{
		`CREATE TABLE match_registry (match_id VARCHAR, start_time TIMESTAMP, start_time_utc TIMESTAMPTZ,
			game_variant_id VARCHAR, map_id VARCHAR, is_ranked BOOLEAN)`,
		`CREATE TABLE match_participants (match_id VARCHAR, xuid VARCHAR, outcome INTEGER, kills INTEGER,
			deaths INTEGER, assists INTEGER, kills_expected DOUBLE, deaths_expected DOUBLE,
			damage_dealt DOUBLE, damage_taken DOUBLE, time_played_seconds DOUBLE)`,
		`CREATE TABLE v_medals_earned (match_id VARCHAR, xuid VARCHAR, medal_name_id BIGINT, count INTEGER)`,
		`INSERT INTO match_registry VALUES
			('m1', '2026-09-01 10:00:00', '2026-09-01 10:00:00+00', 'V1', 'M1', TRUE),
			('m2', '2026-09-02 10:00:00', '2026-09-02 10:00:00+00', 'V1', 'M2', TRUE),
			('m3', '2026-09-03 10:00:00', '2026-09-03 10:00:00+00', 'V2', 'M1', TRUE),
			('m4', '2026-09-04 10:00:00', '2026-09-04 10:00:00+00', 'V1', 'M2', FALSE)`,
		`INSERT INTO match_participants VALUES
			('m1', '` + exprXUID + `', 2, 10, 5, 3, 8, 10, 2000, 1145, 600),
			('m2', '` + exprXUID + `', 3, 4, 4, 0, 4, 4, 800, 916, 300),
			('m3', '` + exprXUID + `', 2, 6, 2, 0, 6, 2, 1200, 458, 600),
			('m4', '` + exprXUID + `', 3, 3, 0, 0, 'inf', 3, 600, 0, 0),
			('m1', '` + exprDecoy + `', 2, 99, 1, 9, 1, 1, 9999, 9999, 60),
			('m3', '` + exprDecoy + `', 2, 99, 1, 9, 1, 1, 9999, 9999, 60)`,
		`INSERT INTO v_medals_earned VALUES
			('m1', '` + exprXUID + `', 7, 2), ('m3', '` + exprXUID + `', 7, 1),
			('m2', '` + exprXUID + `', 8, 5), ('m1', '` + exprDecoy + `', 7, 40)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	return &exprSharedReader{db: db}
}

func exprProvider(t *testing.T) *HaloBaselineProvider {
	t.Helper()
	return NewHaloBaselineProvider(newExprReader(t), exprXUID).WithMedalIDResolver(
		func(_ context.Context, names []string) (map[string]int64, error) {
			out := map[string]int64{}
			for _, n := range names {
				if n == "Overkill" {
					out[n] = exprMedal
				}
			}
			return out, nil
		})
}

func sameFloats(got, want []float64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-6 {
			return false
		}
	}
	return true
}

// Le plus récent d'abord ; un match que la garde de la métrique écarte n'est pas dans la fenêtre.
func TestRecentMatches_ValeurParMatchDeChaqueMetrique(t *testing.T) {
	hp := games.EffectiveHpToKill(exprTitle)
	oc := func(kills, assists, damage float64) float64 {
		return hp * (kills + assists*analysis.FragEquivalents(0, 1)) / damage
	}
	cases := []struct {
		metric string
		want   []float64
	}{
		{"kills", []float64{3, 6, 4, 10}},
		{"FieldKills", []float64{3, 6, 4, 10}},
		{"kills_total", []float64{3, 6, 4, 10}},
		{"win_rate", []float64{0, 100, 0, 100}},
		{"FieldWinRate", []float64{0, 100, 0, 100}},
		{"ranked_wins", []float64{0, 1, 0, 1}},
		{"matches_played", []float64{1, 1, 1, 1}},
		{"kills_vs_expected", []float64{1, 1, 1.25}},
		{"deaths_vs_expected", []float64{3, 1, 1, 2}},
		{"defensive_resistance", []float64{1, 1, 1}},
		{"damage_per_min", []float64{120, 160, 200}},
		{"assists_per_kill", []float64{0, 0, 0, 0.3}},
		{"offensive_conversion", []float64{oc(3, 0, 600), oc(6, 0, 1200), oc(4, 0, 800), oc(10, 3, 2000)}},
		{"maps_played_distinct", []float64{0, 0, 1, 1}},
		{"modes_played_distinct", []float64{0, 1, 0, 1}},
		{"medal:Overkill", []float64{0, 1, 0, 2}},
	}
	p := exprProvider(t)
	for _, tc := range cases {
		got, err := p.RecentMatches(context.Background(), exprTitle, tc.metric, 20)
		if err != nil {
			t.Fatalf("%s: %v", tc.metric, err)
		}
		vals := make([]float64, len(got))
		for i, m := range got {
			vals[i] = m.MetricValue
		}
		if !sameFloats(vals, tc.want) {
			t.Errorf("%s: valeurs %v, attendu %v", tc.metric, vals, tc.want)
		}
	}
}

// Les valeurs d'un autre joueur ne passent jamais dans la mesure (leurre à 99 frags et 40 médailles).
func TestMesures_IgnorentLesAutresJoueurs(t *testing.T) {
	p := exprProvider(t)
	total, n, err := p.CumulativeSince(context.Background(), exprTitle, "kills", time.Time{})
	if err != nil || total != 23 || n != 4 {
		t.Errorf("cumul des frags = %v sur %d (err %v), attendu 23 sur 4", total, n, err)
	}
	total, _, err = p.CumulativeSince(context.Background(), exprTitle, "medal:Overkill", time.Time{})
	if err != nil || total != 3 {
		t.Errorf("cumul des médailles = %v (err %v), attendu 3", total, err)
	}
}

func TestCumulativeSince_AgregatsEtBorne(t *testing.T) {
	p := exprProvider(t)
	ctx := context.Background()
	for metric, want := range map[string]float64{"maps_played_distinct": 2, "modes_played_distinct": 2, "ranked_wins": 2} {
		got, _, err := p.CumulativeSince(ctx, exprTitle, metric, time.Time{})
		if err != nil || got != want {
			t.Errorf("%s: %v (err %v), attendu %v", metric, got, err, want)
		}
	}
	since := time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC)
	got, n, err := p.CumulativeSince(ctx, exprTitle, "modes_played_distinct", since)
	if err != nil || got != 2 || n != 2 {
		t.Errorf("modes depuis le 3 : %v sur %d (err %v), attendu 2 sur 2", got, n, err)
	}
}

// Deux tranches de deux jours finissant à exprNow : la plus récente d'abord.
func TestSliceValues(t *testing.T) {
	p := exprProvider(t)
	ctx := context.Background()
	cases := []struct {
		metric     string
		cumulative bool
		want       []float64
	}{
		{"kills", true, []float64{9, 14}},
		{"kills", false, []float64{4.5, 7}},
		{"modes_played_distinct", true, []float64{2, 1}},
		{"win_rate", false, []float64{50, 50}},
		{"medal:Overkill", true, []float64{1, 2}},
	}
	for _, tc := range cases {
		got, err := p.SliceValues(ctx, exprTitle, tc.metric, tc.cumulative, 2, 2, exprNow)
		if err != nil {
			t.Fatalf("%s: %v", tc.metric, err)
		}
		if !sameFloats(got, tc.want) {
			t.Errorf("%s (cumul %v): %v, attendu %v", tc.metric, tc.cumulative, got, tc.want)
		}
	}
	got, err := p.SliceValues(ctx, exprTitle, "kills", true, 1, 6, exprNow)
	if err != nil || !sameFloats(got, []float64{3, 6, 4, 10, 0, 0}) {
		t.Errorf("tranches d'un jour : %v (err %v), attendu [3 6 4 10 0 0]", got, err)
	}
}

// Une métrique que la table ne connaît pas, ou une médaille sans résolveur, ne sert aucun match.
func TestMetriqueNonMesurable_AucunMatch(t *testing.T) {
	ctx := context.Background()
	p := exprProvider(t)
	// Les trois métriques des modèles retirés tombent dans le même cas : un défi encore créé
	// dessus ne progresse pas, sans erreur.
	for _, metric := range []string{"metrique_inconnue", "FieldCSRValue", "FieldWavesCompleted", "FieldBossesKilled"} {
		got, err := p.RecentMatches(ctx, exprTitle, metric, 20)
		if err != nil || len(got) != 0 {
			t.Errorf("%s : %v (err %v), attendu aucun match", metric, got, err)
		}
	}
	got, err := NewHaloBaselineProvider(newExprReader(t), exprXUID).RecentMatches(ctx, exprTitle, "medal:Overkill", 20)
	if err != nil || len(got) != 0 {
		t.Errorf("médaille sans résolveur : %v (err %v), attendu aucun match", got, err)
	}
}

func TestSquadMatchMetrics_UtiliseLaMemeTable(t *testing.T) {
	sp := NewPrestigeSquadMatchProvider(newExprReader(t))
	got, err := sp.SquadMatchMetrics(context.Background(), []string{exprXUID, exprDecoy}, exprTitle, "kills_vs_expected", 20, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 { // m1 et m3 : les seuls matchs où les deux ont joué
		t.Fatalf("matchs d'escouade %d, attendu 2", len(got))
	}
	for _, m := range got {
		if v := m.Values[exprXUID]; v < 1 || v > 1.25 {
			t.Errorf("match %s : valeur du joueur %v hors de [1 ; 1,25]", m.MatchID, v)
		}
		if m.StartTime.IsZero() {
			t.Errorf("match %s : heure de début absente (nécessaire au regroupement en sessions)", m.MatchID)
		}
	}
}

// Chaque modèle du catalogue de chaque titre et chaque métrique de la grammaire du coach a une
// mesure serveur ; les modèles retirés n'y sont plus.
func TestCatalogueEtGrammaireSontMesurables(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "..", "config")
	files, err := filepath.Glob(filepath.Join(root, "titles", "*", "challenges", "templates.toml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("aucun catalogue trouvé sous %s (err %v)", root, err)
	}
	retired := []string{"halo_infinite.weekly.csr_floor", "halo_infinite.monthly.firefight_waves", "halo_infinite.monthly.boss_kills"}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		entries := parseCatalogueMetrics(t, raw)
		if len(entries) == 0 {
			t.Fatalf("%s : aucun modèle lu", f)
		}
		for id, metric := range entries {
			if !metricIsMeasurable(metric) {
				t.Errorf("%s : le modèle %s porte la métrique %q, sans mesure serveur", f, id, metric)
			}
			for _, r := range retired {
				if id == r {
					t.Errorf("%s : le modèle retiré %s est revenu", f, id)
				}
			}
		}
	}
	grammar, err := coachadvisor.LoadSynthesisGrammar(filepath.Join(root, "coach_advisor", "synthesis_grammar.toml"))
	if err != nil {
		t.Fatalf("grammaire: %v", err)
	}
	metrics := grammar.Metrics()
	if len(metrics) == 0 {
		t.Fatal("grammaire vide")
	}
	for _, m := range metrics {
		if !metricIsMeasurable(m) {
			t.Errorf("grammaire : la métrique %q n'a pas de mesure serveur", m)
		}
	}
}

// parseCatalogueMetrics lit identifiant -> métrique des modèles d'un fichier de catalogue.
func parseCatalogueMetrics(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	var doc struct {
		Templates []struct {
			ID     string `toml:"id"`
			Metric string `toml:"metric"`
		} `toml:"templates"`
	}
	if err := toml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("lecture du catalogue: %v", err)
	}
	out := make(map[string]string, len(doc.Templates))
	for _, tpl := range doc.Templates {
		out[tpl.ID] = tpl.Metric
	}
	return out
}
