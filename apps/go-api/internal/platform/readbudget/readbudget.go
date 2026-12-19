// Package readbudget porte, dans un contexte, le budget d'attente d'une lecture de la base partagée pendant
// un swap RW→RO. Il ne dépend d'aucun stockage : les couches qui lancent un travail détaché de la requête
// (handlers, services, coalescence) y renouvellent le budget sans importer `platform/duckdb`.
package readbudget

import (
	"context"
	"sync"
	"time"
)

type keyType struct{}

var key keyType

// Budget est le budget d'attente de swap d'UNE requête : il est partagé par toutes les lectures qui
// portent le contexte de la requête.
//
// Invariants :
//   - le budget compte par requête, pas par lecture : la borne est posée UNE fois, à la première attente
//     réelle d'un swap (deadline), et toutes les lectures suivantes de la requête s'y arrêtent ; une page
//     qui enchaîne cinq lectures pendant un swap long n'attend donc pas cinq fois le budget ;
//   - la borne se lit en horloge murale : des lectures parallèles de la même requête attendent ensemble,
//     elles ne consomment pas chacune une part ;
//   - une lecture qui n'attend pas (base en lecture) ne consomme rien : la borne n'est posée qu'à la
//     première attente ;
//   - le budget d'une requête ne se repose ni ne s'allonge : With sur un contexte qui en porte déjà un le
//     laisse tel quel. Un travail qui survit à la requête en reçoit un neuf par Detach ;
//   - le budget d'un travail détaché se réarme : une borne échue (la bascule précédente a épuisé la
//     fenêtre) est reposée à la bascule suivante, car un travail de fond traverse plusieurs bascules
//     au long de sa vie et chacune mérite sa fenêtre ; la borne d'une requête, elle, ne se réarme pas.
type Budget struct {
	budget time.Duration
	rearm  bool

	mu       sync.Mutex
	deadline time.Time
}

// DeadlineFrom rend la borne du budget ; la première attente la pose à now + budget. Un budget détaché
// dont la borne est échue la repose à now + budget.
func (b *Budget) DeadlineFrom(now time.Time) time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.deadline.IsZero() || (b.rearm && !now.Before(b.deadline)) {
		b.deadline = now.Add(b.budget)
	}
	return b.deadline
}

// With attache au contexte un budget d'attente ; budget <= 0 est ignoré, et un contexte qui en porte déjà
// un est rendu tel quel.
func With(ctx context.Context, budget time.Duration) context.Context {
	if budget <= 0 {
		return ctx
	}
	if _, ok := ctx.Value(key).(*Budget); ok {
		return ctx
	}
	return context.WithValue(ctx, key, &Budget{budget: budget})
}

// From rend le budget porté par le contexte, s'il y en a un.
func From(ctx context.Context) (*Budget, bool) {
	b, ok := ctx.Value(key).(*Budget)
	return b, ok
}

// Detach rend le contexte d'un travail qui survit à la requête : l'annulation et l'échéance du parent sont
// coupées, ses valeurs gardées, et le budget d'attente de swap, s'il y en a un, est remplacé par un budget
// neuf de même durée. Sans cela le travail hériterait d'une borne déjà entamée, voire échue, qui compte la
// requête et non lui. Un contexte sans budget (travail interne, sans requête) est rendu sans budget.
func Detach(ctx context.Context) context.Context {
	d := context.WithoutCancel(ctx)
	if b, ok := From(d); ok {
		return context.WithValue(d, key, &Budget{budget: b.budget, rearm: true})
	}
	return d
}
