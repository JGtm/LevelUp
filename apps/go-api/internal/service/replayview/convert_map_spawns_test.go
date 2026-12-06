// convert_map_spawns_test.go — LES POINTS D'APPARITION DU FOND, DU SIDECAR AU DOCUMENT SERVI : la liste
// traverse la projection point pour point, et son absence reste une absence (aucun champ servi).
package replayview_test

import (
	"encoding/json"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/mapfondsidecar"
	"levelup/go-api/internal/service/replayview"
)

func TestMapBackgroundOf_ProjetteLesPointsDApparition(t *testing.T) {
	fond := &mapfondsidecar.MapBackground{Spawns: []mapfondsidecar.MapBackgroundSpawn{
		{X: 1.5, Y: -2.25, Z: 3, H: 90}, {X: 10, Y: 20, Z: 0.5, H: 359.99},
	}}
	servi := replayview.MapBackgroundOf(fond)
	attendu := []replaydoc.MapBackgroundSpawn{{X: 1.5, Y: -2.25, Z: 3, H: 90}, {X: 10, Y: 20, Z: 0.5, H: 359.99}}
	if len(servi.Spawns) != len(attendu) || servi.Spawns[0] != attendu[0] || servi.Spawns[1] != attendu[1] {
		t.Fatalf("points projetés = %+v, attendu %+v", servi.Spawns, attendu)
	}
	corps, err := json.Marshal(servi)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(corps), `"spawns":[{"x":1.5,"y":-2.25,"z":3,"h":90}`) {
		t.Errorf("corps servi sans les points : %s", corps)
	}

	sans, err := json.Marshal(replayview.MapBackgroundOf(&mapfondsidecar.MapBackground{}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sans), "spawns") {
		t.Errorf("champ spawns servi sans point : %s", sans)
	}
}
