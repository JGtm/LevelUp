package replaybuild

import (
	"context"
	"testing"

	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
)

// TestOptionsPoseLesDepartsAleatoiresDepuisLePairName : le booleen vient de la regle canonique
// (`RegulationSet.HasRandomStarts`) appliquee au pair_name ENTIER des faits, pas a la variante.
func TestOptionsPoseLesDepartsAleatoiresDepuisLePairName(t *testing.T) {
	b, _ := zonesTestBuilder(t)
	cas := []struct {
		pair string
		want bool
	}{
		{"Slayer:Arena Super Fiesta", true},
		{"Slayer:Arena", false},
		{"", false},
	}
	for _, c := range cas {
		facts := port.MatchFacts{GameVariantName: "Slayer:Arena", PairName: c.pair}
		opts := b.buildReplayOptions(context.Background(), decfilm.MapQuantEntry{}, facts, entreesCatalogue{}, &filmStats{})
		if opts.RandomStarts != c.want {
			t.Errorf("pair_name %q : RandomStarts = %v, attendu %v", c.pair, opts.RandomStarts, c.want)
		}
	}
}
