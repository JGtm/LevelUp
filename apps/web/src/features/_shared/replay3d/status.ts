/**
 * Le réglage « Rejeu 3D » et l'état de l'installation du jeu (GET /settings/replay-3d), lus par l'onglet Jeux
 * des réglages et par la page de rejeu, qui n'ont pas le droit de s'importer l'un l'autre. La route n'est lue
 * que sous la capacité de déploiement `can_use_game_install` (`enabled`).
 */
import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type { components } from '@/lib/api/generated'
import { queryKeys } from '@/lib/query/keys'

export type Replay3DStatus = components['schemas']['Replay3DStatus']

/** Lecture du réglage ; ne part que sous la capacité (`enabled`). */
export function useReplay3DStatus(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.replay3d,
    queryFn: () => api.get<Replay3DStatus>('/settings/replay-3d'),
    enabled,
    staleTime: 30 * 1000,
  })
}
