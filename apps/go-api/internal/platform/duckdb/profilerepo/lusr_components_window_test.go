package profilerepo

// lusr_components_window_test.go — les composantes LUSR bornées aux matchs de la fenêtre.

import (
	"context"
	"math"
	"testing"

	"levelup/go-api/internal/platform/duckdb"
)

func dimsSeedComponent(t *testing.T, pdb *duckdb.PlayerDB, matchID string, value float64) {
	t.Helper()
	if _, err := pdb.Player.Exec(context.Background(),
		`INSERT INTO lusr_component_history (match_id, component_name, value, weight, computed_at)
		 VALUES (?, ?, ?, 0.1, ?)`, matchID, exclusionComponent, value, dimsDay); err != nil {
		t.Fatalf("component %s: %v", matchID, err)
	}
}

// Si la borne par match était ignorée, le match hors fenêtre (valeur 100) tirerait la moyenne vers le haut.
func TestDims_ComposantesLUSRBorneesALaFenetre(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedComponent(t, pdb, "in-1", 0.2)
	dimsSeedComponent(t, pdb, "in-2", 0.4)
	dimsSeedComponent(t, pdb, "excluded", 0.9)
	dimsSeedComponent(t, pdb, "out", 100)
	if _, err := pdb.Player.Exec(context.Background(),
		`INSERT INTO player_match_enrichment (match_id, is_excluded, stage) VALUES ('excluded', TRUE, 'exclusion')`); err != nil {
		t.Fatalf("exclusion: %v", err)
	}

	rows, err := New(pdb).LUSRComponentsForMatches(context.Background(), []string{"in-1", "in-2", "excluded"})
	if err != nil {
		t.Fatal(err)
	}
	c, ok := component(rows, exclusionComponent)
	if !ok || c.N != 2 || math.Abs(avgOf(c)-0.3) > 1e-9 {
		t.Fatalf("composante = %+v (%v), attendu 2 matchs et une moyenne de 0,3", c, ok)
	}

	none, err := New(pdb).LUSRComponentsForMatches(context.Background(), nil)
	if err != nil || len(none) != 0 {
		t.Fatalf("sans match : %v, %v", none, err)
	}
}
