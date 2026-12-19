/**
 * Logique pure de l'onglet Parcours d'Ascension : événement visé par l'adresse, filtre du journal,
 * courbe de note avec ses repères, barres de prestige et de défis du jeu par semaine, records, séries et
 * jalons. Les composants ne font que poser ce que ce module calcule ; les libellés d'événement, de
 * record et de jalon arrivent résolus par le serveur et ne sont jamais recomposés ici.
 */
import type { ChartLegendShape } from '@/components/charts/ChartLegend'
import type { LineMarksMark, LineMarksPoint, LineMarksShape } from '@/components/charts/lineMarksOption'
import type { WeeklySeries } from '@/components/charts/weeklyBarsOption'
import type { SemanticToken } from '@/lib/accessibility'
import { formatDate } from '@/lib/formatters'
import type { AscensionParcoursManifestKey } from '@/lib/i18n/generated/ascension_parcours'
import type {
  AscensionJourneyEvent,
  AscensionJourneyGameWeek,
  AscensionJourneyMilestone,
  AscensionJourneyPrestige,
  AscensionJourneyRecord,
  AscensionJourneyStreak,
  AscensionJourneyWeek,
} from '../types'

const DAY_MS = 86_400_000
const SHORT_DATE: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short', timeZone: 'UTC' }

/** Date courte d'un jour UTC `AAAA-MM-JJ` ou d'un instant ISO (« 12 déc. »). */
export function shortDate(value: string, intlTag: string): string {
  return formatDate(value.length === 10 ? `${value}T00:00:00Z` : value, intlTag, SHORT_DATE)
}

// ─── Genres d'événement et filtre du journal ─────────────────────────────────

export const EVENT_KINDS = ['objectif', 'arc', 'record', 'jalon', 'serie', 'palier', 'defi', 'niveau', 'cap'] as const
export type EventKind = (typeof EVENT_KINDS)[number]
export type JournalFilter = 'all' | EventKind

const KIND_LABEL_KEYS = {
  objectif: 'ascension_parcours.journal.kind_objectif',
  arc: 'ascension_parcours.journal.kind_arc',
  record: 'ascension_parcours.journal.kind_record',
  jalon: 'ascension_parcours.journal.kind_jalon',
  serie: 'ascension_parcours.journal.kind_serie',
  palier: 'ascension_parcours.journal.kind_palier',
  defi: 'ascension_parcours.journal.kind_defi',
  niveau: 'ascension_parcours.journal.kind_niveau',
  cap: 'ascension_parcours.journal.kind_cap',
} as const satisfies Record<EventKind, AscensionParcoursManifestKey>

export function isEventKind(value: string): value is EventKind {
  return (EVENT_KINDS as readonly string[]).includes(value)
}

/** Clé du libellé d'un genre ; un genre que le client ne connaît pas se range avec les objectifs. */
export function kindLabelKey(kind: string): AscensionParcoursManifestKey {
  return isEventKind(kind) ? KIND_LABEL_KEYS[kind] : KIND_LABEL_KEYS.objectif
}

/** Événement visé par l'adresse : `<genre>` ou `<genre>:<identifiant>`. */
export interface TargetEvent {
  kind: string
  id: string | null
}

export function parseTargetEvent(raw: string | undefined): TargetEvent | null {
  if (!raw) return null
  const cut = raw.indexOf(':')
  const kind = (cut < 0 ? raw : raw.slice(0, cut)).trim()
  if (kind === '') return null
  const id = cut < 0 ? '' : raw.slice(cut + 1).trim()
  return { kind, id: id === '' ? null : id }
}

/**
 * L'événement visé quand l'adresse vient d'une ancienne notification : `selectedObjectiveId` désigne un
 * objectif, `selectedChallengeId` un défi du jeu terminé (genre `defi`, sans ligne propre).
 */
export function targetFromSearch(search: {
  evenement?: string
  selectedObjectiveId?: string
  selectedChallengeId?: string
}): TargetEvent | null {
  const direct = parseTargetEvent(search.evenement)
  if (direct) return direct
  if (search.selectedObjectiveId) return { kind: 'objectif', id: search.selectedObjectiveId }
  if (search.selectedChallengeId) return { kind: 'defi', id: null }
  return null
}

/** Filtre initial du journal : le genre visé, quand l'adresse ne désigne pas une ligne précise. */
export function initialFilter(target: TargetEvent | null): JournalFilter {
  return target && target.id == null && isEventKind(target.kind) ? target.kind : 'all'
}

/**
 * Filtre que la cible impose au journal : un genre seul se filtre sur ce genre ; une ligne précise se cherche
 * parmi tous les genres (le journal peut la ranger sous un autre genre que celui de la notification) ;
 * `null` sans cible, le filtre choisi est alors conservé.
 */
export function filterForTarget(target: TargetEvent | null): JournalFilter | null {
  return target ? initialFilter(target) : null
}

/** Paramètre `kinds` envoyé au serveur pour un filtre : vide pour tous les genres. */
export function journalKinds(filter: JournalFilter): string {
  return filter === 'all' ? '' : filter
}

export function filterEvents(events: readonly AscensionJourneyEvent[], filter: JournalFilter): AscensionJourneyEvent[] {
  return filter === 'all' ? [...events] : events.filter((e) => e.kind === filter)
}

/**
 * Genres sous lesquels le journal peut ranger la ligne qu'une cible de genre `kind` désigne : la réussite d'un
 * objectif qui est l'étape d'un arc s'écrit `objectif:<id>` dans la notification et figure au journal sous le
 * genre `arc`, avec l'identifiant de l'objectif.
 */
const TARGET_KIND_ALIASES: Record<string, readonly string[]> = { objectif: ['objectif', 'arc'] }

/** La ligne du journal que l'adresse désigne ; `null` sans identifiant ou sans ligne correspondante. */
export function findTargetEvent(events: readonly AscensionJourneyEvent[], target: TargetEvent | null): AscensionJourneyEvent | null {
  if (!target || target.id == null) return null
  const kinds = TARGET_KIND_ALIASES[target.kind] ?? [target.kind]
  return events.find((e) => kinds.includes(e.kind) && e.id === target.id) ?? null
}

/**
 * Le bloc que l'adresse vise faute de ligne : les défis du jeu (genre seul), ou le bloc Prestige quand le
 * niveau visé n'a pas de ligne dans le journal chargé.
 */
export type TargetBlock = 'game' | 'prestige'
export function targetBlock(target: TargetEvent | null, events: readonly AscensionJourneyEvent[]): TargetBlock | null {
  if (!target) return null
  if (target.kind === 'defi' && target.id == null) return 'game'
  if (target.kind === 'niveau' && findTargetEvent(events, target) == null) return 'prestige'
  return null
}

// ─── Note sur 12 mois et repères ─────────────────────────────────────────────

/** Genres posés en repère sur la courbe de note, avec leur jeton de couleur. */
export const RATING_MARK_TOKENS: Partial<Record<EventKind, SemanticToken>> = {
  record: 'warning',
  arc: 'compare-b',
  palier: 'success',
}

/** Forme de chaque genre posé en repère : le genre se lit sans la couleur. */
export const RATING_MARK_SHAPES: Record<'record' | 'arc' | 'palier', LineMarksShape> = {
  record: 'diamond',
  arc: 'triangle',
  palier: 'rect',
}

/** Forme de la pastille de légende d'un genre posé en repère : celle du repère sur la courbe. */
export function markLegendShape(kind: EventKind): ChartLegendShape {
  const shape = RATING_MARK_SHAPES[kind as keyof typeof RATING_MARK_SHAPES]
  return shape === 'rect' ? 'square' : (shape ?? 'circle')
}

export interface RatingModel {
  points: LineMarksPoint[]
  marks: LineMarksMark[]
  /** Genres réellement posés, pour la légende. */
  markKinds: EventKind[]
}

/**
 * Courbe de note et événements : chaque événement de genre marqué se pose sur le dernier point de note
 * qui le précède ou le date ; un événement antérieur à la courbe n'est pas posé.
 */
export function buildRatingModel(
  rating: readonly { date: string; value: number }[],
  events: readonly AscensionJourneyEvent[],
  intlTag: string,
  tooltipValue: (date: string, value: number) => string,
): RatingModel {
  const points = rating.map((p) => ({
    label: shortDate(p.date, intlTag),
    value: p.value,
    tooltip: [tooltipValue(shortDate(p.date, intlTag), p.value)],
  }))
  const marks: LineMarksMark[] = []
  const kinds = new Set<EventKind>()
  for (const e of events) {
    if (!isEventKind(e.kind)) continue
    const token = RATING_MARK_TOKENS[e.kind]
    if (!token) continue
    const day = e.date.slice(0, 10)
    let index = -1
    for (let i = 0; i < rating.length; i++) {
      if (rating[i].date <= day) index = i
      else break
    }
    if (index < 0) continue
    marks.push({ index, token, shape: RATING_MARK_SHAPES[e.kind as keyof typeof RATING_MARK_SHAPES], tooltip: [shortDate(e.date, intlTag), e.label, ...(e.detail ? [e.detail] : [])] })
    kinds.add(e.kind)
  }
  return { points, marks, markKinds: EVENT_KINDS.filter((k) => kinds.has(k)) }
}

// ─── Prestige ────────────────────────────────────────────────────────────────

/** Part du prochain seuil atteinte, de 0 à 1 ; `null` au niveau maximal. */
export function prestigeRatio(p: AscensionJourneyPrestige): number | null {
  if (p.next_threshold == null || p.next_threshold <= 0) return null
  return Math.min(1, Math.max(0, p.points / p.next_threshold))
}

export type PrestigeSourceKey = 'objectives' | 'arcs' | 'streak_bonus' | 'other_sources'

const SOURCE_ORDER: { key: PrestigeSourceKey; token: SemanticToken; label: AscensionParcoursManifestKey }[] = [
  { key: 'objectives', token: 'chart-series-1', label: 'ascension_parcours.prestige.legend_objectives' },
  { key: 'arcs', token: 'chart-series-2', label: 'ascension_parcours.prestige.legend_arcs' },
  { key: 'streak_bonus', token: 'compare-b', label: 'ascension_parcours.prestige.legend_streak' },
  { key: 'other_sources', token: 'zone-neutral', label: 'ascension_parcours.prestige.legend_other' },
]

export interface WeeklyPrestigeModel {
  categories: string[]
  totals: number[]
  bars: WeeklySeries[]
}

const weekTotal = (w: AscensionJourneyWeek) => w.objectives + w.arcs + w.streak_bonus + (w.other_sources ?? 0)

/** Barres empilées par source ; une source sans point sur les douze semaines n'a ni barre ni légende. */
export function buildWeeklyPrestige(
  weekly: readonly AscensionJourneyWeek[],
  intlTag: string,
  labelOf: (key: AscensionParcoursManifestKey) => string,
): WeeklyPrestigeModel {
  const bars = SOURCE_ORDER.filter((s) => weekly.some((w) => (w[s.key] ?? 0) > 0)).map((s) => ({
    key: s.key,
    name: labelOf(s.label),
    token: s.token,
    values: weekly.map((w) => w[s.key] ?? 0),
  }))
  return {
    categories: weekly.map((w) => shortDate(w.week, intlTag)),
    totals: weekly.map(weekTotal),
    bars,
  }
}

export interface FriendScale {
  /** Borne de l'échelle commune des barres. */
  max: number
  /** Seuils de niveaux (hors 0) tracés dans l'échelle. */
  thresholds: number[]
}

/**
 * Échelle des barres d'amis : jusqu'au plus haut total, prolongée jusqu'au seuil de niveau qui le suit
 * (le trait du niveau à venir se voit) ; seuil 0 ignoré.
 */
export function buildFriendScale(
  rows: readonly FriendRow[],
  levels: readonly { threshold: number }[],
): FriendScale {
  const top = Math.max(1, ...rows.map((r) => r.points))
  const thresholds = [...new Set(levels.map((l) => l.threshold).filter((v) => v > 0))].sort((a, b) => a - b)
  const max = thresholds.find((v) => v >= top) ?? top
  return { max, thresholds: thresholds.filter((v) => v <= max) }
}

export interface FriendRow {
  key: string
  gamertag: string
  points: number
  self: boolean
}

/** Classement des amis suivis avec le joueur lui-même, du plus haut au plus bas. */
export function buildFriendRows(
  friends: readonly { gamertag: string; points: number }[],
  self: { gamertag: string; points: number } | null,
): FriendRow[] {
  const rows: FriendRow[] = friends.map((f, i) => ({ key: `f${i}-${f.gamertag}`, gamertag: f.gamertag, points: f.points, self: false }))
  if (self) rows.push({ key: 'self', gamertag: self.gamertag, points: self.points, self: true })
  return rows.sort((a, b) => b.points - a.points)
}

// ─── Défis du jeu ────────────────────────────────────────────────────────────

export interface GameModel {
  categories: string[]
  completed: number[]
  xp: number[]
  totalCompleted: number
  totalXp: number
}

export function buildGameModel(weeks: readonly AscensionJourneyGameWeek[], intlTag: string): GameModel {
  return {
    categories: weeks.map((w) => shortDate(w.week, intlTag)),
    completed: weeks.map((w) => w.completed),
    xp: weeks.map((w) => w.xp),
    totalCompleted: weeks.reduce((n, w) => n + w.completed, 0),
    totalXp: weeks.reduce((n, w) => n + w.xp, 0),
  }
}

// ─── Records et jalons ───────────────────────────────────────────────────────

export interface RecordRow {
  key: string
  label: string
  recent: number | null
  career: number | null
  /** La mesure est une part 0..1 (précision) : elle se lit en pourcentage. */
  isRatio: boolean
  /** Borne de l'échelle commune de la ligne : le plus haut des deux. */
  scale: number
}

/** Métriques de record servies en part 0..1 (clés du serveur). */
const RATIO_RECORD_METRICS: ReadonlySet<string> = new Set(['accuracy'])

export function buildRecordRows(records: readonly AscensionJourneyRecord[]): RecordRow[] {
  return records.map((r) => ({
    key: r.metric,
    label: r.label,
    isRatio: RATIO_RECORD_METRICS.has(r.metric),
    recent: r.recent_best ?? null,
    career: r.career_best ?? null,
    scale: Math.max(r.recent_best ?? 0, r.career_best ?? 0, 1e-9),
  }))
}

export interface MilestoneRow {
  key: string
  label: string
  value: number
  threshold: number
  ratio: number
}

export function buildMilestoneRows(milestones: readonly AscensionJourneyMilestone[]): MilestoneRow[] {
  return milestones.map((m, i) => ({
    key: `${i}-${m.label}`,
    label: m.label,
    value: m.value,
    threshold: m.threshold,
    ratio: m.threshold > 0 ? Math.min(1, Math.max(0, m.value / m.threshold)) : 0,
  }))
}

// ─── Calendrier et séries ────────────────────────────────────────────────────

/** Jours du calendrier : treize semaines. */
export const CALENDAR_DAYS = 91

/** Fenêtre du calendrier : treize semaines qui finissent le jour donné (jour UTC `AAAA-MM-JJ`). */
export function calendarWindow(now: Date): { since: string; until: string } {
  const until = now.toISOString().slice(0, 10)
  const since = new Date(now.getTime() - (CALENDAR_DAYS - 1) * DAY_MS).toISOString().slice(0, 10)
  return { since, until }
}

export interface StreakRow {
  key: string
  status: AscensionJourneyStreak['status']
  from: string
  to: string
  /** Jour de la rupture que le serveur sert (`broken_at`), pour une série interrompue ; jamais déduit. */
  brokenOn: string | null
}

export function buildStreakRows(streaks: readonly AscensionJourneyStreak[]): StreakRow[] {
  return streaks.map((s, i) => ({
    key: `${i}-${s.from}`,
    status: s.status,
    from: s.from,
    to: s.to,
    brokenOn: s.status === 'broken' ? (s.broken_at ?? null) : null,
  }))
}
