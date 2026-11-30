/**
 * Lectures et écritures TanStack Query du réglage « Rejeu 3D » (application de bureau, capacité
 * `can_use_game_install`) : l'état du réglage et du jeu installé (GET /settings/replay-3d), la recherche de
 * l'installation par boutique (POST /desktop/game-install/search) et l'écriture du réglage, qui passe par
 * PATCH /settings (clé `replay_3d`), seul écrivain.
 *
 * `GameInstallSearchResult` est écrit à la main : la route de recherche n'est montée que sous la capacité et
 * n'entre donc pas dans le contrat généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts).
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import type { components } from '@/lib/api/generated'
import type { Replay3DUpdate } from '@/lib/api/types'
import { useUpdateSettings } from './queries'

export type Replay3DStatus = components['schemas']['Replay3DStatus']

/** Boutique où le jeu a été acheté, telle que la route de recherche l'attend. */
export type GameStore = 'steam' | 'xbox'

export interface GameInstallSearchResult {
  /** Boutique cherchée. */
  store: GameStore
  /** Dossiers deploy valides trouvés ; vide quand rien n'est trouvé. */
  candidates: string[]
}

/** Lecture du réglage ; ne part que sous la capacité (`enabled`). */
export function useReplay3DStatus(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.replay3d,
    queryFn: () => api.get<Replay3DStatus>('/settings/replay-3d'),
    enabled,
    staleTime: 30 * 1000,
  })
}

/** Recherche des installations d'une boutique : lue au clic seulement, jamais d'elle-même. */
export function useGameInstallSearch() {
  return useMutation({
    mutationFn: (store: GameStore) =>
      api.post<GameInstallSearchResult>('/desktop/game-install/search', { store }),
  })
}

/** Écriture partielle de `replay_3d` ; relit l'état du réglage une fois enregistrée. */
export function useReplay3DUpdate() {
  const qc = useQueryClient()
  const update = useUpdateSettings()
  return {
    isPending: update.isPending,
    mutate: (req: Replay3DUpdate, options?: { onSuccess?: () => void; onError?: (err: unknown) => void }) =>
      update.mutate(
        { replay_3d: req },
        {
          onSuccess: () => {
            void qc.invalidateQueries({ queryKey: queryKeys.replay3d })
            options?.onSuccess?.()
          },
          onError: options?.onError,
        },
      ),
  }
}
