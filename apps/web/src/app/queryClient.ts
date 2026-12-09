/**
 * Instance singleton du QueryClient TanStack Query.
 *
 * Extrait dans son propre module pour permettre aux route loaders TanStack
 * Router d'y accéder (P8.6 — revue 2026-04-29). Le client est consommé par :
 *   - app/providers : enveloppe `<QueryClientProvider>` autour de l'arbre
 *   - app/router    : injecté dans `context: { queryClient }` du routeur
 *   - lib/query/prefetch : utilisé via useQueryClient() (hooks React)
 */
import { MutationCache, QueryClient, type DefaultError } from '@tanstack/react-query'
import { GATEWAY_STATUSES_NOT_RETRIED, dbBusyRefetchInterval, isDbBusyError } from '@/lib/api/dbBusy'
import { handleDemoRefusal } from '@/lib/api/demoReadOnly'
import { useAppShellStore } from '@/stores/appShellStore'

type RetryPolicy = (failureCount: number, error: DefaultError) => boolean

/** Rejeu d'une requête sans donnée : jamais sur 4xx, 502, 504 ni base occupée ; deux fois sur le reste. */
const retryPolicy: RetryPolicy = (failureCount, error) => {
  const status = (error as { status?: number } | null)?.status
  // 4xx : la requête elle-même est en cause, la rejouer ne changerait rien.
  if (status != null && status < 500) return false
  if (status != null && GATEWAY_STATUSES_NOT_RETRIED.has(status)) return false
  // Base occupée (503 `db_busy`) : le serveur a déjà attendu et répond `Retry-After: 5`. Rejouer
  // aussitôt (1 s, 2 s) rallongerait l'attente sans rien y changer ; le sondage de 5 s du
  // `refetchInterval` ci-dessous relance, et `useDbBusy` tient le message entre deux essais.
  if (isDbBusyError(error)) return false
  // 500, autres 503 et erreurs réseau sans statut : deux nouvelles tentatives.
  return failureCount < 2
}

const client = new QueryClient({
  // Refus « démo en lecture seule » (403 demo_mode_forbidden) : message dans la langue de
  // l'interface, et un toast quand la mutation ne gère pas son erreur (cf. demoReadOnly.ts).
  mutationCache: new MutationCache({
    onError: (error, _variables, _context, mutation) => {
      handleDemoRefusal(error, mutation.options.onError != null, useAppShellStore.getState().locale)
    },
  }),
  defaultOptions: {
    queries: {
      retry: retryPolicy,
      retryDelay: (attempt) => Math.min(1000 * 2 ** attempt, 10_000),
      // Base occupée (503 `db_busy`), ou erreur passagère (réseau, délai, 5xx) d'une requête qui a déjà
      // ses données : nouvel essai toutes les 5 s (30 s pour une erreur serveur), seulement tant que la dernière erreur est celle-là.
      // Une requête qui pose son propre `refetchInterval` le compose avec `dbBusyRefetchInterval`
      // (matchRefreshPolicy, replayGeneration).
      refetchInterval: (query) => dbBusyRefetchInterval(query.state.error, query.state.data !== undefined),
      staleTime: 5 * 60 * 1000, // 5 min par défaut
      gcTime: 10 * 60 * 1000,
    },
  },
})

/**
 * Le rejeu s'arrête quand la requête a déjà ses données : le rechargement d'une page chargée qui échoue est
 * relancé par le seul `refetchInterval` (`dbBusyRefetchInterval`, qui garde le bandeau « Données en cours de mise à
 * jour »). Avec le rejeu en plus, chaque essai du sondage coûtait trois requêtes (l'essai et deux rejeux). `retry`
 * ne voit pas la requête : on le lie à sa clé au moment où le client bâtit les options.
 */
const defaultQueryOptions = client.defaultQueryOptions.bind(client)
client.defaultQueryOptions = ((options: Parameters<typeof defaultQueryOptions>[0]) => {
  const resolved = defaultQueryOptions(options)
  if (resolved.retry !== retryPolicy) return resolved
  const hash = resolved.queryHash
  const loaded = () => client.getQueryCache().get(hash)?.state.data !== undefined
  return { ...resolved, retry: (failureCount: number, error: DefaultError) => !loaded() && retryPolicy(failureCount, error) }
}) as typeof client.defaultQueryOptions

export const queryClient = client
