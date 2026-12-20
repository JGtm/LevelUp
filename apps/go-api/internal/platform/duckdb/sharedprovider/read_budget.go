package sharedprovider

import (
	"context"
	"time"

	"levelup/go-api/internal/platform/readbudget"
)

// WithSwapWaitBudget attache au contexte un budget MAX d'attente d'un swap RW→RO,
// compté PAR REQUÊTE, pour les Get() servis avec ce contexte (ou un contexte qui en dérive).
// Il borne une attente CONTINUE : une lecture admise après avoir attendu rend un budget entier à la lecture
// suivante de la requête (readbudget.Budget.Admitted). Il borne UNIQUEMENT le temps passé à attendre la fin d'un swap (sync tenant le writer RW) —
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
// contexte est rendu tel quel : le budget d'une requête ne se repose ni ne s'allonge. Un travail qui
// survit à la requête passe par readbudget.Detach, qui lui donne un budget neuf. Les invariants du
// budget sont documentés sur readbudget.Budget.
func WithSwapWaitBudget(ctx context.Context, budget time.Duration) context.Context {
	return readbudget.With(ctx, budget)
}

// swapDeadline rend la borne d'une attente de swap qui commence à now : readyTimeout, ramené à la borne
// du budget de la requête s'il y en a un.
func swapDeadline(ctx context.Context, now time.Time, readyTimeout time.Duration) time.Time {
	deadline := now.Add(readyTimeout)
	if b, ok := readbudget.From(ctx); ok {
		if bd := b.DeadlineFrom(now); bd.Before(deadline) {
			return bd
		}
	}
	return deadline
}
