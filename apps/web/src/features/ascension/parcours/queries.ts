/**
 * Lecture de l'onglet Parcours d'Ascension : journal, note sur 12 mois, prestige, records, calendrier,
 * séries, jalons et défis du jeu, en une réponse dont les libellés sont résolus par le serveur dans la
 * langue de la requête (la langue est dans la clé). Le journal est filtré par genre (`kinds`) et borné (`limit`)
 * par le serveur ; les données déjà affichées restent à l'écran pendant la lecture de la suite.
 */
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import type { AscensionJourney } from '../types'

export function useAscensionJourney(playerSlug: string, limit: number, kinds = '') {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery<AscensionJourney>({
    queryKey: queryKeys.ascensionJourney(playerSlug, titleSlug, locale, kinds, limit),
    queryFn: () =>
      api.get<AscensionJourney>(
        `/players/${playerSlug}/ascension/journey?limit=${limit}${kinds ? `&kinds=${encodeURIComponent(kinds)}` : ''}`,
      ),
    placeholderData: keepPreviousData,
    enabled: !!playerSlug,
    staleTime: 30_000,
    retry: false,
  })
}
