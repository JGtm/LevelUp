/**
 * Queries TanStack Query — Timeseries (Slice 3B).
 */
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import type {
  FilterContextInput,
  PrecisionSeries,
  TimeseriesPageResponse,
  TimeseriesQueryRequest,
} from '@/lib/api/types'

export function useTimeseriesPage(
  playerSlug: string,
  request: TimeseriesQueryRequest,
  filterHash: string,
) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  // Les noms de cartes et d armes sont servis dans la langue de la requête : la locale scope la clé.
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.timeseries(playerSlug, titleSlug, filterHash, locale),
    queryFn: ({ signal }) =>
      api.post<TimeseriesPageResponse>(
        `/players/${playerSlug}/pages/timeseries`,
        request,
        undefined,
        { signal },
      ),
    enabled: !!playerSlug,
    staleTime: 5 * 60 * 1000,
  })
}

/**
 * Série « Précision » d'une arme : la même page, demandée avec `precision_weapon`, dont seule la série est
 * gardée. « Toutes armes » (identifiant vide) est déjà dans la réponse de la page : pas de requête. Pendant
 * le chargement d'une autre arme, la série précédente reste affichée (`isPlaceholderData`).
 */
export function useTimeseriesPrecisionSeries(
  playerSlug: string,
  filters: FilterContextInput,
  filterHash: string,
  weaponId: string,
) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.timeseriesPrecision(playerSlug, titleSlug, filterHash, weaponId, locale),
    queryFn: ({ signal }) =>
      api.post<TimeseriesPageResponse>(
        `/players/${playerSlug}/pages/timeseries`,
        { filters, precision_weapon: weaponId } satisfies TimeseriesQueryRequest,
        undefined,
        { signal },
      ),
    select: (page): PrecisionSeries | undefined => page.precision_series,
    enabled: !!playerSlug && weaponId !== '',
    placeholderData: keepPreviousData,
    staleTime: 5 * 60 * 1000,
  })
}
