package prestige

// prestige_metric_schema_test.go — chaque métrique que le catalogue de modèles ou la grammaire du coach
// peut passer à RecentMatches s'exécute contre le schéma de match_participants tel qu'il existe en base
// réelle. Cette table n'y a PAS de colonne `kd` (une base neuve migrée l'a encore : seule une table
// explicite le montre) ; une métrique qui lirait une colonne absente casse ici, pas sur la page.

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/progression/coachadvisor"
)

// realMatchParticipantsDDL : les colonnes de match_participants d'une base de production, relevées sur le
// schéma réel (aucune colonne `kd`).
const realMatchParticipantsDDL = `CREATE TABLE match_participants (
	match_id VARCHAR, xuid VARCHAR, gamertag VARCHAR, team_id INTEGER, outcome INTEGER, rank INTEGER,
	score INTEGER, kills INTEGER, deaths INTEGER, assists INTEGER, shots_fired INTEGER, shots_hit INTEGER,
	damage_dealt DOUBLE, damage_taken DOUBLE, created_at TIMESTAMP, avg_life_seconds DOUBLE,
	headshot_kills SMALLINT, max_killing_spree SMALLINT, kda DOUBLE, accuracy DOUBLE,
	time_played_seconds INTEGER, grenade_kills SMALLINT, melee_kills SMALLINT, power_weapon_kills SMALLINT,
	personal_score INTEGER, team_mmr DOUBLE, kills_expected DOUBLE, kills_stddev DOUBLE,
	deaths_expected DOUBLE, deaths_stddev DOUBLE, enemy_mmr DOUBLE, backfill_bits INTEGER,
	present_at_beginning BOOLEAN, present_at_completion BOOLEAN, joined_in_progress BOOLEAN,
	left_in_progress BOOLEAN, first_joined_time TIMESTAMPTZ, last_leave_time TIMESTAMPTZ,
	assassination_kills SMALLINT, ground_pound_kills SMALLINT, shoulder_bash_kills SMALLINT)`

const realMatchRegistryDDL = `CREATE TABLE match_registry (match_id VARCHAR, start_time TIMESTAMP,
	start_time_utc TIMESTAMPTZ, game_variant_id VARCHAR, map_id VARCHAR, is_ranked BOOLEAN)`

// metricsOfModels : toutes les métriques des catalogues de modèles (tous titres) et de la grammaire.
func metricsOfModels(t *testing.T) []string {
	t.Helper()
	set := map[string]bool{}
	root := filepath.Join("..", "..", "..", "..", "..", "..", "config")
	files, err := filepath.Glob(filepath.Join(root, "titles", "*", "challenges", "templates.toml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("aucun catalogue sous %s (err %v)", root, err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, metric := range parseCatalogueMetrics(t, raw) {
			set[metric] = true
		}
	}
	grammar, err := coachadvisor.LoadSynthesisGrammar(filepath.Join(root, "coach_advisor", "synthesis_grammar.toml"))
	if err != nil {
		t.Fatalf("grammaire: %v", err)
	}
	for _, m := range grammar.Metrics() {
		set[m] = true
	}
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}

func schemaProvider(db *sql.DB) *HaloBaselineProvider {
	return NewHaloBaselineProvider(&exprSharedReader{db: db}, exprXUID).WithMedalIDResolver(
		func(_ context.Context, names []string) (map[string]int64, error) {
			out := map[string]int64{}
			for _, n := range names {
				out[n] = exprMedal
			}
			return out, nil
		})
}

const schemaParticipantRow = `INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths,
	assists, damage_dealt, damage_taken, kills_expected, deaths_expected, time_played_seconds)
	VALUES ('m1', '` + exprXUID + `', 'gt', 1, 2, 10, 5, 3, 2000, 1000, 8, 10, 600)`

// Les métriques hors film s'exécutent sur la table de production (sans kd).
func TestRecentMatches_ChaqueMetriqueDesModelesSExecuteSurLeSchemaReel(t *testing.T) {
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	for _, s := range []string{
		realMatchParticipantsDDL, realMatchRegistryDDL,
		`CREATE TABLE v_medals_earned (match_id VARCHAR, xuid VARCHAR, medal_name_id BIGINT, count INTEGER)`,
		`INSERT INTO match_registry VALUES ('m1', '2026-09-01 10:00:00', '2026-09-01 10:00:00+00', 'V1', 'M1', TRUE)`,
		schemaParticipantRow,
	} {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	p := schemaProvider(db)
	for _, metric := range metricsOfModels(t) {
		if _, ok := filmMetricSpecs[canonicalMetric(metric)]; ok {
			continue // lues par le test suivant, sur une base migrée (vues du film)
		}
		if _, err := p.RecentMatches(context.Background(), exprTitle, metric, 20); err != nil {
			t.Errorf("métrique %q : %v", metric, err)
		}
	}
}

// Les métriques du film s'exécutent sur une base migrée (vues du film).
func TestRecentMatches_MetriquesDuFilmDesModelesSExecutentSurBaseMigree(t *testing.T) {
	db, err := sql.Open("duckdb", filepath.Join(t.TempDir(), "shared.duckdb"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("migration: %v", err)
	}
	for _, s := range []string{
		`INSERT INTO match_registry (match_id, start_time) VALUES ('m1', '2026-09-01 10:00:00')`,
		schemaParticipantRow,
	} {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	p := schemaProvider(db)
	for _, metric := range metricsOfModels(t) {
		if _, ok := filmMetricSpecs[canonicalMetric(metric)]; !ok {
			continue
		}
		if _, err := p.RecentMatches(context.Background(), exprTitle, metric, 20); err != nil {
			t.Errorf("métrique %q : %v", metric, err)
		}
	}
}
