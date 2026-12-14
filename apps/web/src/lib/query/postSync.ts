/**
 * Relectures après une synchronisation terminée : ce que le serveur recalcule à partir des nouveaux matchs et
 * que les pages ne relisent pas seules (pas de relecture périodique).
 */
import type { QueryClient } from '@tanstack/react-query'
import { queryKeys } from './keys'

/** Invalide la résolution de filtres, la section Ascension (profil, progression, parcours) et l'escouade. */
export function invalidateAfterSync(queryClient: QueryClient, playerSlug: string, titleSlug: string): void {
  // Préfixe ['filters-resolve', playerSlug] : couvre les stores solo ET squad.
  queryClient.invalidateQueries({ queryKey: queryKeys.filtersResolveAll(playerSlug) })
  queryClient.invalidateQueries({ queryKey: queryKeys.ascensionAll(playerSlug, titleSlug) })
  queryClient.invalidateQueries({ queryKey: queryKeys.squad.everyChallenges })
  queryClient.invalidateQueries({ queryKey: queryKeys.squad.everyOrientation })
}
