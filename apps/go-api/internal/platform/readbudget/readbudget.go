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

// TotalWaitCap est le plafond de l'attente cumulée d'une requête de page : au-delà, la page dit « mise à
// jour en cours » et se relance au lieu de pendre. Il borne la somme des attentes de ses lectures, que le
// rendu d'une lecture admise (Budget.WaitEnd) remet par ailleurs à un budget entier : sans lui, une page de
// N lectures séquentielles pendant un recalcul de notes (rafales de 2 s enchaînées) pourrait attendre N
// rafales sans rien dire. Dix secondes laissent passer quatre ou cinq rafales, soit une page ordinaire.
const TotalWaitCap = 10 * time.Second

// Budget est le budget d'attente de swap d'UNE requête : il est partagé par toutes les lectures qui
// portent le contexte de la requête.
//
// Invariants :
//   - le budget borne une attente CONTINUE de la requête : la borne est posée à la première attente réelle
//     d'un swap (deadline) et toutes les lectures qui attendent en même temps s'y arrêtent ; une page qui
//     enchaîne cinq lectures pendant un swap bloqué n'attend donc pas cinq fois le budget ;
//   - une lecture admise après avoir attendu efface la borne (WaitEnd) : la requête a progressé, et la
//     lecture suivante, derrière la rafale d'écriture suivante, reçoit un budget entier. Sans cela la borne
//     de la première attente couvre aussi la seconde, qui n'a eu que le reste du budget ;
//   - l'attente réelle de la requête est cumulée en horloge murale (des attentes parallèles comptent une
//     seule fois) et plafonnée à totalCap (TotalWaitCap) : quand le cumul l'atteint, la borne n'est plus
//     effacée et les lectures suivantes expirent aussitôt. Un budget détaché n'a pas de plafond total ;
//   - la borne se lit en horloge murale : des lectures parallèles de la même requête attendent ensemble,
//     elles ne consomment pas chacune une part ;
//   - une lecture qui n'attend pas (base en lecture) ne consomme rien : la borne n'est posée qu'à la
//     première attente ;
//   - le budget d'une requête ne se repose ni ne s'allonge : With sur un contexte qui en porte déjà un le
//     laisse tel quel, et une borne échue ne se réarme pas. Un travail qui survit à la requête en reçoit un
//     neuf par Detach ;
//   - le budget d'un travail détaché se réarme : une borne échue (la bascule précédente a épuisé la
//     fenêtre) est reposée à la bascule suivante, car un travail de fond traverse plusieurs bascules
//     au long de sa vie et chacune mérite sa fenêtre.
type Budget struct {
	budget   time.Duration
	totalCap time.Duration // <= 0 : pas de plafond total
	rearm    bool

	mu            sync.Mutex
	deadline      time.Time
	waiters       int           // lectures de la requête en attente
	intervalStart time.Time     // début de l'intervalle où waiters > 0
	cumul         time.Duration // attente cumulée des intervalles terminés
}

// WaitBegin signale qu'une lecture de la requête commence d'attendre un swap.
func (b *Budget) WaitBegin(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.waiters++
	if b.waiters == 1 {
		b.intervalStart = now
	}
}

// totalLocked rend l'attente cumulée de la requête à now, intervalle en cours compris.
func (b *Budget) totalLocked(now time.Time) time.Duration {
	if b.waiters > 0 {
		return b.cumul + now.Sub(b.intervalStart)
	}
	return b.cumul
}

// WaitEnd signale qu'une lecture a fini d'attendre. admitted : elle a été admise (et non expirée ou
// annulée). Une lecture admise avant la borne efface la borne, sauf si l'attente cumulée de la requête a
// atteint le plafond : la borne devient alors échue et le reste. Une borne déjà échue reste échue.
func (b *Budget) WaitEnd(now time.Time, admitted bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	total := b.totalLocked(now)
	b.waiters--
	if b.waiters == 0 {
		b.cumul = total
		b.intervalStart = time.Time{}
	}
	if !admitted {
		return
	}
	if b.totalCap > 0 && total >= b.totalCap {
		if b.deadline.IsZero() || now.Before(b.deadline) {
			b.deadline = now
		}
		return
	}
	if !b.deadline.IsZero() && now.Before(b.deadline) {
		b.deadline = time.Time{}
	}
}

// DeadlineFrom rend la borne du budget ; la première attente la pose à now + budget, ramené à ce qui reste
// du plafond total. Un budget détaché dont la borne est échue la repose à now + budget.
func (b *Budget) DeadlineFrom(now time.Time) time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.deadline.IsZero() || (b.rearm && !now.Before(b.deadline)) {
		d := now.Add(b.budget)
		if b.totalCap > 0 {
			if reste := b.totalCap - b.totalLocked(now); reste < b.budget {
				d = now.Add(max(reste, 0))
			}
		}
		b.deadline = d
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
	return context.WithValue(ctx, key, &Budget{budget: budget, totalCap: TotalWaitCap})
}

// WithTotalCap est With avec un plafond total d'attente explicite (totalCap <= 0 : aucun), pour les tests
// qui rejouent à une échelle réduite la mesure du bureau.
func WithTotalCap(ctx context.Context, budget, totalCap time.Duration) context.Context {
	if budget <= 0 {
		return ctx
	}
	if _, ok := ctx.Value(key).(*Budget); ok {
		return ctx
	}
	return context.WithValue(ctx, key, &Budget{budget: budget, totalCap: totalCap})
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
