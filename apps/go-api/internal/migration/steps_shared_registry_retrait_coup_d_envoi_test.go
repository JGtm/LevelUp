package migration

// steps_shared_registry_retrait_coup_d_envoi_test.go — le retrait de t0_quality, film_match_start_ms et
// playable_duration_seconds de match_registry : lignes, clés, autres colonnes, index, contraintes et vues
// intacts, trois colonnes en moins, vue mv_player_matches sans la durée jouable, second passage sans écriture.

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
)

// fixtureRegistreCoupDEnvoiSQL : match_registry avec les trois colonnes mortes AU MILIEU (comme en
// production), des index dont l'un sur une colonne située après elles, la clé primaire et la vue v_match_full figée.
const fixtureRegistreCoupDEnvoiSQL = `
CREATE TABLE match_registry (
	match_id VARCHAR PRIMARY KEY,
	start_time TIMESTAMP NOT NULL,
	end_time TIMESTAMP,
	start_time_utc TIMESTAMPTZ,
	end_time_utc TIMESTAMPTZ,
	playlist_id VARCHAR, playlist_name VARCHAR, playlist_name_fr VARCHAR,
	map_id VARCHAR, map_name VARCHAR, map_name_fr VARCHAR,
	pair_name VARCHAR, pair_name_fr VARCHAR, pair_id VARCHAR,
	game_variant_id VARCHAR, game_variant_name VARCHAR, mode_category VARCHAR,
	is_ranked BOOLEAN DEFAULT FALSE, is_firefight BOOLEAN DEFAULT FALSE,
	duration_seconds INTEGER, playable_duration_seconds INTEGER,
	real_start_time TIMESTAMP, real_start_source VARCHAR,
	t0_quality VARCHAR, film_match_start_ms INTEGER,
	team_0_score INTEGER, team_1_score INTEGER, team_0_ps_score INTEGER, team_1_ps_score INTEGER,
	backfill_completed INTEGER DEFAULT 0,
	created_at TIMESTAMP DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP),
	season_id VARCHAR
);
CREATE INDEX idx_registry_map ON match_registry(map_id);
CREATE INDEX idx_mr_start_time ON match_registry(start_time);
CREATE INDEX idx_match_registry_season_id ON match_registry(season_id);
CREATE TABLE match_participants (
	match_id VARCHAR, xuid VARCHAR, gamertag VARCHAR, team_id INTEGER, outcome INTEGER,
	rank INTEGER, score INTEGER, kills INTEGER, deaths INTEGER, assists INTEGER,
	kda DOUBLE, accuracy DOUBLE, shots_fired INTEGER, shots_hit INTEGER,
	damage_dealt DOUBLE, damage_taken DOUBLE, personal_score INTEGER,
	time_played_seconds INTEGER, avg_life_seconds DOUBLE, headshot_kills INTEGER,
	max_killing_spree INTEGER, grenade_kills INTEGER, melee_kills INTEGER,
	power_weapon_kills INTEGER, team_mmr DOUBLE, enemy_mmr DOUBLE,
	kills_expected DOUBLE, deaths_expected DOUBLE, backfill_bits BIGINT
);
CREATE VIEW v_match_full AS SELECT mr.* FROM match_registry mr;
`

// mvPlayerMatchesAvecDureeJouable : mv_player_matches telle que les bases d'avant le retrait la portent — la
// définition canonique, plus mr.playable_duration_seconds.
func mvPlayerMatchesAvecDureeJouable(t *testing.T) string {
	t.Helper()
	const ancre = "mr.duration_seconds,"
	if !strings.Contains(mvPlayerMatchesViewSQL, ancre) {
		t.Fatalf("ancre %q absente de mvPlayerMatchesViewSQL", ancre)
	}
	if strings.Contains(mvPlayerMatchesViewSQL, "playable_duration_seconds") {
		t.Fatal("la définition canonique de mv_player_matches cite encore playable_duration_seconds")
	}
	return strings.Replace(mvPlayerMatchesViewSQL, ancre, ancre+"\n\t\t\tmr.playable_duration_seconds,", 1)
}

func openRegistreCoupDEnvoi(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", filepath.Join(t.TempDir(), "shared.duckdb"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := execScript(db, fixtureRegistreCoupDEnvoiSQL); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if _, err := db.Exec(mvPlayerMatchesAvecDureeJouable(t)); err != nil {
		t.Fatalf("fixture mv_player_matches: %v", err)
	}
	for i, id := range []string{"m1", "m2", "m3", "m4"} {
		if _, err := db.Exec(`INSERT INTO match_registry (match_id, start_time, map_id, mode_category, duration_seconds,
			playable_duration_seconds, real_start_time, real_start_source, t0_quality, film_match_start_ms, season_id)
			VALUES (?, TIMESTAMP '2026-05-25 12:00:00', 'map1', 'Slayer', ?, ?, TIMESTAMP '2026-05-25 12:00:20',
			'film', 'film_movement', ?, 'S1')`, id, 600+i, 580+i, 20000+i); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid, kills) VALUES (?, 'x1', ?)`, id, i); err != nil {
			t.Fatalf("insert participant: %v", err)
		}
	}
	return db
}

func colonnesMortesPresentes(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	return scanInt(t, db, `SELECT COUNT(*) FROM duckdb_columns() WHERE table_name = 'match_registry'
		AND column_name IN ('t0_quality', 'film_match_start_ms', 'playable_duration_seconds')`)
}

func TestRegistryRetraitCoupDEnvoi_RetireTroisColonnesSansToucherLeReste(t *testing.T) {
	db := openRegistreCoupDEnvoi(t)
	ctx := t.Context()
	hors := colonnesCoupDEnvoiMortes
	colonnesAvant, err := colonnesDuRegistre(ctx, db, hors)
	if err != nil {
		t.Fatal(err)
	}
	avant, err := empreinteDeSelection(ctx, db, registryTable,
		"SELECT * EXCLUDE (t0_quality, film_match_start_ms, playable_duration_seconds) FROM match_registry")
	if err != nil {
		t.Fatal(err)
	}
	vuesAvant := map[string]EmpreinteVue{}
	for _, v := range []string{"v_match_full", "mv_player_matches"} {
		e, err := empreinteHorsColonnes(ctx, db, v, hors)
		if err != nil {
			t.Fatal(err)
		}
		vuesAvant[v] = e
	}
	oid := tableOID(t, db, registryTable)

	if err := applyRegistryRetrait(db, colonnesCoupDEnvoiMortes, "colonnes mortes du coup d'envoi", false); err != nil {
		t.Fatalf("migration: %v", err)
	}

	if tableOID(t, db, registryTable) == oid {
		t.Error("la table devait être reconstruite (swap)")
	}
	if n := colonnesMortesPresentes(t, db); n != 0 {
		t.Errorf("%d colonne(s) morte(s) encore présentes", n)
	}
	colonnesApres, err := colonnesDuRegistre(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(colonnesApres, "|") != strings.Join(colonnesAvant, "|") {
		t.Errorf("colonnes restantes changées :\navant %v\naprès %v", colonnesAvant, colonnesApres)
	}
	apres, err := empreinteDeSelection(ctx, db, registryTable, "SELECT * FROM match_registry")
	if err != nil {
		t.Fatal(err)
	}
	if apres != avant {
		t.Errorf("lignes changées : %+v -> %+v", avant, apres)
	}
	if got, want := nomsIndex(t, db), "idx_match_registry_season_id,idx_mr_start_time,idx_registry_map"; got != want {
		t.Errorf("index = %s, attendu %s", got, want)
	}
	if n := scanInt(t, db, `SELECT COUNT(*) FROM duckdb_constraints() WHERE table_name = 'match_registry'
		AND constraint_type = 'PRIMARY KEY'`); n != 1 {
		t.Errorf("clé primaire de match_registry : %d", n)
	}
	for v, e := range vuesAvant {
		got, err := empreinteHorsColonnes(ctx, db, v, hors)
		if err != nil {
			t.Fatalf("vue %s illisible après l'échange : %v", v, err)
		}
		if got != e {
			t.Errorf("vue %s changée : %+v -> %+v", v, e, got)
		}
	}
	if n := scanInt(t, db, `SELECT COUNT(*) FROM duckdb_columns() WHERE table_name = 'mv_player_matches'
		AND column_name = 'playable_duration_seconds'`); n != 0 {
		t.Error("mv_player_matches expose encore playable_duration_seconds")
	}
	if n := scanInt(t, db, `SELECT COUNT(*) FROM v_match_full`); n != 4 {
		t.Errorf("v_match_full = %d lignes, attendu 4", n)
	}
	if n := scanInt(t, db, `SELECT COUNT(*) FROM mv_player_matches`); n != 4 {
		t.Errorf("mv_player_matches = %d lignes, attendu 4", n)
	}
}

// Un second passage sur une base déjà conforme n'écrit rien.
func TestRegistryRetraitCoupDEnvoi_Idempotent(t *testing.T) {
	db := openRegistreCoupDEnvoi(t)
	if err := applyRegistryRetrait(db, colonnesCoupDEnvoiMortes, "colonnes mortes du coup d'envoi", false); err != nil {
		t.Fatal(err)
	}
	oid := tableOID(t, db, registryTable)
	if err := applyRegistryRetrait(db, colonnesCoupDEnvoiMortes, "colonnes mortes du coup d'envoi", false); err != nil {
		t.Fatalf("second passage: %v", err)
	}
	if got := tableOID(t, db, registryTable); got != oid {
		t.Errorf("base déjà conforme reconstruite (oid %d -> %d)", oid, got)
	}
}

// Le retrait des trois colonnes passe APRÈS celui qui amorce la source du coup d'envoi depuis t0_quality.
func TestRegistryRetraitCoupDEnvoi_ApresLAmorcageDeLaSource(t *testing.T) {
	source, retrait := -1, -1
	for i, nom := range canonicalOrder {
		switch nom {
		case "shared_registry_real_start_source_v1":
			source = i
		case "shared_registry_drop_kickoff_dead_columns_v1":
			retrait = i
		}
	}
	if source < 0 || retrait < 0 || retrait < source {
		t.Fatalf("ordre : source du coup d'envoi au rang %d, retrait des colonnes mortes au rang %d (il doit suivre)", source, retrait)
	}
}
