package games_test

import (
	"testing"

	"levelup/go-api/internal/domain/title"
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

// TestHighlightsCoarseFineMirror — la capability de titre `highlights` (title.CapHighlights : ce que le
// bootstrap donne au web) et la capability de donnée `highlights` (games.CapHighlights : ce que le service
// de temps forts exige) sont LA MÊME question. L'égalité est exigée dans les deux sens, pour tous les titres
// du dépôt.
func TestHighlightsCoarseFineMirror(t *testing.T) {
	root := mirrorRepoRoot(t)
	for _, slug := range []string{title.DefaultSlug, "halo_5", "synthetic_title_b"} {
		t.Run(slug, func(t *testing.T) {
			caps, err := games.LoadCapabilityMap(root, slug)
			if err != nil {
				t.Fatalf("LoadCapabilityMap(%s): %v", slug, err)
			}
			coarse := loadCoarseCapability(t, root, slug, title.CapHighlights)
			if served := caps.Has(games.CapHighlights); served != coarse {
				t.Errorf("titre %q : highlights servi=%v mais title.CapHighlights déclarée=%v — les deux doivent concorder.",
					slug, served, coarse)
			}
		})
	}
}
