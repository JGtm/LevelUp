package replayartifacts

// temps_forts.go — CE QUI SUIT LE RANGEMENT D'UN ARTEFACT : calculer ses temps forts.
//
// Un fichier de temps forts est un dérivé de l'artefact rangé (service/highlights) ; il ne s'écrit dans aucune
// base. Comme les notifieurs ([SetNotifieurDerivations]), le branchement est UN SEUL point, posé au boot du
// serveur ([SetProjecteurTempsForts]) : les trois appelants de [Deriver] (cuisson locale, dépôt d'ouvrier,
// rattrapage des dérivés) y passent, avec le document déjà lu. Un CLI ne le branche jamais.

import (
	"context"
	"sync/atomic"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// ProjecteurTempsForts calcule et range les temps forts d'un artefact qui vient d'être rangé. Une erreur est
// journalisée par l'appelant ; elle ne fait jamais échouer un rangement.
type ProjecteurTempsForts func(ctx context.Context, titleSlug, matchID string, doc *replay.ReplayDocument) error

var projecteurTempsForts atomic.Pointer[ProjecteurTempsForts]

// SetProjecteurTempsForts branche (ou débranche, nil) le projecteur de temps forts du processus.
func SetProjecteurTempsForts(p ProjecteurTempsForts) {
	if p == nil {
		projecteurTempsForts.Store(nil)
		return
	}
	projecteurTempsForts.Store(&p)
}

// projeterTempsForts appelle le projecteur branché, s'il y en a un, pour chaque artefact du lot. Il passe
// APRÈS les projections qui écrivent en base : une panne du fichier de temps forts n'en retarde aucune.
func projeterTempsForts(ctx context.Context, titleSlug string, lus []artefactLu) {
	p := projecteurTempsForts.Load()
	if p == nil {
		return
	}
	for _, a := range lus {
		_ = (*p)(ctx, titleSlug, a.matchID, a.doc) // l'erreur est journalisée par le projecteur
	}
}
