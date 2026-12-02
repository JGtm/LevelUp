/**
 * Lectures et écritures TanStack Query du réglage « Rejeu 3D » (application de bureau, capacité
 * `can_use_game_install`) : l'état du réglage et du jeu installé (GET /settings/replay-3d), la recherche de
 * l'installation par boutique (POST /desktop/game-install/search) et l'écriture du réglage, qui passe par
 * PATCH /settings (clé `replay_3d`), seul écrivain.
 *
 * `GameInstallSearchResult` est écrit à la main : la route de recherche n'est montée que sous la capacité et
 * n'entre donc pas dans le contrat généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts).
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import type { Replay3DUpdate } from '@/lib/api/types'
import { useUpdateSettings } from './queries'

// Le réglage se lit aussi depuis la page de rejeu : la lecture vit dans le partagé, ré-exportée ici pour l'onglet Jeux.
export { useReplay3DStatus, type Replay3DStatus } from '@/features/_shared/replay3d/status'

/** Boutique où le jeu a été acheté, telle que la route de recherche l'attend. */
export type GameStore = 'steam' | 'xbox'

export interface GameInstallSearchResult {
  /** Boutique cherchée. */
  store: GameStore
  /** Dossiers deploy valides trouvés ; vide quand rien n'est trouvé. */
  candidates: string[]
}

/** Recherche des installations d'une boutique : lue au clic seulement, jamais d'elle-même. */
export function useGameInstallSearch() {
  return useMutation({
    mutationFn: (store: GameStore) =>
      api.post<GameInstallSearchResult>('/desktop/game-install/search', { store }),
  })
}

/**
 * Écriture partielle de `replay_3d` ; relit l'état du réglage et le bootstrap une fois enregistrée. Le serveur ouvre
 * ou ferme la scène 3D pendant le PATCH, et `can_view_replay_3d` en dépend : sans relecture du bootstrap, la vue 3D
 * resterait absente jusqu'au redémarrage de l'application.
 */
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
            void qc.invalidateQueries({ queryKey: queryKeys.bootstrap })
            options?.onSuccess?.()
          },
          onError: options?.onError,
        },
      ),
  }
}
