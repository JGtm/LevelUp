package sharedprovider

import (
	"context"
	"sync"
	"time"
)

// readBudgetKeyType est une clé de contexte privée (évite les collisions).
type readBudgetKeyType struct{}

var readBudgetKey readBudgetKeyType

// swapBudget est le budget d'attente de swap d'UNE requête : il est partagé par toutes les lectures qui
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
//   - le budget n'est jamais rendu : un nouveau WithSwapWaitBudget sur un contexte qui en porte déjà un
//     le laisse tel quel.
type swapBudget struct {
	budget time.Duration

	mu       sync.Mutex
	deadline time.Time
}

// deadlineFrom rend la borne de la requête ; la première attente la pose à now + budget.
func (b *swapBudget) deadlineFrom(now time.Time) time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.deadline.IsZero() {
		b.deadline = now.Add(b.budget)
	}
	return b.deadline
}

// WithSwapWaitBudget attache au contexte un budget MAX d'attente d'un swap RW→RO,
// compté PAR REQUÊTE, pour les Get() servis avec ce contexte (ou un contexte qui en dérive).
// Il borne UNIQUEMENT le temps passé à attendre la fin d'un swap (sync tenant le writer RW) —
// jamais la durée d'exécution des requêtes elles-mêmes. Le handle *sql.DB retourné continue
// d'utiliser le contexte du caller pour ses requêtes.
//
// Usage : un middleware HTTP pose un budget court (~2-3s) sur toutes les requêtes
// user-facing, pour qu'une page échoue vite (503 Retry-After) au lieu de pendre
// jusqu'au readyTimeout (30s) quand un sync tient le writer. Les lectures du sync
// (in-process, sans contexte HTTP) posent leur propre budget à chaque emprunt (un contexte neuf,
// donc un budget entier) → conservent le readyTimeout complet, robuste face aux swaps légitimes.
//
// budget <= 0 est ignoré (pas de plafonnement). Sur un contexte qui porte déjà un budget, le
// contexte est rendu tel quel : le budget d'une requête ne se repose ni ne s'allonge.
func WithSwapWaitBudget(ctx context.Context, budget time.Duration) context.Context {
	if budget <= 0 {
		return ctx
	}
	if _, ok := ctx.Value(readBudgetKey).(*swapBudget); ok {
		return ctx
	}
	return context.WithValue(ctx, readBudgetKey, &swapBudget{budget: budget})
}

// swapDeadline rend la borne d'une attente de swap qui commence à now : readyTimeout, ramené à la borne
// du budget de la requête s'il y en a un.
func swapDeadline(ctx context.Context, now time.Time, readyTimeout time.Duration) time.Time {
	deadline := now.Add(readyTimeout)
	if b, ok := ctx.Value(readBudgetKey).(*swapBudget); ok {
		if bd := b.deadlineFrom(now); bd.Before(deadline) {
			return bd
		}
	}
	return deadline
}
