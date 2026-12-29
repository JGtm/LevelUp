package replaybuild

import (
	"context"
	"testing"

	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// TestLaCuissonDemandeLesVitessesDesCorps : toute cuisson de LevelUp demande au décodeur les colonnes de vitesse de la
// pleine cadence, que la scène 3D lit dans le document stocké. Le décodeur ne les publie pas sans cette option.
func TestLaCuissonDemandeLesVitessesDesCorps(t *testing.T) {
	b := &Builder{geometryOverride: []replay.MapObject{}, structures: map[string][]replay.Surface{}, energieTried: true}
	o := b.buildReplayOptions(context.Background(), decfilm.MapQuantEntry{}, port.MatchFacts{}, entreesCatalogue{}, &filmStats{})
	if !o.VitessesDesCorps {
		t.Error("VitessesDesCorps absent : le document cuit n'aurait ni velT ni vx/vy/vz")
	}
}
