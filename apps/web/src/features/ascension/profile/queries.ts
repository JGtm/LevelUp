/**
 * Hooks React Query — PlayerProfile V1 (Ascension §4-§5).
 *
 * - useCampaignMutations : pause/resume/close
 * - useChangeFocus : démarrage d'un cap, qui remplace le cap ouvert (le serveur abandonne l'ancien)
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { campaignApi, type StartCampaignBody } from '@/lib/playerProfile'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

// ─── Mutations ─────────────────────────────────────────────────────────────

export function useCampaignMutations(playerSlug: string | undefined) {
  const qc = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const slug = playerSlug ?? ''
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(slug, titleSlug) })
    // Un cap clos ou abandonné entre au journal du parcours.
    qc.invalidateQueries({ queryKey: queryKeys.ascensionJourneyAll(slug, titleSlug) })
  }
  return {
    pause: useMutation({
      mutationFn: (id: string) => campaignApi.pause(slug, id),
      onSuccess: invalidate,
    }),
    resume: useMutation({
      mutationFn: (id: string) => campaignApi.resume(slug, id),
      onSuccess: invalidate,
    }),
    close: useMutation({
      mutationFn: (id: string) => campaignApi.close(slug, id),
      onSuccess: invalidate,
    }),
  }
}

/**
 * Changer de cap : un seul appel. Le serveur n'admet qu'un cap ouvert et abandonne (sans pénalité) celui qui
 * est actif ou en pause en démarrant le nouveau ; si le démarrage échoue, l'ancien cap est intact.
 */
export function useChangeFocus(playerSlug: string | undefined) {
  const qc = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const slug = playerSlug ?? ''
  return useMutation({
    mutationFn: (body: StartCampaignBody) => campaignApi.start(slug, body),
    onSettled: () => {
      qc.invalidateQueries({ queryKey: queryKeys.ascensionProgressAll(slug, titleSlug) })
      // Un cap clos ou abandonné entre au journal du parcours.
    qc.invalidateQueries({ queryKey: queryKeys.ascensionJourneyAll(slug, titleSlug) })
    },
  })
}
