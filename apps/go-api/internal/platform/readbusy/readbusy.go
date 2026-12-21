// Package readbusy porte, le temps d'une requête, le constat « une lecture de la base partagée a
// expiré parce qu'un écrivain la tenait ». Le fournisseur de la base partagée le pose, la page qui
// répond le lit pour dire « application occupée » une seule fois, au lieu de lister chaque lecture
// perdue. Paquet sans dépendance : il ne connaît ni la base ni HTTP.
package readbusy

import (
	"context"
	"sync/atomic"
)

type cleMarqueur struct{}

// With rend un contexte qui porte un marqueur neuf, vierge. Appelé une fois par requête.
func With(ctx context.Context) context.Context {
	return context.WithValue(ctx, cleMarqueur{}, new(atomic.Bool))
}

// Mark note qu'une lecture a expiré sur base occupée. Sans marqueur sur le contexte (sync, tâche
// de fond, test), ne fait rien. Sûr en concurrence : les lectures d'une page partent en parallèle.
func Mark(ctx context.Context) {
	if ctx == nil {
		return
	}
	if m, ok := ctx.Value(cleMarqueur{}).(*atomic.Bool); ok {
		m.Store(true)
	}
}

// Seen dit si Mark a été appelé sur ce contexte (ou un contexte dont il descend). Faux sans marqueur.
func Seen(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	m, ok := ctx.Value(cleMarqueur{}).(*atomic.Bool)
	return ok && m.Load()
}
