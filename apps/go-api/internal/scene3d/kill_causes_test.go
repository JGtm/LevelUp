package scene3d

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Sans résultat de décodage, la source ne rend aucune cause, avec ou sans la scène compilée : le décodage absent se
// dit par le silence, jamais par une erreur.
func TestKillCauseSource_SansDecodageAucuneCause(t *testing.T) {
	if got := NewKillCauseSource().KillCauses(nil, replay.ReplayDocument{}); got != nil {
		t.Errorf("KillCauses(nil, doc) = %+v, attendu aucune cause", got)
	}
}
