/**
 * Lecture de l'onglet Progresser d'Ascension : cap du moment, objectifs en cours, suggestions du coach
 * et arc en cours, en une réponse dont les libellés sont résolus par le serveur dans la langue de la
 * requête (la langue est dans la clé). Les mutations qui changent cette réponse (objectif créé,
 * suggestion acceptée, cap clos) invalident le préfixe `ascensionProgressAll`.
 */
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import type { AscensionProgress } from '../types'

export function useAscensionProgress(playerSlug: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery<AscensionProgress>({
    queryKey: queryKeys.ascensionProgress(playerSlug, titleSlug, locale),
    queryFn: () => api.get<AscensionProgress>(`/players/${playerSlug}/ascension/progress`),
    enabled: !!playerSlug,
    staleTime: 30_000,
    retry: false,
  })
}
