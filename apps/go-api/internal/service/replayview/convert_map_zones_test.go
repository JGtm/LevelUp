package replayview

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Une zone de colline garde son étendue verticale et son type d'objet à la conversion : la scène 3D en tire le mur
// de la zone, et sans eux (0) elle ne le dessine pas.
func TestToObjectiveZoneDTO_GardeEtendueVerticaleEtType(t *testing.T) {
	got := toObjectiveZoneDTO(replay.ObjectiveZoneDTO{Role: "koth_hill", Family: "cylinder", Radius: 3, UpZ: 6.5, DownZ: 1.5, TypeID: 4242})
	if got.UpZ != 6.5 || got.DownZ != 1.5 || got.TypeID != 4242 {
		t.Errorf("zone convertie %+v : attendu UpZ 6.5, DownZ 1.5, TypeID 4242", got)
	}
}
