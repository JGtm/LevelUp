package profilerepo

// dims_outnumbered_test.go — la part des morts en infériorité numérique sur des bases migrées.

import (
	"context"
	"math"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

func seedRoster(t *testing.T, pdb *duckdb.PlayerDB, matchID, xuid string, team any) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
		personal_score, max_killing_spree, time_played_seconds, shots_hit, shots_fired)
		VALUES (?, ?, 'gt', ?, 2, 1, 1, 0, 100, 1, 600, 1, 2)`, matchID, xuid, team)
}

func seedLife(t *testing.T, pdb *duckdb.PlayerDB, matchID, xuid string, start, end int, cause string) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_lives (match_id, decode_pass, decoder_rev, written_at, xuid, start_ms, end_ms, end_cause, named_by)
		VALUES (?, 'p1', 'rev', '2026-08-01 10:00:00', ?, ?, ?, ?, 'death')`, matchID, xuid, start, end, cause)
}

func seedOutDeath(t *testing.T, pdb *duckdb.PlayerDB, matchID, victim string, timeMS, visible, hidden, total int) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_death_context
		(match_id, decode_pass, decoder_rev, written_at, victim_xuid, time_ms, nearest_teammate_m,
		 teammates_visible, teammates_waiting, teammates_out_of_sight, teammates_left, teammates_total)
		VALUES (?, 'p1', 'rev', '2026-08-01 10:00:00', ?, ?, NULL, ?, 0, ?, 0, ?)`,
		matchID, victim, timeMS, visible, hidden, total)
}

// Deux équipes : moi et mate contre e1, e2, e3.
func seedTeams(t *testing.T, pdb *duckdb.PlayerDB, matchID string) {
	t.Helper()
	for _, x := range []string{dimsMe, "mate"} {
		seedRoster(t, pdb, matchID, x, 0)
	}
	for _, x := range []string{"e1", "e2", "e3"} {
		seedRoster(t, pdb, matchID, x, 1)
	}
}

func TestDims_MortsEnInferioriteNumerique(t *testing.T) {
	pdb := dimsEnv(t)
	seedTeams(t, pdb, "m1")
	// Joueur : deux vies. mate : toute la partie.
	seedLife(t, pdb, "m1", dimsMe, 0, 3000, "death")
	seedLife(t, pdb, "m1", dimsMe, 7000, 8500, "death")
	seedLife(t, pdb, "m1", "mate", 0, 100000, "film_end")
	// e1 : toute la partie ; e2 : silence de réplication (cut) de 1000 à 3500, donc vivant à 3000 ;
	// e3 : mort à 8000 jusqu'à 20000, donc à terre à 8500.
	seedLife(t, pdb, "m1", "e1", 0, 100000, "film_end")
	seedLife(t, pdb, "m1", "e2", 0, 1000, "cut")
	seedLife(t, pdb, "m1", "e2", 3500, 100000, "film_end")
	seedLife(t, pdb, "m1", "e3", 0, 8000, "death")
	seedLife(t, pdb, "m1", "e3", 20000, 100000, "film_end")
	// Mort du joueur à 3000 : 1 coéquipier vivant (1+1 = 2) contre 3 adversaires, infériorité.
	seedOutDeath(t, pdb, "m1", dimsMe, 3000, 1, 0, 1)
	// Mort du joueur à 8500 : e3 à terre, 2 adversaires contre 2 : pas d'infériorité.
	seedOutDeath(t, pdb, "m1", dimsMe, 8500, 0, 1, 1)

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyOutnumbered,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureOutnumberedDeathShare); !ok || math.Abs(v-0.5) > 1e-9 {
		t.Errorf("part du joueur = %v (%v), attendu 0,5 (une mort sur deux en infériorité, le silence cut compte vivant)", v, ok)
	}
}

func TestDims_InferioriteNumeriqueMatchNonLisible(t *testing.T) {
	pdb := dimsEnv(t)
	// m-bot : un bot dans le roster. m-ffa : aucun coéquipier. m-trou : une vie manque au roster.
	seedRoster(t, pdb, "m-bot", dimsMe, 0)
	seedRoster(t, pdb, "m-bot", dimsBot, 1)
	seedLife(t, pdb, "m-bot", dimsMe, 0, 1000, "death")
	seedOutDeath(t, pdb, "m-bot", dimsMe, 1000, 1, 0, 1)

	seedRoster(t, pdb, "m-ffa", dimsMe, 0)
	seedRoster(t, pdb, "m-ffa", "e1", 1)
	seedLife(t, pdb, "m-ffa", dimsMe, 0, 1000, "death")
	seedLife(t, pdb, "m-ffa", "e1", 0, 100000, "film_end")
	seedOutDeath(t, pdb, "m-ffa", dimsMe, 1000, 0, 0, 0)

	seedRoster(t, pdb, "m-trou", dimsMe, 0)
	seedRoster(t, pdb, "m-trou", "mate", 0)
	seedRoster(t, pdb, "m-trou", "e1", 1)
	seedLife(t, pdb, "m-trou", dimsMe, 0, 1000, "death")
	seedLife(t, pdb, "m-trou", "mate", 0, 100000, "film_end")
	seedOutDeath(t, pdb, "m-trou", dimsMe, 1000, 1, 0, 1)

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyOutnumbered,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m-bot", "m-ffa", "m-trou"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(obs) != 0 {
		t.Fatalf("observations = %+v, attendu aucune (bot, sans coéquipier, vie manquante : jamais un zéro)", obs)
	}
}

func TestDims_InferioriteNumeriqueBorneeAuxMatchsDemandes(t *testing.T) {
	pdb := dimsEnv(t)
	seedTeams(t, pdb, "m1")
	for _, x := range []string{dimsMe, "mate", "e1", "e2", "e3"} {
		seedLife(t, pdb, "m1", x, 0, 100000, "film_end")
	}
	seedOutDeath(t, pdb, "m1", dimsMe, 5000, 1, 0, 1)
	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyOutnumbered,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"autre"}})
	if err != nil || len(obs) != 0 {
		t.Fatalf("observations = %+v, %v ; attendu aucune hors des matchs demandés", obs, err)
	}
}

func seedUsageRow(t *testing.T, pdb *duckdb.PlayerDB, matchID, xuid string, shield, isolated any) {
	t.Helper()
	filmExec(t, pdb, `INSERT INTO match_usage_films
		(match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms, frame_count, duration_ms,
		 pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json)
		VALUES (?, 'p1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}')`, matchID)
	filmExec(t, pdb, `INSERT INTO match_usage_players
		(match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes, camo_ms, camo_kills,
		 overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects, grenades_thrown,
		 pad_pickups, pad_pickups_json, lost_duel_shield, isolated_kill_share)
		VALUES (?, 'p1', 'us7', ?, 0, 0, 0, 0, 0, 0, 0, '{}', 0, 0, 0, '{}', ?, ?)`, matchID, xuid, shield, isolated)
}

// Les deux mesures de duel se lisent dans la famille d'usage ; une colonne NULL n'est pas une observation.
func TestDims_UsageLitLesMesuresDeDuel(t *testing.T) {
	pdb := dimsEnv(t)
	seedUsageRow(t, pdb, "m1", dimsMe, 0.5, nil)
	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyUsage,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureLostDuelShield); !ok || v != 0.5 {
		t.Errorf("bouclier au début d'un duel perdu = %v (%v), attendu 0,5", v, ok)
	}
	if _, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureIsolatedKillShare); ok {
		t.Error("une part de frags isolés NULL (non mesurée) ne doit produire aucune observation")
	}
}
