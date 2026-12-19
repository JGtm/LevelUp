/**
 * Lecture du suivi des propositions du coach (GET /admin/monitoring/coach-tracking) : une réponse par titre et
 * par période, libellés des mesures résolus par le serveur dans la langue de la requête (la langue est dans la clé).
 */
import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import type { CoachTracking } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import type { CoachPeriod } from './coach_logic'

export function useCoachTracking(period: CoachPeriod) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery<CoachTracking>({
    queryKey: queryKeys.adminCoachTracking(titleSlug, period, locale),
    queryFn: () =>
      api.get<CoachTracking>(
        `/admin/monitoring/coach-tracking?title=${encodeURIComponent(titleSlug)}&period=${period}`,
      ),
    staleTime: 60_000,
    retry: false,
  })
}
