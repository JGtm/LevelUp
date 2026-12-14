package prestige_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"levelup/go-api/internal/testutil"
)

// Toute étape d'un arc prédéfini renvoie à un modèle du catalogue : une étape sans modèle ferait échouer
// l'adoption de l'arc.
func TestArcsPredefinis_ChaqueEtapeADesModeleAuCatalogue(t *testing.T) {
	root, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du dépôt : %v", err)
	}
	dir := filepath.Join(root, "config", "titles", "halo_infinite")

	var templates struct {
		Templates []struct {
			ID string `toml:"id"`
		} `toml:"templates"`
	}
	var presets struct {
		Arcs []struct {
			ID    string `toml:"id"`
			Steps []struct {
				TemplateID string `toml:"template_id"`
			} `toml:"steps"`
		} `toml:"arcs"`
	}
	for path, dst := range map[string]any{
		filepath.Join(dir, "challenges", "templates.toml"): &templates,
		filepath.Join(dir, "arcs", "presets.toml"):         &presets,
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("lecture %s : %v", path, err)
		}
		if err := toml.Unmarshal(raw, dst); err != nil {
			t.Fatalf("décodage %s : %v", path, err)
		}
	}
	known := map[string]bool{}
	for _, tpl := range templates.Templates {
		known[tpl.ID] = true
	}
	if len(known) == 0 || len(presets.Arcs) == 0 {
		t.Fatalf("auto-preuve : %d modèles, %d arcs lus", len(known), len(presets.Arcs))
	}
	for _, arc := range presets.Arcs {
		for i, st := range arc.Steps {
			if !known[st.TemplateID] {
				t.Errorf("arc %s, étape %d : le modèle %q n'est pas au catalogue", arc.ID, i+1, st.TemplateID)
			}
		}
	}
}
