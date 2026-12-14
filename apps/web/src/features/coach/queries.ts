/**
 * Hooks TanStack Query pour le coach_advisor (ADR 0020 Phase 10).
 *
 * - useAcceptCoachProposal(slug)    : POST /accept (mutation + invalidation)
 * - useDismissCoachProposal(slug)   : POST /dismiss (mutation + invalidation)
 */

import { useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import type {
  AcceptResponse,
  DismissResponse,
} from './types'

/**
 * Une proposition acceptée crée un objectif ou un arc : les objectifs, les arcs, le prestige et toute la section
 * Ascension (progression, parcours) se relisent. Une proposition écartée change aussi la liste du coach.
 */
function invalidateCoachChange(qc: QueryClient, playerSlug: string, titleSlug: string): void {
  qc.invalidateQueries({ queryKey: queryKeys.coachAll(playerSlug) })
  qc.invalidateQueries({ queryKey: queryKeys.challenge.listAll(playerSlug, titleSlug) })
  qc.invalidateQueries({ queryKey: queryKeys.arc.listAll(playerSlug, titleSlug) })
  qc.invalidateQueries({ queryKey: queryKeys.prestige.meAll(playerSlug) })
  qc.invalidateQueries({ queryKey: queryKeys.ascensionAll(playerSlug, titleSlug) })
}

/**
 * Accept une proposal (matérialise un challenge ou un arc via Prestige).
 * Invalide la liste après succès pour rafraîchir le statut.
 */
export function useAcceptCoachProposal(playerSlug: string) {
  const qc = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useMutation({
    mutationFn: (proposalId: string) =>
      api.post<AcceptResponse>(`/players/${playerSlug}/coach/proposals/${proposalId}/accept`),
    onSettled: () => {
      invalidateCoachChange(qc, playerSlug, titleSlug)
    },
  })
}

/**
 * Dismiss une proposal. Idempotent côté backend (no-op si déjà résolue).
 */
export function useDismissCoachProposal(playerSlug: string) {
  const qc = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useMutation({
    mutationFn: (proposalId: string) =>
      api.post<DismissResponse>(`/players/${playerSlug}/coach/proposals/${proposalId}/dismiss`),
    onSettled: () => {
      invalidateCoachChange(qc, playerSlug, titleSlug)
    },
  })
}
