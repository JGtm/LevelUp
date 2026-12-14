import type { components } from '@/lib/api/generated'
/**
 * Types DTO du coach_advisor (ADR 0020 Phase 9 HTTP).
 *
 * Aligné sur internal/api/handlers/coach_proposals.go proposalDTO.
 */

export type AcceptResponse = Omit<components['schemas']['AcceptResponse'], 'status'> & {
  status: 'accepted'
}

export type DismissResponse = Omit<components['schemas']['DismissResponse'], 'status'> & {
  status: 'dismissed'
}
