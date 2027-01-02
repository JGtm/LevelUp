package replay3d

// download_wait.go — tant que Steam télécharge le jeu, aucun match non construit ne part en construction : sa demande
// reste en file, son état le dit, et la boucle la reprend seule quand la scène ne signale plus le téléchargement
// (la demande des éléments communs est refaite toutes les [PrepConfig.LibrariesRetryEvery]).

import (
	"errors"
	"slices"

	"levelup/go-api/internal/domain"
)

// downloadHold est la retenue à un instant ; la valeur zéro ne retient rien.
type downloadHold struct {
	downloading bool
	// built : les demandes en file (clés) dont le match est déjà construit et à jour.
	built map[string]bool
}

// holds dit si la demande attend la fin du téléchargement. Une demande entrée en file après la lecture attend.
func (d downloadHold) holds(key string) bool { return d.downloading && !d.built[key] }

// downloadHold lit la retenue : la cause à la scène, puis les demandes en file que la scène tient déjà construites.
func (s *Service) downloadHold(h *hosted) downloadHold {
	if !errors.Is(h.scene.LibrariesStatus().Err, domain.ErrReplay3DGameDownloading) {
		return downloadHold{}
	}
	h.mu.Lock()
	items := slices.Clone(h.items)
	h.mu.Unlock()
	d := downloadHold{downloading: true, built: map[string]bool{}}
	for _, it := range items {
		if h.scene.Status(it.MatchID, it.Quality).State == domain.Replay3DBuildReady && !h.registrationStale(it.MatchID) {
			d.built[it.key()] = true
		}
	}
	return d
}
