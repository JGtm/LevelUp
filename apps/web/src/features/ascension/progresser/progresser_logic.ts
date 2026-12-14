/**
 * Logique pure de l'onglet Progresser d'Ascension : valeurs du cap du moment, lignes d'objectifs
 * (rapport à la cible, échéance, rythme), portée d'une suggestion et avancement de l'arc. Les composants
 * ne font que poser ce que ce module calcule ; les libellés (objectif, rythme, suggestion, arc) arrivent
 * résolus par le serveur et ne sont jamais recomposés ici.
 */
import type { LineMarksPoint, LineMarksReference } from '@/components/charts/lineMarksOption'
import type { SemanticToken } from '@/lib/accessibility'
import { formatValue } from '../format'
import type { AscensionProgresserManifestKey } from '@/lib/i18n/generated/ascension_progresser'
import type { AscensionProfilManifestKey } from '@/lib/i18n/generated/ascension_profil'
import type { ProfileManifestKey } from '@/lib/i18n/generated/profile'
import type { StartCampaignBody } from '@/lib/playerProfile'
import type { CreateArcBody, PilotModeAttribution } from '@/lib/prestige'
import type {
  AscensionArc,
  AscensionArcStep,
  AscensionFocus,
  AscensionObjective,
  AscensionProfile,
  AscensionProposal,
} from '../types'
import { DEFAULT_SCOPE, SCOPE_KEYS, type ScopeKey } from '../profil/scope_logic'

const DAY_MS = 86_400_000

// ─── Libellés rangés dans les manifests ──────────────────────────────────────

const TIER_KEYS = {
  normal: 'profile.tier.normal',
  heroic: 'profile.tier.heroic',
  legendary: 'profile.tier.legendary',
  mythic: 'profile.tier.mythic',
} as const satisfies Record<string, ProfileManifestKey>

/** Clé du libellé d'un palier de difficulté ; `null` pour un palier que le manifest ne connaît pas. */
export function tierManifestKey(tier: string): ProfileManifestKey | null {
  return Object.prototype.hasOwnProperty.call(TIER_KEYS, tier) ? TIER_KEYS[tier as keyof typeof TIER_KEYS] : null
}

const SOURCE_KEYS = {
  coach: 'ascension_progresser.objectives.source_coach',
  arc: 'ascension_progresser.objectives.source_arc',
  pilot_mode: 'ascension_progresser.objectives.source_pilot',
  user: 'ascension_progresser.objectives.source_user',
} as const

/** Clé du libellé de la source d'un objectif ; une source inconnue se range avec les objectifs libres. */
export function sourceManifestKey(source: string): AscensionProgresserManifestKey {
  return Object.prototype.hasOwnProperty.call(SOURCE_KEYS, source)
    ? SOURCE_KEYS[source as keyof typeof SOURCE_KEYS]
    : SOURCE_KEYS.user
}

// ─── Cap du moment ───────────────────────────────────────────────────────────

export interface FocusModel {
  points: LineMarksPoint[]
  references: LineMarksReference[]
  startText: string | null
  currentText: string | null
  target: FocusTargetModel | null
}

export interface FocusLabels {
  start: string
  point: (n: number) => string
}

/**
 * Cible du cap : l'objectif du coach accepté sur la dimension. Elle est dans l'unité de la mesure de l'objectif, pas
 * sur l'échelle de 0 à 100 de la dimension : elle se lit à part, jamais en repère de la courbe.
 */
export interface FocusTargetModel {
  label: string
  valueText: string
  targetText: string
  ratio: number
}

export function buildFocusTarget(focus: Pick<AscensionFocus, 'target'>, intlTag: string): FocusTargetModel | null {
  const t = focus.target
  if (!t) return null
  return {
    label: t.label,
    valueText: formatValue(t.value, intlTag),
    targetText: formatValue(t.target, intlTag),
    ratio: objectiveRatio(t.direction, t.value, t.target),
  }
}

/** Courbe et repères du cap : la série lissée, le niveau de départ et la cible quand ils sont mesurés. */
export function buildFocusModel(focus: AscensionFocus, intlTag: string, labels: FocusLabels): FocusModel {
  const series = focus.series ?? []
  const text = (v: number | undefined) => (v == null ? null : formatValue(v, intlTag))
  const references: LineMarksReference[] = []
  if (focus.start != null) references.push({ value: focus.start, token: 'zone-neutral', dashed: true, name: labels.start })
  return {
    points: series.map((value, i) => ({
      label: String(i + 1),
      value,
      tooltip: [`${labels.point(i + 1)} : ${formatValue(value, intlTag)}`],
    })),
    references,
    startText: text(focus.start),
    currentText: text(focus.current),
    target: buildFocusTarget(focus, intlTag),
  }
}

// ─── Objectifs en cours ──────────────────────────────────────────────────────

export interface ObjectiveRow {
  id: string
  label: string
  /** Sens de la cible : « at_most » quand moins est mieux (la valeur doit passer sous la cible). */
  direction: AscensionObjective['direction']
  /** Part de la cible atteinte, de 0 à 1. */
  ratio: number
  reached: boolean
  valueText: string
  targetText: string
  paceState: AscensionObjective['pace']['state']
  paceLabel: string
  /** Jours entiers avant l'échéance ; `null` sans échéance. */
  daysLeft: number | null
  expired: boolean
  /** Un objectif d'arc se retire avec son arc, pas seul. */
  abandonable: boolean
  source: string
  tier: string
  points: number
}

/**
 * Part de la cible atteinte, de 0 à 1. « Au moins » : valeur / cible. « Au plus » : cible / valeur, 1 dès que la
 * valeur est sous la cible. Une valeur nulle veut dire « pas encore mesuré » : aucun avancement, dans les deux
 * sens (même règle que le serveur).
 */
export function objectiveRatio(direction: AscensionObjective['direction'], value: number, target: number): number {
  if (target <= 0 || value <= 0) return 0
  const part = direction === 'at_most' ? target / value : value / target
  return Math.min(1, Math.max(0, part))
}

export function buildObjectiveRows(objectives: readonly AscensionObjective[], now: Date, intlTag: string): ObjectiveRow[] {
  return objectives.map((o) => {
    const ratio = objectiveRatio(o.direction, o.value, o.target)
    const left = o.expires_at ? new Date(o.expires_at).getTime() - now.getTime() : null
    return {
      id: o.id,
      label: o.label,
      direction: o.direction,
      ratio,
      reached: o.pace.state === 'reached' || ratio >= 1,
      valueText: formatValue(o.value, intlTag),
      targetText: formatValue(o.target, intlTag),
      paceState: o.pace.state,
      paceLabel: o.pace.label,
      daysLeft: left == null ? null : Math.max(0, Math.floor(left / DAY_MS)),
      expired: left != null && left < 0,
      abandonable: o.source !== 'arc',
      source: o.source,
      tier: o.tier,
      points: o.points,
    }
  })
}

/** Teinte de la barre d'un objectif selon son rythme : atteint et dans les temps en vert, en retard en alerte. */
export function paceToken(state: AscensionObjective['pace']['state']): SemanticToken {
  switch (state) {
    case 'reached':
    case 'on_track':
      return 'success'
    case 'behind':
      return 'warning'
    default:
      return 'chart-series-1'
  }
}

// ─── Suggestions du coach ────────────────────────────────────────────────────

/** Portée « atteinte H fois sur N » ; `null` pour une suggestion écrite avant la preuve de portée. */
export function reachOf(p: AscensionProposal): { hits: number; of: number } | null {
  return p.reach && p.reach.of > 0 ? { hits: p.reach.hits, of: p.reach.of } : null
}

// ─── Arc en cours ────────────────────────────────────────────────────────────

const STEP_STATUS_KEYS = {
  done: 'ascension_progresser.arc.status_done',
  current: 'ascension_progresser.arc.status_current',
  upcoming: 'ascension_progresser.arc.status_upcoming',
  missed: 'ascension_progresser.arc.status_missed',
} as const satisfies Record<AscensionArcStep['status'], AscensionProgresserManifestKey>

export function stepStatusKey(status: AscensionArcStep['status']): AscensionProgresserManifestKey {
  return STEP_STATUS_KEYS[status]
}

/** Rang (à partir de 1) de l'étape en cours, à défaut le nombre d'étapes terminées ; 0 sans étape. */
export function arcStepNumber(arc: AscensionArc): { n: number; total: number } {
  const steps = arc.steps ?? []
  const current = steps.findIndex((s) => s.status === 'current')
  if (current >= 0) return { n: current + 1, total: steps.length }
  return { n: steps.filter((s) => s.status === 'done').length, total: steps.length }
}

/**
 * Ce que le bloc « Arc en cours » montre : `none` sans arc (choisir ou créer), `free` pour un arc sans
 * aucune étape (arc libre tout juste créé), `running` quand l'arc a des étapes.
 */
export function arcView(arc: AscensionArc | undefined): 'none' | 'free' | 'running' {
  if (!arc) return 'none'
  return (arc.steps ?? []).length === 0 ? 'free' : 'running'
}

/**
 * Rattachement d'un objectif neuf à l'arc : l'arc et le rang de la nouvelle étape, le plus grand rang existant plus
 * un (le premier rang est 1). Le nombre d'étapes ne sert pas de rang : une étape retirée laisse un trou et la
 * nouvelle étape aurait le rang d'une autre.
 */
export function newArcStepTarget(arc: Pick<AscensionArc, 'id' | 'steps'>): { arcId: string; position: number } {
  const last = (arc.steps ?? []).reduce((max, s) => Math.max(max, s.position), 0)
  return { arcId: arc.id, position: last + 1 }
}

/** Vrai quand l'arc a au moins un objectif en cours (étape en cours ou à venir) : seul cas où l'abandon
 *  propose de garder les objectifs. */
export function arcHasOpenObjective(arc: Pick<AscensionArc, 'steps'>): boolean {
  return (arc.steps ?? []).some((s) => s.status === 'current' || s.status === 'upcoming')
}

/** Arguments de l'abandon d'un arc : l'arc est supprimé ; `cascade` abandonne ses objectifs en cours, sinon
 *  (`keep`) ils sont détachés et redeviennent des objectifs libres. */
export function abandonArcArgs(arc: Pick<AscensionArc, 'id'>, keep = false): { id: string; cascade: boolean } {
  return { id: arc.id, cascade: !keep }
}

// ─── Changer de cap ──────────────────────────────────────────────────────────

/** Sélections de matchs sur lesquelles un cap peut être mesuré : celles du profil ; `all` est le défaut du serveur. */
export const FOCUS_SCOPES = SCOPE_KEYS

export type FocusScope = ScopeKey

export const DEFAULT_FOCUS_SCOPE: FocusScope = DEFAULT_SCOPE

/** Clé du libellé d'une sélection de matchs, rangé avec celles du profil. */
export function scopeLabelKey(scope: FocusScope): AscensionProfilManifestKey {
  return `ascension_profil.scope.${scope}` as AscensionProfilManifestKey
}

/**
 * Dimensions que le cap peut viser : celles du profil qui ont une position mesurée, libellés résolus par le serveur.
 * Une dimension sans position (aucune de ses mesures n'a de comparaison) est absente, comme au Profil : le serveur
 * refuse d'ailleurs un cap sur elle.
 */
export function focusDimensions(profile: Pick<AscensionProfile, 'dimensions'> | undefined): { key: string; label: string }[] {
  return (profile?.dimensions ?? []).filter((d) => d.position != null).map((d) => ({ key: d.key, label: d.label }))
}

/** Ce que montre la fenêtre « Changer de cap » : la lecture du profil, son échec, un profil sans dimension mesurée, ou le choix. */
export function focusChangeState(
  query: { isPending: boolean; isError: boolean },
  offered: readonly unknown[],
): 'loading' | 'error' | 'none' | 'ready' {
  if (query.isError) return 'error'
  if (query.isPending) return 'loading'
  return offered.length === 0 ? 'none' : 'ready'
}

const START_ERROR_KEYS = {
  dimension_without_measure: 'ascension_progresser.focus.change_no_measure',
  db_busy: 'ascension_progresser.focus.change_busy',
} as const satisfies Record<string, AscensionProgresserManifestKey>

/** Clé du message d'un démarrage de cap refusé, selon le code machine du serveur ; générique pour tout autre. */
export function focusStartErrorKey(code: string | undefined): AscensionProgresserManifestKey {
  return code !== undefined && Object.prototype.hasOwnProperty.call(START_ERROR_KEYS, code)
    ? START_ERROR_KEYS[code as keyof typeof START_ERROR_KEYS]
    : 'ascension_progresser.focus.change_error'
}

/** Corps du démarrage d'un cap ; `null` quand la dimension choisie n'est pas offerte. */
export function buildFocusChange(
  choice: string,
  scope: FocusScope,
  offered: readonly { key: string }[],
): StartCampaignBody | null {
  if (!offered.some((d) => d.key === choice)) return null
  return { axis: choice, playlist_group: scope }
}

// ─── Mode pilote ─────────────────────────────────────────────────────────────

/**
 * Le mode pilote n'a rien attribué : ni objectif quotidien ni objectif hebdomadaire imposé n'a été créé (ils existent
 * déjà), l'interrupteur retombe et le joueur doit en savoir la raison.
 */
export function pilotAssignedNothing(attribution: Pick<PilotModeAttribution, 'daily' | 'weekly_forced'> | null | undefined): boolean {
  return !attribution?.daily && !attribution?.weekly_forced
}

/** Le mode pilote est actif quand au moins un objectif en cours vient de lui (l'état n'est pas stocké ailleurs). */
export function isPilotActive(objectives: readonly Pick<AscensionObjective, 'source'>[]): boolean {
  return objectives.some((o) => o.source === 'pilot_mode')
}

// ─── Création d'un arc ───────────────────────────────────────────────────────

export const ARC_TITLE_MAX = 128
export const ARC_DESCRIPTION_MAX = 280

/** Corps de la création d'un arc libre ; `null` sans titre. */
export function buildArcBody(
  userId: string,
  titleSlug: string,
  title: string,
  description: string,
): CreateArcBody | null {
  const trimmed = title.trim()
  if (!trimmed) return null
  return { user_id: userId, title_slug: titleSlug, title: trimmed, description: description.trim() || undefined }
}
