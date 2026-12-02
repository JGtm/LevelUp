/**
 * Lecture TanStack Query de l'onglet « Temps forts » de Médias :
 * POST /players/{slug}/pages/highlights/query.
 */
import { keepPreviousData, useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type { HighlightsScopeQuery, HighlightsScopeResponse } from '@/lib/api/types'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import { highlightsRequestKey } from './highlightsLogic'

/** Une lecture reste fraîche une minute : le serveur garde sa liste et l'invalide à la synchronisation. */
const FRAICHEUR_MS = 60 * 1000

/**
 * Les temps forts d'une page du périmètre. `enabled` faux : la requête attend (la composition n'est pas
 * encore traduite en xuids). La page précédente reste affichée pendant la lecture de la suivante, pour que
 * le tableau ne clignote pas à chaque tri ou changement de page.
 */
export function useHighlightsScope(playerSlug: string, request: HighlightsScopeQuery, enabled: boolean) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  // Libellés de moment, de carte et de mode servis dans la langue de la requête : elle scope la clé.
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.highlightsScope(playerSlug, titleSlug, highlightsRequestKey(request), locale),
    queryFn: () => api.post<HighlightsScopeResponse>(`/players/${playerSlug}/pages/highlights/query`, request),
    enabled: !!playerSlug && enabled,
    staleTime: FRAICHEUR_MS,
    placeholderData: keepPreviousData,
  })
}
