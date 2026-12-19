package wire

import (
	"errors"
	"slices"
	"testing"

	"levelup/go-api/internal/games"
)

// Un titre sans `film.weapon_accuracy`, ou aux capacités illisibles, n'est pas rattrapé.
func TestWeaponPrecisionSlugs_SeulsLesTitresAvecLaCapacite(t *testing.T) {
	caps := map[string]games.CapabilityMap{
		"avec":       {games.CapFilmWeaponAccuracy: games.CapSupported},
		"sans":       {games.CapFilmReplayArtifact: games.CapSupported},
		"expose_pas": {games.CapFilmWeaponAccuracy: games.CapNotExposed},
	}
	got := weaponPrecisionSlugs([]string{"avec", "sans", "expose_pas", "illisible"}, func(slug string) (games.CapabilityMap, error) {
		if slug == "illisible" {
			return nil, errors.New("toml illisible")
		}
		return caps[slug], nil
	})
	if !slices.Equal(got, []string{"avec"}) {
		t.Errorf("titres rattrapés %v, attendu [avec]", got)
	}
}
