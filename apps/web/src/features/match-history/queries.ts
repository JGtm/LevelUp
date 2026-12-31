/**
 * Queries TanStack Query — Match History mutations.
 *
 * Endpoints :
 *   PATCH /players/{slug}/matches/{matchId}/exclusion  → 204
 *   PATCH /players/{slug}/matches/{matchId}/favorite   → MatchFavoriteResponse
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, type ApiError } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { invalidatePlayerStats } from '@/lib/query/playerStats'
import { useAppShellStore } from '@/stores/appShellStore'
import { patchFavoriteFlag } from '@/lib/home-tiles/homeTiles.logic'

import type { components } from '@/lib/api/generated'
interface SetExclusionVars {
  matchId: string
  excluded: boolean
}

export type MatchFavoriteResponse = components['schemas']['MatchFavoriteResponse']

/** Vrai quand le serveur a refusé la demande (4xx) : rien n'a été écrit. */
function isRefusal(error: unknown): boolean {
  const status = (error as Partial<ApiError> | null)?.status
  return status !== undefined && status >= 400 && status < 500
}

/**
 * useSetMatchExclusion — marque/démarque un match comme non pertinent.
 *
 * Côté backend : l'endpoint déclenche un recompute synchrone perf_score + LUSR
 * (cf. sync.MatchRecomputer) → la réponse 204 arrive après plusieurs secondes
 * sur un gros joueur. L'appelant doit s'appuyer sur `isPending` pour bloquer
 * l'UI le temps du recompute.
 *
 * Erreurs typées remontées au caller via `onError` :
 *   - 422 `ranked_not_excludable` → match classé non excluable
 *   - 404 `match_not_found`        → match absent du registre
 *
 * Le match entre ou sort de toutes les statistiques du joueur : toutes ses pages sont relues
 * (`invalidatePlayerStats`), la vue du match comprise. Le serveur enregistre l'état avant le recalcul : un échec
 * en cours de recalcul (erreur 5xx, connexion coupée) relit aussi les pages ; un refus (4xx) n'a rien changé.
 */
export function useSetMatchExclusion(playerSlug: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ matchId, excluded }: SetExclusionVars) =>
      api.patch<void>(
        `/players/${playerSlug}/matches/${matchId}/exclusion`,
        { excluded },
      ),
    onSettled: (_data, error) => {
      if (!isRefusal(error)) invalidatePlayerStats(queryClient, playerSlug)
    },
  })
}

/**
 * useSetMatchFavorite — bascule l'état favori d'un match depuis la Home.
 * La tuile change sur place dans les réponses de l'accueil déjà en cache (tête et pages : aucun
 * rechargement), seule la liste des favoris est rechargée (son contenu change), et l'historique
 * Explorer est invalidé.
 */
export function useSetMatchFavorite(playerSlug: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ matchId, favorite }: { matchId: string; favorite: boolean }) =>
      api.patch<MatchFavoriteResponse>(
        `/players/${playerSlug}/matches/${matchId}/favorite`,
        { favorited: favorite },
      ),
    onSuccess: (_data, { matchId, favorite }) => {
      const { currentTitleSlug, locale } = useAppShellStore.getState()
      queryClient.setQueriesData({ queryKey: queryKeys.homeAll(playerSlug) }, (old) =>
        patchFavoriteFlag(old, matchId, favorite),
      )
      void queryClient.invalidateQueries({
        queryKey: queryKeys.homeFavorites(playerSlug, currentTitleSlug, locale),
      })
      void queryClient.invalidateQueries({ queryKey: queryKeys.matchHistoryAll(playerSlug) })
    },
  })
}
