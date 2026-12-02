//go:build scene3d

package scene3d

import (
	"levelup/go-api/internal/domain/replaydoc"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
	"github.com/llampwall/infinite-theater-3d/theater"
)

// NewKillCauseSource rend la source des causes des frags de la scène (`theater.KillCauses`) : elle lit le
// résultat `killsource` que la cuisson tient et le document publié, sans rien décoder.
func NewKillCauseSource() KillCauseSource { return KillCauseSource{} }

// KillCauseSource est la source des causes des frags de ce serveur.
type KillCauseSource struct{}

// KillCauses convertit les causes de la scène en type de contrat ; la conversion de structure est refusée à la
// compilation si l'un des deux types change de champ.
func (KillCauseSource) KillCauses(res *decfilm.Result, doc replay.ReplayDocument) []replaydoc.KillCause {
	causes := theater.KillCauses(res, doc)
	if len(causes) == 0 {
		return nil
	}
	out := make([]replaydoc.KillCause, len(causes))
	for i, c := range causes {
		out[i] = replaydoc.KillCause(c)
	}
	return out
}
