/**
 * TanStack Query hooks pour la couche progression V2 (Ascension).
 *
 * Polling : modéré (60s sur badge + dashboard). Refetch on focus actif.
 * Cf. queryKeys.progressionStreaks dans @/lib/query/keys.
 */
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import type { StreaksResponse } from './types'

/** Liste des streaks (active + historique). */
export function useStreaks(playerSlug: string, enabled = true) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery<StreaksResponse>({
    queryKey: queryKeys.progressionStreaks(playerSlug, titleSlug),
    queryFn: () =>
      api.get<StreaksResponse>(`/players/${playerSlug}/streaks`),
    enabled: !!playerSlug && enabled,
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
    staleTime: 30_000,
  })
}
