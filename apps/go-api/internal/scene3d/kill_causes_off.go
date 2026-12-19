//go:build !scene3d

package scene3d

import (
	"levelup/go-api/internal/domain/replaydoc"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// NewKillCauseSource rend la source des causes des frags d'un serveur sans scène : elle ne rend jamais de cause.
// L'appelant ne la pose que sous [Compiled] ; elle existe pour que le code de cuisson compile sans l'étiquette.
func NewKillCauseSource() KillCauseSource { return KillCauseSource{} }

// KillCauseSource est la source des causes des frags de ce serveur.
type KillCauseSource struct{}

// KillCauses ne rend rien : la scène n'est pas compilée dans ce serveur.
func (KillCauseSource) KillCauses(*decfilm.Result, replay.ReplayDocument) []replaydoc.KillCause {
	return nil
}
