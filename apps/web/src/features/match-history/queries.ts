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
import { refreshAfterScoreRecompute } from '@/lib/query/scoreRecompute'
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
 * Le serveur répond dès l'état enregistré ; il recalcule ensuite les notes du joueur en tâche de fond.
 *
 * Erreurs typées remontées au caller via `onError` :
 *   - 422 `ranked_not_excludable` → match classé non excluable
 *   - 404 `match_not_found`        → match absent du registre
 *
 * Le match entre ou sort de toutes les statistiques du joueur : toutes ses pages sont relues
 * (`invalidatePlayerStats`), la vue du match comprise, tout de suite puis à la fin du recalcul
 * (`refreshAfterScoreRecompute`). Une réponse perdue (erreur 5xx, connexion coupée) relit aussi les pages : l'état a
 * pu être enregistré ; un refus (4xx) n'a rien changé.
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
      if (isRefusal(error)) return
      invalidatePlayerStats(queryClient, playerSlug)
      void refreshAfterScoreRecompute(queryClient, playerSlug)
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
