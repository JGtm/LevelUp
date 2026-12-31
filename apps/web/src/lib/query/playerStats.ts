/**
 * Relecture des pages d'un joueur quand le périmètre de ses statistiques change (match exclu ou réintégré).
 */
import type { Query, QueryClient } from '@tanstack/react-query'

/** Données d'un match lues dans son film : l'exclusion ne les change pas, et elles pèsent lourd. */
const FILM_KEY = /^match-(replay|positions|objective-events)/

function dependsOnPlayerStats(query: Query, playerSlug: string): boolean {
  const [scope] = query.queryKey
  return query.queryKey.includes(playerSlug) && !(typeof scope === 'string' && FILM_KEY.test(scope))
}

/**
 * Marque périmée toute réponse rangée sous `playerSlug`, quelle que soit la page. Toute clé par joueur porte
 * son slug (`keys.title-slug.guard.test.ts`) : une page ajoutée plus tard est couverte sans être citée ici.
 */
export function invalidatePlayerStats(queryClient: QueryClient, playerSlug: string): void {
  void queryClient.invalidateQueries({ predicate: (query) => dependsOnPlayerStats(query, playerSlug) })
}
