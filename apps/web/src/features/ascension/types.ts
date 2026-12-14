import type { components } from '@/lib/api/generated'
/**
 * Types TypeScript miroir de l'API backend Go pour la couche progression V2.
 *
 * Source : apps/go-api/internal/api/handlers/progression.go (DTOs).
 * Convention : snake_case côté API, identique côté types pour minimiser la
 * conversion (cf. notifications/types.ts).
 */

export type StreakType =
  | 'daily_play'
  | 'daily_perf'
  | 'weekly_play'
  | 'weekly_kda_threshold'

export type StreakStatus = 'active' | 'paused' | 'broken'

export interface Streak {
  id: string
  type: StreakType
  started_at: string // ISO timestamp UTC
  current_length: number
  best_length: number
  last_increment_at?: string | null
  threshold?: number | null
  shields_used: number
  shields_available: number
  status: StreakStatus
  broken_at?: string | null
  pp_multiplier: number // calculé serveur
}

export interface StreaksResponse {
  items: Streak[]
}

// ── Calendrier d'activité ────────────────────────────────────────────────────

/** Un jour joué (>= 1 match). Les jours vides sont omis par le backend. */
export type ActivityDay = components['schemas']['ActivityDay']

// ── Profil par dimensions (onglet Profil) ────────────────────────────────────

export type AscensionMeasure = components['schemas']['AscensionMeasure']

export type AscensionDimension = components['schemas']['AscensionDimension']

export type AscensionHighlight = components['schemas']['AscensionHighlight']

export type AscensionNextTier = components['schemas']['AscensionNextTier']

export type AscensionContext = components['schemas']['AscensionContext']

export type AscensionSessionPoint = components['schemas']['AscensionSessionPoint']

export type AscensionScopeCounts = components['schemas']['AscensionScopeCounts']

export type AscensionDimensionHistory = components['schemas']['AscensionDimensionHistory']

export type AscensionHistoryPoint = components['schemas']['AscensionHistoryPoint']

export type AscensionWeaponRange = components['schemas']['AscensionWeaponRange']

export type AscensionRankedTier = components['schemas']['AscensionRankedTier']

/** Réponse de `GET /players/{slug}/ascension/profile`. */
export type AscensionProfile = components['schemas']['AscensionProfile']

// ── Progression (onglet Progresser) ──────────────────────────────────────────

export type AscensionProgress = components['schemas']['AscensionProgress']

export type AscensionFocus = components['schemas']['AscensionFocus']

export type AscensionObjective = components['schemas']['AscensionObjective']

export type AscensionProposal = components['schemas']['AscensionProposal']

export type AscensionArc = components['schemas']['AscensionArc']

export type AscensionArcStep = components['schemas']['AscensionArcStep']

// ── Parcours (onglet Parcours) ───────────────────────────────────────────────

export type AscensionJourney = components['schemas']['AscensionJourney']

export type AscensionJourneyEvent = components['schemas']['AscensionJourneyEvent']

export type AscensionJourneyPrestige = components['schemas']['AscensionJourneyPrestige']

export type AscensionJourneyWeek = components['schemas']['AscensionJourneyWeek']

export type AscensionJourneyGameWeek = components['schemas']['AscensionJourneyGameWeek']

export type AscensionJourneyRecord = components['schemas']['AscensionJourneyRecord']

export type AscensionJourneyStreak = components['schemas']['AscensionJourneyStreak']

export type AscensionJourneyMilestone = components['schemas']['AscensionJourneyMilestone']
