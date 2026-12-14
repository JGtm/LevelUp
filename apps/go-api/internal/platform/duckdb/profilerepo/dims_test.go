package profilerepo

// dims_test.go — les lectures du profil par dimensions sur des bases migrées (schéma réel, vues _latest),
// fichiers temporaires.

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

const (
	dimsMe    = "xuid-moi"
	dimsOther = "xuid-autre"
	dimsBot   = "bid(1)"
)

func dimsEnv(t testing.TB) *duckdb.PlayerDB {
	t.Helper()
	dir := t.TempDir()
	open := func(name string, target migration.TargetDB) *duckdb.DB {
		path := filepath.Join(dir, name+".duckdb")
		raw, err := sql.Open("duckdb", path)
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		if err := migration.RunForDB(raw, target); err != nil {
			_ = raw.Close()
			t.Fatalf("migrate %s: %v", name, err)
		}
		_ = raw.Close()
		db, err := duckdb.OpenReadWrite(path)
		if err != nil {
			t.Fatalf("reopen %s: %v", name, err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	shared := open("shared", migration.TargetShared)
	player := open("stats", migration.TargetPlayer)
	return &duckdb.PlayerDB{
		Player: player, Shared: shared, SharedReader: duckdb.LegacySharedReader(shared),
		XUID: dimsMe, TitleSlug: "halo_infinite",
	}
}

var dimsDay = time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

func dimsSeedParticipant(t *testing.T, pdb *duckdb.PlayerDB, matchID, xuid string, hit, fired, assists int) {
	t.Helper()
	if _, err := pdb.Shared.Exec(context.Background(), `
		INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
			personal_score, max_killing_spree, time_played_seconds, shots_hit, shots_fired)
		VALUES (?, ?, 'gt', 1, 2, 5, 4, ?, 1000, 3, 600, ?, ?)`, matchID, xuid, assists, hit, fired); err != nil {
		t.Fatalf("participant %s/%s: %v", matchID, xuid, err)
	}
}

func dimsSeedMatch(t *testing.T, pdb *duckdb.PlayerDB, id string, daysAgo int) {
	t.Helper()
	if _, err := pdb.Shared.Exec(context.Background(),
		`INSERT INTO match_registry (match_id, start_time) VALUES (?, ?)`, id, dimsDay.AddDate(0, 0, -daysAgo)); err != nil {
		t.Fatalf("registry %s: %v", id, err)
	}
}

func dimsFind(obs []playerdims.Observation, matchID, xuid, key string) (float64, bool) {
	for _, o := range obs {
		if o.MatchID == matchID && o.XUID == xuid && o.Key == key {
			return o.Value, true
		}
	}
	return 0, false
}

func TestDims_PlayerMatchesBorneParFenetre(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m-in", 2)
	dimsSeedMatch(t, pdb, "m-out", 40)
	dimsSeedParticipant(t, pdb, "m-in", dimsMe, 5, 10, 1)
	dimsSeedParticipant(t, pdb, "m-out", dimsMe, 5, 10, 1)

	got, err := New(pdb).PlayerMatches(context.Background(), dimsMe, dimsDay.AddDate(0, 0, -30), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].MatchID != "m-in" || got[0].StartedAt.IsZero() {
		t.Fatalf("PlayerMatches = %+v, attendu le seul match de la fenêtre avec son début", got)
	}
}

func TestDims_ScoreboardRendLeJoueurEtLesAutresHumains(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m1", 1)
	dimsSeedMatch(t, pdb, "m2", 2)
	dimsSeedParticipant(t, pdb, "m1", dimsMe, 50, 100, 3)
	dimsSeedParticipant(t, pdb, "m1", dimsOther, 20, 100, 7)
	dimsSeedParticipant(t, pdb, "m1", dimsBot, 90, 100, 0)
	dimsSeedParticipant(t, pdb, "m2", dimsMe, 0, 0, 2) // aucun tir : précision non lue

	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyScoreboard,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1", "m2"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := dimsFind(obs, "m1", dimsMe, playerdims.MeasureAccuracy); !ok || math.Abs(v-0.5) > 1e-9 {
		t.Errorf("précision du joueur = %v (%v), attendu 0,5", v, ok)
	}
	if v, ok := dimsFind(obs, "m1", dimsOther, playerdims.MeasureAssists); !ok || v != 7 {
		t.Errorf("appuis de l'autre joueur = %v (%v), attendu 7", v, ok)
	}
	if _, ok := dimsFind(obs, "m1", dimsBot, playerdims.MeasureAccuracy); ok {
		t.Error("un bot ne doit produire aucune observation")
	}
	if _, ok := dimsFind(obs, "m2", dimsMe, playerdims.MeasureAccuracy); ok {
		t.Error("sans aucun tir, la précision n'est pas lue (jamais zéro)")
	}
	if v, ok := dimsFind(obs, "m2", dimsMe, playerdims.MeasurePerfectKills); !ok || v != 0 {
		t.Errorf("frags parfaits sans médaille = %v (%v), attendu un zéro lu", v, ok)
	}
}

func TestDims_FamilleBorneeAuxMatchsDemandes(t *testing.T) {
	pdb := dimsEnv(t)
	for _, m := range []string{"m1", "m2"} {
		if _, err := pdb.Shared.Exec(context.Background(), `
			INSERT INTO match_flag_grabs_net (match_id, decode_pass, xuid, flag_grabs_raw, flag_grabs_net, openings, juggle_window_ms)
			VALUES (?, 'p1', ?, 4, 3, 1, 0)`, m, dimsMe); err != nil {
			t.Fatalf("flag grabs %s: %v", m, err)
		}
	}
	obs, err := New(pdb).Observations(context.Background(), port.DimFamilyFlagGrabs,
		port.DimRead{XUID: dimsMe, MatchIDs: []string{"m1"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(obs) != 1 || obs[0].MatchID != "m1" || obs[0].Value != 3 {
		t.Fatalf("observations = %+v, attendu le seul match demandé", obs)
	}
}

func TestDims_FilmMatchIDsSansResume(t *testing.T) {
	pdb := dimsEnv(t)
	got, err := New(pdb).FilmMatchIDs(context.Background(), []string{"m1"})
	if err != nil || len(got) != 0 {
		t.Fatalf("FilmMatchIDs = %v, %v ; attendu aucun match de film", got, err)
	}
}

// La lecture des contextes est bornée par la fenêtre de dates seule : aucun plafond de nombre de matchs.
func TestDims_LignesDesContextesBorneesParLaFenetreSansPlafond(t *testing.T) {
	pdb := dimsEnv(t)
	const total = 620
	for i := 0; i < total; i++ {
		id := fmt.Sprintf("m%04d", i)
		dimsSeedMatch(t, pdb, id, i%300)
		filmExec(t, pdb, `UPDATE match_registry SET map_id = 'map', duration_seconds = 600, pair_name = 'Slayer', game_variant_name = 'Slayer' WHERE match_id = ?`, id)
		dimsSeedParticipant(t, pdb, id, dimsMe, 5, 10, 1)
		filmExec(t, pdb, `UPDATE match_participants SET kda = 1.0, headshot_kills = 0 WHERE match_id = ?`, id)
	}
	repo := duckdb.NewPatternsRepo(pdb)
	rows, err := repo.LoadRowsBetween(context.Background(), dimsDay.AddDate(0, 0, -365), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != total {
		t.Fatalf("lignes = %d, attendu les %d matchs de la fenêtre (au-delà de tout plafond de 500)", len(rows), total)
	}
	narrow, err := repo.LoadRowsBetween(context.Background(), dimsDay.AddDate(0, 0, -10), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(narrow) == 0 || len(narrow) >= total {
		t.Fatalf("fenêtre étroite : %d lignes, attendu une partie seulement", len(narrow))
	}
}

func TestDims_PlayerMatchesPorteLaNatureDuMatch(t *testing.T) {
	pdb := dimsEnv(t)
	for _, c := range []struct {
		id                string
		ranked, firefight bool
	}{{"m-ranked", true, false}, {"m-social", false, false}, {"m-ff", false, true}} {
		if _, err := pdb.Shared.Exec(context.Background(),
			`INSERT INTO match_registry (match_id, start_time, is_ranked, is_firefight) VALUES (?, ?, ?, ?)`,
			c.id, dimsDay.AddDate(0, 0, -2), c.ranked, c.firefight); err != nil {
			t.Fatal(err)
		}
		dimsSeedParticipant(t, pdb, c.id, dimsMe, 5, 10, 1)
	}
	got, err := New(pdb).PlayerMatches(context.Background(), dimsMe, dimsDay.AddDate(0, 0, -30), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]playerdims.MatchKind{}
	for _, m := range got {
		kinds[m.MatchID] = m.Kind
	}
	want := map[string]playerdims.MatchKind{
		"m-ranked": playerdims.MatchKindRanked, "m-social": playerdims.MatchKindSocial, "m-ff": playerdims.MatchKindOther,
	}
	for id, k := range want {
		if kinds[id] != k {
			t.Errorf("match %s : nature %q, attendu %q", id, kinds[id], k)
		}
	}
}

// Un match de Campagne (Halo 5) n'entre pas dans les matchs du joueur : la mesure d'un cap, comme le profil,
// ne compte que les matchs multijoueurs.
func TestDims_PlayerMatchesMasqueLaCampagne(t *testing.T) {
	pdb := dimsEnv(t)
	pdb.TitleSlug = "halo_5"
	for id, variant := range map[string]string{
		"m-arena":    "11111111-1111-1111-1111-111111111111",
		"m-campaign": "00000003-0000-0010-8000-00aa00389b71",
	} {
		if _, err := pdb.Shared.Exec(context.Background(),
			`INSERT INTO match_registry (match_id, start_time, game_variant_id) VALUES (?, ?, ?)`,
			id, dimsDay.AddDate(0, 0, -2), variant); err != nil {
			t.Fatal(err)
		}
		dimsSeedParticipant(t, pdb, id, dimsMe, 5, 10, 1)
	}
	got, err := New(pdb).PlayerMatches(context.Background(), dimsMe, dimsDay.AddDate(0, 0, -30), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].MatchID != "m-arena" {
		t.Fatalf("PlayerMatches = %+v, attendu le seul match d'arène", got)
	}
}
