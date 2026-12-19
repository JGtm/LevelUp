package replayartifacts

import (
	"context"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func TestProjeterTempsForts_AppelleLeProjecteurBranche(t *testing.T) {
	type call struct{ slug, match string }
	var got []call
	SetProjecteurTempsForts(func(_ context.Context, slug, match string, doc *replay.ReplayDocument) error {
		if doc == nil {
			t.Error("le document déjà lu est transmis")
		}
		got = append(got, call{slug, match})
		return nil
	})
	t.Cleanup(func() { SetProjecteurTempsForts(nil) })
	projeterTempsForts(context.Background(), "halo_infinite", []artefactLu{
		{matchID: "m1", doc: &replay.ReplayDocument{}}, {matchID: "m2", doc: &replay.ReplayDocument{}},
	})
	if len(got) != 2 || got[0] != (call{"halo_infinite", "m1"}) || got[1].match != "m2" {
		t.Fatalf("appels : %+v", got)
	}
}

func TestProjeterTempsForts_SansProjecteurNeFaitRien(t *testing.T) {
	SetProjecteurTempsForts(nil)
	projeterTempsForts(context.Background(), "halo_infinite", []artefactLu{{matchID: "m1"}}) // ne panique pas
}
