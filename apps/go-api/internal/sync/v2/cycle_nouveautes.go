// Package v2 — cycle_nouveautes.go : les nouveautés d'après synchronisation du cycle (deltas du joueur :
// rangs, records, médailles inédites, rivaux ; progression et conseils du coach).
//
// Le cycle ne passe pas par SyncEngine.run, qui appelle le runner d'après synchronisation : il l'appelle
// lui-même. Pour chaque joueur, une ouverture (port.PostSyncRunner.BeforeSync) et une fin :
//   - l'ouverture prend l'état d'avant et ouvre la portée de notifications du joueur (plafond par
//     synchronisation, notifications/budget.go) ; elle a lieu avant la persistance (phase 5) ;
//   - la fin tourne après le post-sync et après le hook Prestige, qui ouvre sa propre portée imbriquée
//     dans celle-ci : deltas et événements de Prestige sont départagés ensemble, à la dernière fermeture ;
//   - un joueur en échec (découverte, persistance, post-sync), une sortie anticipée du cycle ou une
//     panique ferment la portée en mode échec (port.WithSyncFailed) : aucun delta n'est émis ;
//   - un joueur réussi dont des matchs sont encore dans la file d'écriture ferme sa portée en mode report
//     (port.WithDeltasDeferred) : le runner garde son état d'avant, et ses nouveautés partent avec la
//     synchronisation suivante, quand ces matchs sont en base.
//
// La fin tourne hors de toute fenêtre d'écriture du cycle : le post-sync a rendu la base du joueur et
// ses écritures partagées sont des rafales courtes déjà rendues. Son contexte est détaché de
// l'annulation du cycle (readbudget.Detach), comme celui du moteur.
package v2

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/readbudget"
	"levelup/go-api/internal/port"
)

// outcomeFailed est le statut d'un joueur en échec pour ce cycle (PlayerOutcome.Status).
const outcomeFailed = "failed"

// WithPostSyncDeltas câble le runner des nouveautés d'après synchronisation (deltas, progression,
// coach), le même que celui des synchronisations manuelles. nil : aucune nouveauté n'est émise par le
// cycle. Retourne l'orchestrateur pour chaînage.
func (o *CycleOrchestratorImpl) WithPostSyncDeltas(r port.PostSyncRunner) *CycleOrchestratorImpl {
	o.postSyncDeltas = r
	return o
}

// cycleNouveautes tient les fins des joueurs ouverts et pas encore fermés. Chaque fin est appelée
// une seule fois : retirée de la table avant l'appel.
type cycleNouveautes struct {
	order  []string
	finals map[string]port.PostSyncFinalizer
}

func newCycleNouveautes() *cycleNouveautes {
	return &cycleNouveautes{finals: map[string]port.PostSyncFinalizer{}}
}

// open prend l'état d'avant et ouvre la portée de chaque joueur. Un runner absent ou une ouverture
// sans fin (joueur non résolu, journalisé par le runner) ne laisse rien à fermer.
func (n *cycleNouveautes) open(ctx context.Context, runner port.PostSyncRunner, players []PlayerProfile) {
	if runner == nil {
		return
	}
	for _, p := range players {
		if fin := runner.BeforeSync(ctx, p.PlayerSlug); fin != nil {
			n.order = append(n.order, p.PlayerSlug)
			n.finals[p.PlayerSlug] = fin
		}
	}
}

// finishSucceeded appelle la fin des joueurs dont la synchronisation a réussi ; les autres restent
// pour closeFailed. Un joueur de deferred (matchs encore en file) a sa fin en mode report
// (port.WithDeltasDeferred) : sa portée se ferme, ses nouveautés attendent la synchronisation suivante.
func (n *cycleNouveautes) finishSucceeded(ctx context.Context, succeeded func(slug string) bool, deferred map[string]bool) {
	for _, slug := range n.order {
		fin, ok := n.finals[slug]
		if !ok || !succeeded(slug) {
			continue
		}
		delete(n.finals, slug)
		fctx := readbudget.Detach(ctx)
		if deferred[slug] {
			fctx = port.WithDeltasDeferred(fctx)
		}
		fin(fctx)
	}
}

// closeFailed ferme, en mode échec, la portée de tout joueur pas encore fermé. Appelée en différé par
// Run : couvre les joueurs en échec, les sorties anticipées et les paniques.
func (n *cycleNouveautes) closeFailed(ctx context.Context) {
	fctx := port.WithSyncFailed(readbudget.Detach(ctx))
	for _, slug := range n.order {
		fin, ok := n.finals[slug]
		if !ok {
			continue
		}
		delete(n.finals, slug)
		fin(fctx)
	}
}

// playerSucceeded dit si la synchronisation du joueur a réussi jusqu'au post-sync compris : seuls ces
// joueurs reçoivent les nouveautés et la ré-évaluation Prestige.
func playerSucceeded(per map[string]PlayerOutcome, post PostSyncCycleResult, slug string) bool {
	pr, ok := post.PerPlayer[slug]
	if !ok || pr.Err != nil {
		return false
	}
	return per[slug].Status != outcomeFailed
}

// counterDeltasDeferred : joueurs dont la fin a été reportée parce que des matchs du cycle étaient encore
// dans la file d'écriture (attente de la file expirée). L'état d'après ne verrait pas ces matchs, et l'état
// d'avant du cycle suivant les contiendrait déjà : le runner garde donc l'état d'avant de ce cycle
// (port.WithDeltasDeferred), et les nouveautés de ces matchs partent avec la synchronisation suivante.
const counterDeltasDeferred = "sync_v2_deltas_deferred_players_total"

// deferQueued rend les joueurs réussis qui ont des matchs encore en file : leur fin est reportée. Chacun
// est journalisé et compté.
func deferQueued(ctx context.Context, players []PlayerProfile, disc DiscoveryResult,
	queued map[string]bool, succeeded func(slug string) bool) map[string]bool {
	deferred := map[string]bool{}
	if len(queued) == 0 {
		return deferred
	}
	for _, p := range players {
		n := queuedFor(disc, p.PlayerSlug, queued)
		if n == 0 || !succeeded(p.PlayerSlug) {
			continue
		}
		deferred[p.PlayerSlug] = true
		observability.IncCounterT(ctxkeys.TitleSlug(ctx), counterDeltasDeferred)
		slog.InfoContext(ctx, "sync.v2: matchs encore en file à la fin du joueur, nouveautés reportées à la synchronisation suivante",
			"event", "sync.v2.deltas.deferred", "player", p.PlayerSlug, "queued", n)
	}
	return deferred
}
