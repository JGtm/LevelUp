/**
 * Hooks React Query — arcs Prestige.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { prestigeApi, type CreateArcBody } from '@/lib/prestige'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

export function useArcs(userId: string, titleSlug: string) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.arc.list(userId, titleSlug, locale),
    queryFn: () => prestigeApi.listArcs(userId, titleSlug),
    retry: false,
    enabled: !!userId && !!titleSlug,
  })
}

/** Crée un arc libre ; la page Progresser relit son arc en cours. */
export function useCreateArc(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateArcBody) => prestigeApi.createArc(body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.arc.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
    },
  })
}

/**
 * Abandonne un arc : il est supprimé ; avec `cascade`, ses objectifs en cours sont abandonnés (ou supprimés si
 * l'arc a moins d'une heure). Le bloc « Arc en cours » et la liste des objectifs sont relus.
 */
export function useDeleteArc(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, cascade }: { id: string; cascade: boolean }) => prestigeApi.deleteArc(id, userId, cascade),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.arc.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
    },
  })
}

/** Catalogue des arcs préconstruits du titre (titres et descriptions dans la langue de la requête). */
export function useArcPresets(userId: string, titleSlug: string, enabled = true) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.arc.presets(userId, titleSlug, locale),
    queryFn: () => prestigeApi.listArcPresets(userId, titleSlug),
    retry: false,
    enabled: enabled && !!userId && !!titleSlug,
    staleTime: 5 * 60_000, // catalogue versionné : cache long
  })
}

/** Adopte un arc préconstruit : crée l'arc et ses objectifs. */
export function useAdoptArcPreset(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (presetId: string) => prestigeApi.adoptArcPreset(presetId, userId, titleSlug),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.arc.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
    },
  })
}
