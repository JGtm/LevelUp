/**
 * Hooks React Query — Prestige (PP, niveau, templates).
 */
import { useQuery } from '@tanstack/react-query'
import { prestigeApi } from '@/lib/prestige'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

function myPrestigeOptions(userId: string, titleSlug?: string) {
  return {
    queryKey: queryKeys.prestige.me(userId, titleSlug),
    queryFn: () => prestigeApi.getMyPrestige(userId, titleSlug),
    retry: false,
    enabled: !!userId,
  }
}

export function useMyPrestige(userId: string, titleSlug?: string) {
  return useQuery(myPrestigeOptions(userId, titleSlug))
}

export function useSuggestedTemplates(userId: string, titleSlug: string, count = 3) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.prestige.templates(userId, titleSlug, locale),
    queryFn: () => prestigeApi.suggestTemplates(userId, titleSlug, count),
    retry: false,
    enabled: !!userId && !!titleSlug,
  })
}
