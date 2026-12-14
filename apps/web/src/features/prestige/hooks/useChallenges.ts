/**
 * Hooks React Query — défis Prestige.
 *
 * Référence : Phase 5 du plan IMPL_PRESTIGE.md.
 * Centralise les queries (cache + refetch) et mutations (CRUD défis).
 */
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { prestigeApi, type CreateChallengeBody } from '@/lib/prestige'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

// ─── Queries ───

/** `staleTime` : fraîcheur propre à l'appelant (l'Accueil relit plus souvent que le défaut). */
export function useChallenges(userId: string, titleSlug: string, { staleTime }: { staleTime?: number } = {}) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.challenge.list(userId, titleSlug, locale),
    queryFn: () => prestigeApi.listActiveChallenges(userId, titleSlug),
    retry: false,
    ...(staleTime !== undefined && { staleTime }),
    enabled: !!userId && !!titleSlug,
  })
}

// ─── Mutations ───

export function useCreateChallenge(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateChallengeBody) => prestigeApi.createChallenge(body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.prestige.meAll(userId) })
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
    },
  })
}

export function useAbandonChallenge(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => prestigeApi.abandonChallenge(id, userId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(userId, titleSlug) })
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
    },
  })
}

/**
 * usePilotMode — activer ou désactiver le mode pilote (le coach attribue les objectifs sans validation).
 * L'état n'est pas stocké côté serveur : il se lit sur la présence d'objectifs de source «pilot_mode» dans
 * la progression. Les deux mutations rafraîchissent donc les défis, les points et la progression.
 */
export function usePilotMode(userId: string, titleSlug: string) {
  const qc = useQueryClient()
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(userId, titleSlug) })
    qc.invalidateQueries({ queryKey: queryKeys.prestige.meAll(userId) })
    qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(userId, titleSlug) })
  }
  const enable = useMutation({
    mutationKey: queryKeys.prestige.pilotMode(userId, titleSlug),
    mutationFn: () => prestigeApi.enablePilotMode(userId, titleSlug),
    onSuccess: invalidate,
  })
  const disable = useMutation({
    mutationKey: queryKeys.prestige.pilotMode(userId, titleSlug),
    mutationFn: () => prestigeApi.disablePilotMode(userId, titleSlug),
    onSuccess: invalidate,
  })
  return { enable, disable }
}
