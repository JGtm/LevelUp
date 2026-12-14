/**
 * coach_logic — la logique de l'onglet « Coach » : la période portée par l'adresse, les lignes de l'entonnoir, la
 * répartition de la règle d'atteignabilité et le tableau par mesure. Aucun rendu ici : les composants posent les
 * textes sur ces valeurs. Le serveur ne sert pas d'état « vues » : l'entonnoir n'en montre aucun.
 */
import type { AdminManifestKey } from '@/lib/i18n/generated/admin'
import type { CoachFunnel, CoachMeasureStat, CoachReachFilter, CoachTracking } from '@/lib/api/types'
import type { SortColumn } from '@/lib/table/useColumnSort'

export const COACH_PERIODS = ['30d', '90d', '12m'] as const
export type CoachPeriod = (typeof COACH_PERIODS)[number]
export const DEFAULT_COACH_PERIOD: CoachPeriod = '90d'

export const COACH_PERIOD_LABEL_KEY: Record<CoachPeriod, AdminManifestKey> = {
  '30d': 'admin.coach.period.30d',
  '90d': 'admin.coach.period.90d',
  '12m': 'admin.coach.period.12m',
}

/** La période portée par l'adresse ; absente ou inconnue, la période par défaut. */
export function resolveCoachPeriod(raw: unknown): CoachPeriod {
  return COACH_PERIODS.find((p) => p === raw) ?? DEFAULT_COACH_PERIOD
}

// ─── Entonnoir ───────────────────────────────────────────────────────────────

type FunnelState = keyof CoachFunnel

export interface FunnelRowSpec {
  state: FunnelState
  labelKey: AdminManifestKey
}

/** Les états qui racontent le parcours d'une proposition, de l'émission à la réussite. */
export const FUNNEL_MAIN: readonly FunnelRowSpec[] = [
  { state: 'proposed', labelKey: 'admin.coach.state.proposed' },
  { state: 'accepted', labelKey: 'admin.coach.state.accepted' },
  { state: 'succeeded', labelKey: 'admin.coach.state.succeeded' },
]

/** Les sorties sans suite, montrées à part des états du parcours. */
export const FUNNEL_REST: readonly FunnelRowSpec[] = [
  { state: 'ignored', labelKey: 'admin.coach.state.ignored' },
  { state: 'expired', labelKey: 'admin.coach.state.expired' },
  { state: 'superseded', labelKey: 'admin.coach.state.superseded' },
  { state: 'obsoleted', labelKey: 'admin.coach.state.obsoleted' },
  { state: 'pending', labelKey: 'admin.coach.state.pending' },
]

/** Borne commune des deux groupes de barres : la plus grande valeur servie (au moins 1). */
export function funnelScaleMax(funnel: CoachFunnel): number {
  const values = [...FUNNEL_MAIN, ...FUNNEL_REST].map((r) => funnel[r.state])
  return Math.max(1, ...values)
}

// ─── Règle d'atteignabilité ──────────────────────────────────────────────────

export type ReachKey = 'kept' | 'too_easy' | 'too_hard'

export interface ReachShare {
  key: ReachKey
  count: number
  /** Largeur en % de la piste, sur l'ensemble des candidates. */
  widthPct: number
}

/** Part des candidates proposées, de 0 à 1 ; `null` sans candidate. */
export function keptShare(reach: CoachReachFilter): number | null {
  return reach.candidates > 0 ? reach.kept / reach.candidates : null
}

/** Les trois parts de la piste empilée, dans l'ordre proposées, trop faciles, trop dures. */
export function reachShares(reach: CoachReachFilter): ReachShare[] {
  const pct = (n: number) => (reach.candidates > 0 ? Math.min(100, (n / reach.candidates) * 100) : 0)
  return [
    { key: 'kept', count: reach.kept, widthPct: pct(reach.kept) },
    { key: 'too_easy', count: reach.too_easy, widthPct: pct(reach.too_easy) },
    { key: 'too_hard', count: reach.too_hard, widthPct: pct(reach.too_hard) },
  ]
}

// ─── Par mesure ──────────────────────────────────────────────────────────────

export type MeasureSortKey = 'label' | 'proposed' | 'accepted' | 'ignored' | 'succeeded' | 'rate'

/** Réussite des acceptées, de 0 à 1 ; `null` quand aucune proposition n'a été acceptée. */
export function successRate(m: Pick<CoachMeasureStat, 'accepted' | 'succeeded'>): number | null {
  return m.accepted > 0 ? Math.min(1, m.succeeded / m.accepted) : null
}

export const MEASURE_SORT_COLUMNS: Record<MeasureSortKey, SortColumn<CoachMeasureStat>> = {
  label: { value: (m) => m.label, firstDir: 'asc' },
  proposed: { value: (m) => m.proposed },
  accepted: { value: (m) => m.accepted },
  ignored: { value: (m) => m.ignored },
  succeeded: { value: (m) => m.succeeded },
  rate: { value: (m) => successRate(m) },
}

/** Les mesures servies, `by_measure` pouvant être nul. */
export function measuresOf(tracking: CoachTracking): CoachMeasureStat[] {
  return tracking.by_measure ?? []
}

/** Rien à montrer : aucune proposition émise et aucune candidate sur la période. */
export function isCoachEmpty(tracking: CoachTracking): boolean {
  return (
    tracking.funnel.proposed === 0 && tracking.reach_filter.candidates === 0 && measuresOf(tracking).length === 0
  )
}
