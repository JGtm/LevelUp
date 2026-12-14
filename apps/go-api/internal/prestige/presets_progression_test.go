package prestige_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"levelup/go-api/internal/testutil"
)

// Deux étapes consécutives d'un arc prédéfini ne sont jamais identiques : même modèle ET même cible (le palier
// choisi donne la cible du modèle). Un arc dont l'étape suivante répète la précédente ne fait pas progresser.
func TestArcsPredefinis_EtapesConsecutivesDistinctes(t *testing.T) {
	root, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du dépôt : %v", err)
	}
	presetFiles, err := filepath.Glob(filepath.Join(root, "config", "titles", "*", "arcs", "presets.toml"))
	if err != nil || len(presetFiles) == 0 {
		t.Fatalf("auto-preuve : %d fichiers d'arcs lus (err=%v)", len(presetFiles), err)
	}
	for _, presetPath := range presetFiles {
		titleDir := filepath.Dir(filepath.Dir(presetPath))
		checkArcProgression(t, presetPath, filepath.Join(titleDir, "challenges", "templates.toml"))
	}
}

func checkArcProgression(t *testing.T, presetPath, templatesPath string) {
	t.Helper()
	var templates struct {
		Templates []struct {
			ID        string  `toml:"id"`
			Normal    float64 `toml:"normal_target"`
			Heroic    float64 `toml:"heroic_target"`
			Legendary float64 `toml:"legendary_target"`
			Mythic    float64 `toml:"mythic_target"`
		} `toml:"templates"`
	}
	var presets struct {
		Arcs []struct {
			ID    string `toml:"id"`
			Steps []struct {
				Position   int    `toml:"position"`
				TemplateID string `toml:"template_id"`
				TargetTier string `toml:"target_tier"`
			} `toml:"steps"`
		} `toml:"arcs"`
	}
	for path, dst := range map[string]any{templatesPath: &templates, presetPath: &presets} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("lecture %s : %v", path, err)
		}
		if err := toml.Unmarshal(raw, dst); err != nil {
			t.Fatalf("décodage %s : %v", path, err)
		}
	}
	targets := map[string]map[string]float64{}
	for _, tpl := range templates.Templates {
		targets[tpl.ID] = map[string]float64{
			"normal": tpl.Normal, "heroic": tpl.Heroic, "legendary": tpl.Legendary, "mythic": tpl.Mythic,
		}
	}
	for _, arc := range presets.Arcs {
		for i := 1; i < len(arc.Steps); i++ {
			prev, next := arc.Steps[i-1], arc.Steps[i]
			pt, okPrev := targets[prev.TemplateID][prev.TargetTier]
			nt, okNext := targets[next.TemplateID][next.TargetTier]
			if !okPrev || !okNext {
				t.Errorf("arc %s, étapes %d et %d : modèle ou palier inconnu", arc.ID, prev.Position, next.Position)
				continue
			}
			if prev.TemplateID == next.TemplateID && pt == nt {
				t.Errorf("arc %s, étapes %d et %d : même modèle %q et même cible %v", arc.ID, prev.Position, next.Position, prev.TemplateID, pt)
			}
		}
	}
}
