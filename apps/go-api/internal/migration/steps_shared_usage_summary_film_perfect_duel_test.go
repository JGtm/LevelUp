package migration

import (
	"database/sql"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
)

// Les deux colonnes de duel s'ajoutent à une base qui porte déjà le résumé d'usage, la vue `_latest` les expose,
// une ligne antérieure les lit NULL, et la seconde application est un no-op.
func TestApplyMatchUsageDuel_ColonnesVueEtIdempotence(t *testing.T) {
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, fn := range []func(*sql.DB) error{
		applyMatchUsageSummary, applyMatchUsageOutcomes, applyMatchUsageShieldless, applyMatchUsageLevelUp, applyMatchUsagePerfect,
	} {
		if err := fn(db); err != nil {
			t.Fatalf("état antérieur: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO match_usage_films
		(match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms, frame_count, duration_ms,
		 pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json)
		VALUES ('m1', 'p1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}')`); err != nil {
		t.Fatalf("film ancien: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO match_usage_players
		(match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes, camo_ms, camo_kills,
		 overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects, grenades_thrown,
		 pad_pickups, pad_pickups_json)
		VALUES ('m1', 'p1', 'us7', '111', 0, 0, 0, 0, 0, 0, 0, '{}', 0, 0, 0, '{}')`); err != nil {
		t.Fatalf("joueur ancien: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := applyMatchUsageDuel(db); err != nil {
			t.Fatalf("applyMatchUsageDuel (passage %d): %v", i+1, err)
		}
	}
	var shield, isolated sql.NullFloat64
	if err := db.QueryRow(`SELECT lost_duel_shield, isolated_kill_share FROM match_usage_players_latest
		WHERE match_id = 'm1' AND xuid = '111'`).Scan(&shield, &isolated); err != nil {
		t.Fatalf("la vue players_latest n'expose pas les colonnes de duel: %v", err)
	}
	if shield.Valid || isolated.Valid {
		t.Errorf("une ligne d'avant la migration doit lire NULL, lu %+v %+v", shield, isolated)
	}
}
