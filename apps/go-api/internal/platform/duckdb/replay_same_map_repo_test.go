package duckdb

// replay_same_map_repo_test.go — la lecture des matchs d'une carte, sur une base :memory:.

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"
)

func seedSameMap(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	stmts := []string{
		`CREATE TABLE match_registry (match_id VARCHAR PRIMARY KEY, map_id VARCHAR, start_time TIMESTAMP, start_time_utc TIMESTAMPTZ,
			end_time_utc TIMESTAMPTZ, is_firefight BOOLEAN)`,
		`CREATE TABLE match_participants (match_id VARCHAR, xuid VARCHAR, PRIMARY KEY (match_id, xuid))`,
		// carte A : trois matchs suivis (a3, a1, puis a2 dont seul start_time existe), un Firefight, un match d'inconnus
		`INSERT INTO match_registry VALUES
			('a1', 'carte-a', NULL, '2026-11-02 10:00:00+00', '2026-11-02 10:12:00+00', FALSE),
			('a2', ' carte-a ', '2026-11-01 09:00:00+00', NULL, NULL, NULL),
			('a3', 'carte-a', NULL, '2026-11-03 10:00:00+00', '2026-11-03 10:10:00+00', FALSE),
			('a-pve', 'carte-a', NULL, '2026-11-04 10:00:00+00', '2026-11-04 10:10:00+00', TRUE),
			('a-autres', 'carte-a', NULL, '2026-11-05 10:00:00+00', NULL, FALSE),
			('b1', 'carte-b', NULL, '2026-11-06 10:00:00+00', NULL, FALSE),
			('sans-carte', NULL, NULL, '2026-11-07 10:00:00+00', NULL, FALSE)`,
		`INSERT INTO match_participants VALUES
			('a1', '2000'), ('a1', '1000'), ('a1', '9'), ('a2', '2000'), ('a3', '1000'), ('a-pve', '1000'),
			('a-autres', '9'), ('b1', '1000'), ('sans-carte', '1000')`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s : %v", s, err)
		}
	}
	return db
}

// Les matchs d'une carte sont ceux des joueurs suivis, hors modes non gérés et hors matchs d'inconnus, le plus
// récent d'abord ; le xuid rendu est le plus petit des joueurs suivis du match.
func TestReplaySameMapRepo_MatchsDeLaCarte(t *testing.T) {
	repo := NewReplaySameMapRepo(seedSameMap(t))
	rows, err := repo.MatchesOnMap(context.Background(), "carte-a", []string{"1000", "2000"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, r.MatchID+"@"+r.XUID)
	}
	if want := []string{"a3@1000", "a1@1000", "a2@2000"}; !slices.Equal(got, want) {
		t.Fatalf("matchs = %v, attendu %v", got, want)
	}
	if want := time.Date(2026, 11, 3, 10, 10, 0, 0, time.UTC); !rows[0].EndedAt.Equal(want) {
		t.Errorf("fin du match = %v, attendu %v", rows[0].EndedAt, want)
	}
	if !rows[2].EndedAt.IsZero() {
		t.Errorf("un match sans heure de fin rend une fin nulle : %v", rows[2].EndedAt)
	}
}

// Une carte vide, des joueurs absents ou aucun joueur suivi ne retiennent rien, jamais « tous ».
func TestReplaySameMapRepo_RienSansCarteNiJoueur(t *testing.T) {
	repo := NewReplaySameMapRepo(seedSameMap(t))
	ctx := context.Background()
	for name, call := range map[string]func() ([]ReplaySameMapRow, error){
		"carte vide":    func() ([]ReplaySameMapRow, error) { return repo.MatchesOnMap(ctx, "  ", []string{"1000"}) },
		"aucun joueur":  func() ([]ReplaySameMapRow, error) { return repo.MatchesOnMap(ctx, "carte-a", nil) },
		"joueur absent": func() ([]ReplaySameMapRow, error) { return repo.MatchesOnMap(ctx, "carte-a", []string{"7"}) },
		"autre carte":   func() ([]ReplaySameMapRow, error) { return repo.MatchesOnMap(ctx, "carte-z", []string{"1000"}) },
	} {
		rows, err := call()
		if err != nil || len(rows) != 0 {
			t.Errorf("%s : %v, %v", name, rows, err)
		}
	}
}

// La carte d'un match est son map_id sans espaces de bord ; un match inconnu ou sans carte n'y figure pas.
func TestReplaySameMapRepo_CartesDesMatchs(t *testing.T) {
	repo := NewReplaySameMapRepo(seedSameMap(t))
	got, err := repo.MapIDs(context.Background(), []string{"a1", "a2", "b1", "sans-carte", "inconnu"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["a1"] != "carte-a" || got["a2"] != "carte-a" || got["b1"] != "carte-b" {
		t.Fatalf("cartes = %v, attendu a1 et a2 sur carte-a, b1 sur carte-b", got)
	}
	if got, err := repo.MapIDs(context.Background(), nil); err != nil || len(got) != 0 {
		t.Errorf("liste vide : %v, %v", got, err)
	}
}
