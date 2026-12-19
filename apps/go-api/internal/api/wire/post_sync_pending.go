// Package wire — post_sync_pending.go : états d'avant gardés pour les nouveautés reportées.
//
// Une synchronisation réussie dont des matchs ne sont pas encore en base (file d'écriture pas encore
// vidée) appelle son finalizer en mode report (port.WithDeltasDeferred). L'état d'après ne verrait pas ces
// matchs, et l'état d'avant de la synchronisation suivante les contiendrait déjà : leurs nouveautés
// seraient perdues. Le runner garde donc l'état d'avant, et le BeforeSync suivant du même joueur le
// reprend au lieu d'en prendre un neuf ; les nouveautés partent avec cette synchronisation-là.
//
// La garde vit dans le ServiceRegistry, partagé par tous les runners (synchronisation manuelle et
// automatique) : une synchronisation manuelle entre deux cycles reprend elle aussi l'état gardé. Elle est
// en mémoire : un redémarrage la perd, et les nouveautés de ces matchs ne sont alors pas annoncées.
package wire

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/port"
)

// pendingBeforeMaxAge borne l'âge d'un état d'avant gardé : au-delà, il n'est pas repris (un écart calculé
// sur une période aussi longue annoncerait des nouveautés anciennes), et la synchronisation prend un état
// neuf.
const pendingBeforeMaxAge = 24 * time.Hour

// pendingBefore est un état d'avant pris par BeforeSync : la fonction qui calcule les nouveautés depuis
// lui, et sa date de prise.
type pendingBefore struct {
	after func(context.Context)
	at    time.Time
}

// pendingBefores garde au plus un état d'avant par joueur et par titre. La valeur zéro est prête.
type pendingBefores struct {
	mu sync.Mutex
	m  map[string]pendingBefore
}

// pendingKey identifie le joueur dans son titre : l'état d'avant est celui de la base du titre.
func pendingKey(ctx context.Context, slug string) string {
	return ctxkeys.TitleSlug(ctx) + "/" + slug
}

// keep garde pb pour key ; si un état plus ancien est déjà gardé, il reste (il couvre plus de matchs).
func (p *pendingBefores) keep(ctx context.Context, key string, pb pendingBefore) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m == nil {
		p.m = map[string]pendingBefore{}
	}
	if cur, ok := p.m[key]; ok && !cur.at.After(pb.at) {
		return
	}
	p.m[key] = pb
	slog.InfoContext(ctx, "post_sync: nouveautés reportées, état d'avant gardé pour la synchronisation suivante",
		"event", "post_sync.deltas.deferred", "player", key, "since", pb.at)
}

// take retire et rend l'état d'avant gardé pour key. Un état plus vieux que pendingBeforeMaxAge est retiré
// sans être rendu.
func (p *pendingBefores) take(ctx context.Context, key string, now time.Time) (pendingBefore, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pb, ok := p.m[key]
	if !ok {
		return pendingBefore{}, false
	}
	delete(p.m, key)
	if now.Sub(pb.at) > pendingBeforeMaxAge {
		slog.WarnContext(ctx, "post_sync: état d'avant gardé trop ancien, abandonné ; les nouveautés reportées ne seront pas annoncées",
			"event", "post_sync.deltas.deferred_expired", "player", key, "since", pb.at)
		return pendingBefore{}, false
	}
	return pb, true
}

// deferringFinalizer compose la fin d'une synchronisation sur l'état d'avant pb :
//   - succès : les nouveautés partent depuis pb, puis la portée se ferme (closingFinalizer) ;
//   - report (port.WithDeltasDeferred) : pb est gardé, la portée se ferme sans nouveautés ;
//   - échec (port.WithSyncFailed) : la portée se ferme sans nouveautés ; un pb repris d'un report
//     retourne en garde, pour que les matchs reportés ne soient pas perdus.
func deferringFinalizer(store *pendingBefores, key string, end func(context.Context), pb pendingBefore, reused bool) port.PostSyncFinalizer {
	fin := closingFinalizer(end, func(fctx context.Context) {
		if port.DeltasDeferred(fctx) {
			store.keep(fctx, key, pb)
			return
		}
		pb.after(fctx)
	})
	if !reused {
		return fin
	}
	return func(fctx context.Context) {
		if port.SyncFailed(fctx) {
			store.keep(fctx, key, pb)
		}
		fin(fctx)
	}
}
