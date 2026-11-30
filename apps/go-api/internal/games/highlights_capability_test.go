package games_test

import (
	"testing"

	"levelup/go-api/internal/games"
)

// TestHighlightsCapability_ParTitre — la clé fine `highlights` (games.CapHighlights) est servie par
// Halo Infinite et absente de Halo 5, lue depuis les capabilities.toml réels de chaque titre.
// L'absence se mesure comme pour les autres clés fines : la clé n'est pas dans la CapabilityMap,
// donc Has() est faux et un appelant refuse avec games.ErrCapabilityNotSupported.
func TestHighlightsCapability_ParTitre(t *testing.T) {
	root := mirrorRepoRoot(t)
	cas := map[string]bool{
		"halo_infinite": true,
		"halo_5":        false,
	}
	for slug, attendu := range cas {
		t.Run(slug, func(t *testing.T) {
			caps, err := games.LoadCapabilityMap(root, slug)
			if err != nil {
				t.Fatalf("LoadCapabilityMap(%s): %v", slug, err)
			}
			if got := caps.Has(games.CapHighlights); got != attendu {
				t.Errorf("Has(highlights) = %v pour %s, attendu %v (statut %q)",
					got, slug, attendu, caps[games.CapHighlights])
			}
			if !attendu {
				if _, present := caps[games.CapHighlights]; present {
					t.Errorf("%s : highlights présent dans la CapabilityMap, attendu absent", slug)
				}
			}
		})
	}
}
