package replayartifacts

// enregistres.go — CE QUI SUIT L'ÉTAPE DES REJEUX 2D : prévenir que la synchronisation d'un joueur vient
// d'enregistrer des matchs, pour que la préparation du rejeu 3D (application de bureau) les mette en file. Le film
// de ces matchs est en général à l'archive (l'étape vient de le persister), mais pas toujours : film pas encore
// finalisé côté Halo, lot coupé par le plafond du cycle, budget épuisé. La préparation 3D le sait : un film absent
// remet la demande en file pour plus tard, il ne la clôt pas.
//
// UN SEUL POINT DE BRANCHEMENT, AU BOOT DU SERVEUR ([SetNotifieurMatchsEnregistres]), comme [SetNotifieurDerivations] :
// un CLI ne le branche jamais. Le notifieur rend la main AUSSITÔT (il est appelé sur le chemin du cycle de
// synchronisation) et n'échoue jamais : poser le travail dans une file, jamais le faire.

import (
	"context"
	"sync/atomic"
)

// NotifieurMatchsEnregistres reçoit les matchs que le cycle de synchronisation du joueur xuid vient d'insérer et que
// l'étape des rejeux 2D retient (mode géré, dans la fenêtre de rétention), du plus récent au plus ancien d'après le
// registre. L'appel suit la cuisson ; il ne garantit pas que le film de chaque match soit déjà à l'archive.
type NotifieurMatchsEnregistres func(ctx context.Context, titleSlug, xuid string, matchIDs []string)

var notifieurEnregistres atomic.Pointer[NotifieurMatchsEnregistres]

// SetNotifieurMatchsEnregistres branche (ou débranche, nil) le notifieur du processus.
func SetNotifieurMatchsEnregistres(n NotifieurMatchsEnregistres) {
	if n == nil {
		notifieurEnregistres.Store(nil)
		return
	}
	notifieurEnregistres.Store(&n)
}

// notifierMatchsEnregistres prévient le notifieur branché, s'il y en a un et s'il y a des matchs.
func notifierMatchsEnregistres(ctx context.Context, titleSlug, xuid string, matchIDs []string) {
	if len(matchIDs) == 0 {
		return
	}
	if n := notifieurEnregistres.Load(); n != nil {
		(*n)(ctx, titleSlug, xuid, matchIDs)
	}
}
