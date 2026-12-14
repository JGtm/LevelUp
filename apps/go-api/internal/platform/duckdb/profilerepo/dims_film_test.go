package profilerepo

// dims_film_test.go — morts isolées, frags préparés et distances sur des bases migrées.

import (
	"context"
	"math"
	"testing"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain/killscope"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

func filmExec(t *testing.T, pdb *duckdb.PlayerDB, q string, args ...any) {
	t.Helper()
	if _, err := pdb.Shared.Exec(context.Background(), q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func seedMeasuredKill(t *testing.T, pdb *duckdb.PlayerDB, matchID, killer, victim string, timeMS int, meters float64) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_kill_events
		(match_id, decode_pass, decoder_rev, publishable, time_ms, victim_gamertag, victim_xuid,
		 feed_killer_gamertag, feed_killer_xuid, feed_present, assist_known, source_tag, source_category,
		 read_path, read_origin)
		VALUES (?, 'p1', 'rev', TRUE, ?, 'V', ?, 'K', ?, TRUE, FALSE, 7, 'None', ?, 'credit-concordant')`,
		matchID, timeMS, victim, killer, killscope.ReadPathFilmWalk)
	filmExec(t, pdb, `INSERT INTO kill_positions
		(match_id, decode_pass, killer_xuid, time_ms, killer_x, killer_y, killer_z, victim_x, victim_y, victim_z)
		VALUES (?, 'p1', ?, ?, 0, 0, 0, ?, 0, 0)`, matchID, killer, timeMS, meters)
}

func TestDims_DistancesMedianesDesFragsEtDesMorts(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m1", 1)
	seedMeasuredKill(t, pdb, "m1", dimsMe, dimsOther, 1000, 5)
	seedMeasuredKill(t, pdb, "m1", dimsMe, dimsOther, 2000, 15)
	seedMeasuredKill(t, pdb, "m1", dimsOther, dimsMe, 3000, 40)

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyKillDistances,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		xuid, key string
		want      float64
	}{
		{dimsMe, playerdims.MeasureKillDistance, 10}, {dimsOther, playerdims.MeasureDeathDistance, 10},
		{dimsOther, playerdims.MeasureKillDistance, 40}, {dimsMe, playerdims.MeasureDeathDistance, 40},
	} {
		if v, ok := dimsFind(obs, "m1", c.xuid, c.key); !ok || math.Abs(v-c.want) > 1e-9 {
			t.Errorf("%s/%s = %v (%v), attendu %v", c.xuid, c.key, v, ok, c.want)
		}
	}
}

func seedDeathContext(t *testing.T, pdb *duckdb.PlayerDB, victim string, timeMS int, nearest any, visible, hidden int) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_death_context
		(match_id, decode_pass, decoder_rev, written_at, victim_xuid, time_ms, nearest_teammate_m,
		 teammates_visible, teammates_waiting, teammates_out_of_sight, teammates_left, teammates_total)
		VALUES ('m1', 'p1', 'rev', '2026-08-01 10:00:00', ?, ?, ?, ?, 0, ?, 0, 3)`,
		victim, timeMS, nearest, visible, hidden)
}

func TestDims_MortsIsoleesSurLeRayonDuRadar(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m1", 1)
	filmExec(t, pdb, `UPDATE match_registry SET game_variant_name = 'Arena' WHERE match_id = 'm1'`)
	near := gameunits.MetersToUnits(5)
	far := gameunits.MetersToUnits(60)
	seedDeathContext(t, pdb, dimsOther, 1000, near, 1, 0) // accompagnée
	seedDeathContext(t, pdb, dimsOther, 2000, far, 1, 0)  // isolée
	seedDeathContext(t, pdb, dimsOther, 3000, nil, 0, 0)  // équipe à terre : hors dénominateur
	seedDeathContext(t, pdb, dimsMe, 4000, far, 1, 0)     // isolée
	read := port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}}

	obs, err := New(pdb).WithRadarRange(map[string]int{"Arena": 18}).Observations(context.Background(), port.DimFamilyPlacement, read)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := dimsFind(obs, "m1", dimsOther, playerdims.MeasureIsolatedDeathShare); !ok || v != 0.5 {
		t.Errorf("part isolée de l'autre joueur = %v (%v), attendu 0,5", v, ok)
	}
	if v, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureIsolatedDeathShare); !ok || v != 1 {
		t.Errorf("part isolée du joueur = %v (%v), attendu 1", v, ok)
	}

	obs, err = New(pdb).Observations(context.Background(), port.DimFamilyPlacement, read)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureIsolatedDeathShare); ok {
		t.Error("sans portée de radar pour le match, aucune mort n'est examinée")
	}
}

func TestDims_FragsPreparesParUnCoequipier(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m1", 1)
	dimsSeedParticipant(t, pdb, "m1", dimsMe, 5, 10, 1) // 5 frags officiels
	filmExec(t, pdb, `INSERT INTO match_kill_heads
		(match_id, summary_pass, summary_rev, src_decode_pass, written_at, publishable, n_rows, n_assist_known, n_killer_xuid, n_src_killer)
		VALUES ('m1', 's1', 'r', 'p1', '2026-08-01 10:00:00', TRUE, 5, 5, 5, 5)`)
	pair := `INSERT INTO match_assist_pairs
		(match_id, summary_pass, summary_rev, src_decode_pass, written_at, assist_xuid, feed_killer_xuid, victim_xuid,
		 n, n_stolen, sum_assist_pct, n_assist_pct, n_low, n_mid, n_high)
		VALUES ('m1', 's1', 'r', 'p1', '2026-08-01 10:00:00', ?, ?, 'v', ?, 0, 0, 0, 0, 0, 0)`
	filmExec(t, pdb, pair, dimsOther, dimsMe, 2) // deux frags préparés
	filmExec(t, pdb, pair, nil, dimsMe, 2)       // deux frags sans assistant

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyAssists,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}})
	if err != nil {
		t.Fatal(err)
	}
	// Base : les frags officiels (5), jamais moins que ceux que le film lit (4).
	if v, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasurePreparedKillShare); !ok || math.Abs(v-0.4) > 1e-9 {
		t.Errorf("part préparée = %v (%v), attendu 2 sur 5", v, ok)
	}
}

// Un joueur au film lu qui n'a pris aucune arme de puissance a une observation à zéro (prises d'un autre
// niveau seulement, ou la ligne « aucune prise ») ; le rapport frags par prise n'existe pas sans prise.
func TestDims_ArmesDePuissanceZeroMesure(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m1", 1)
	dimsSeedMatch(t, pdb, "m2", 2)
	dimsSeedParticipant(t, pdb, "m1", dimsMe, 5, 10, 1)
	dimsSeedParticipant(t, pdb, "m2", dimsMe, 5, 10, 1)
	pad := `INSERT INTO match_pad_pickups_by_tier (match_id, decode_pass, xuid, tier, weapon_family, pickups,
		pads_confirmed, pads_total, random_starts) VALUES (?, 'p1', ?, ?, ?, ?, 1, 1, FALSE)`
	filmExec(t, pdb, pad, "m1", dimsMe, "terrain", "br", 2)
	filmExec(t, pdb, pad, "m2", dimsMe, "aucune_prise", "", 0)

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyWeaponTiers,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1", "m2"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"m1", "m2"} {
		if v, ok := dimsFind(obs, m, dimsMe, playerdims.MeasurePowerWeaponsTaken); !ok || v != 0 {
			t.Errorf("%s : armes de puissance prises = %v (%v), attendu une observation à zéro", m, v, ok)
		}
		if _, ok := dimsFind(obs, m, dimsMe, playerdims.MeasurePowerKillsPerPickup); ok {
			t.Errorf("%s : frags par prise rendus sans prise", m)
		}
	}
}

// seedUsageFilm : le résumé d'usage d'un match (ligne de grain match).
func seedUsageFilm(t *testing.T, pdb *duckdb.PlayerDB, matchID string) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_usage_films
		(match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms, frame_count, duration_ms,
		 pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json)
		VALUES (?, 'p1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}')`, matchID)
}

// seedUsagePlayer : une ligne d'usage ; shieldless et revenge à nil = colonne NULL (non mesurée).
func seedUsagePlayer(t *testing.T, pdb *duckdb.PlayerDB, matchID, xuid string, camoEpisodes int, shieldless, revenge any) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_usage_players
		(match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes, camo_ms, camo_kills,
		 overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects, grenades_thrown,
		 pad_pickups, pad_pickups_json, shieldless_kills, revenge_kills)
		VALUES (?, 'p1', 'us7', ?, 0, ?, 0, 0, 0, 0, 0, '{}', 0, 0, 0, '{}', ?, ?)`, matchID, xuid, camoEpisodes, shieldless, revenge)
}

// Un joueur humain d'un match au résumé d'usage présent, sans ligne d'usage, compte ZÉRO bonus, frag sans
// bouclier et vengeance quand le match porte ces mesures (une autre ligne les a non NULL). Un match dont les
// lignes les ont NULL, ou sans résumé, reste non mesuré ; un bot n'a jamais de zéro ; l'équipement utilisé
// (un rapport) n'existe pas sans prise.
func TestDims_UsageSansLigneDeJoueurCompteZero(t *testing.T) {
	pdb := dimsEnv(t)
	for i, m := range []string{"m1", "m2", "m3"} {
		dimsSeedMatch(t, pdb, m, i+1)
		dimsSeedParticipant(t, pdb, m, dimsMe, 5, 10, 1)
		dimsSeedParticipant(t, pdb, m, dimsOther, 5, 10, 1)
		dimsSeedParticipant(t, pdb, m, dimsBot, 5, 10, 1)
	}
	seedUsageFilm(t, pdb, "m1")
	seedUsagePlayer(t, pdb, "m1", dimsMe, 2, 3, 1) // mesuré : l'autre joueur n'a aucun événement
	seedUsageFilm(t, pdb, "m2")
	seedUsagePlayer(t, pdb, "m2", dimsMe, 1, nil, nil) // frags sans bouclier et vengeances non mesurés
	// m3 : aucun résumé d'usage (film non lu).

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyUsage,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1", "m2", "m3"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		match, xuid, key string
		want             float64
		present          bool
	}{
		{"m1", dimsOther, playerdims.MeasureBonusTaken, 0, true},
		{"m1", dimsOther, playerdims.MeasureBonusKills, 0, true},
		{"m1", dimsOther, playerdims.MeasureShieldlessKills, 0, true},
		{"m1", dimsOther, playerdims.MeasureRevengeKills, 0, true},
		{"m1", dimsMe, playerdims.MeasureShieldlessKills, 3, true},
		{"m1", dimsMe, playerdims.MeasureRevengeKills, 1, true},
		{"m1", dimsOther, playerdims.MeasureEquipmentUsedShare, 0, false},
		{"m1", dimsBot, playerdims.MeasureBonusTaken, 0, false},
		{"m2", dimsOther, playerdims.MeasureBonusTaken, 0, true},
		{"m2", dimsOther, playerdims.MeasureShieldlessKills, 0, false},
		{"m2", dimsOther, playerdims.MeasureRevengeKills, 0, false},
		{"m2", dimsMe, playerdims.MeasureShieldlessKills, 0, false},
		{"m3", dimsMe, playerdims.MeasureBonusTaken, 0, false},
		{"m3", dimsOther, playerdims.MeasureShieldlessKills, 0, false},
	} {
		v, ok := dimsFind(obs, c.match, c.xuid, c.key)
		if ok != c.present || (ok && v != c.want) {
			t.Errorf("%s/%s/%s = %v (présent %v), attendu %v (présent %v)", c.match, c.xuid, c.key, v, ok, c.want, c.present)
		}
	}
}
