/**
 * Logique pure de l'onglet Profil d'Ascension : fenêtre d'analyse, mise en forme des mesures, écarts
 * avec les autres joueurs des mêmes matchs, cartes de preuve, palier suivant, contextes et courbe de
 * session. Les composants ne font que poser ce que ce module calcule ; les libellés de mesure et de
 * dimension arrivent résolus par le serveur et ne sont jamais recomposés ici.
 */
import type { ChartSeries } from '@/components/charts/ChartCard'
import type { ChartPointStacked } from '@/components/charts/BarStackedChart'
import { gameUnitsToMeters } from '@/lib/formatters/distance'
import { formatSignedFixed } from '@/lib/formatters/number'

import type {
  AscensionContext,
  AscensionDimension,
  AscensionHighlight,
  AscensionMeasure,
  AscensionNextTier,
  AscensionProfile,
  AscensionRankedTier,
  AscensionSessionPoint,
} from '../types'

// ─── Fenêtre d'analyse ───────────────────────────────────────────────────────

export const WINDOW_KEYS = ['30d', '90d', 'season', '12m'] as const
export type WindowKey = (typeof WINDOW_KEYS)[number]
export const DEFAULT_WINDOW: WindowKey = '90d'

/** La fenêtre portée par l'adresse ; absente ou inconnue, la fenêtre par défaut. */
export function resolveWindow(raw: unknown): WindowKey {
  return WINDOW_KEYS.find((k) => k === raw) ?? DEFAULT_WINDOW
}

// ─── Position et écart ───────────────────────────────────────────────────────

/** Écart relatif au-delà duquel la barre d'écart est pleine. */
export const GAP_SATURATION = 0.5

/** Un point fort ou à travailler sur sa position (`level`) ou sur son écart avec la période précédente. */
export type HighlightKind = 'level' | 'trend'

export interface GapBar {
  /** `better` : meilleur que les autres joueurs, compte tenu du sens de la mesure. */
  side: 'better' | 'worse'
  /** Part de la demi-piste remplie, de 0 à 100. */
  fillPct: number
  /** Écart relatif arrondi en pourcentage, toujours positif. */
  percent: number
}

/**
 * Écart relatif de la valeur du joueur avec celle des autres joueurs, orienté pour que le positif soit
 * toujours « meilleur ». Absent sans position, sans référence, ou avec une référence nulle.
 */
export function relativeGap(m: AscensionMeasure): number | null {
  if (m.position == null || m.reference == null || m.reference === 0) return null
  const raw = (m.value - m.reference) / Math.abs(m.reference)
  return m.higher_is_better ? raw : -raw
}

export function gapBar(gap: number): GapBar {
  return {
    side: gap >= 0 ? 'better' : 'worse',
    fillPct: Math.min(100, (Math.abs(gap) / GAP_SATURATION) * 100),
    percent: Math.round(Math.abs(gap) * 100),
  }
}

// ─── Mise en forme des valeurs ───────────────────────────────────────────────

function maxFractionDigits(abs: number): number {
  return abs < 10 ? 1 : 0
}

/** Une valeur de mesure dans son unité (`fraction` 0..1, `ratio` rapport sans pourcentage, `count`, `seconds`, `meters`, `game_units` converties en mètres, `damage`). */
export function formatMeasureValue(value: number, unit: string, intlTag: string): string {
  const abs = Math.abs(value)
  switch (unit) {
    case 'fraction':
      return new Intl.NumberFormat(intlTag, {
        style: 'percent',
        maximumFractionDigits: maxFractionDigits(abs * 100),
      }).format(value)
    case 'seconds':
      return new Intl.NumberFormat(intlTag, {
        style: 'unit',
        unit: 'second',
        unitDisplay: 'narrow',
        maximumFractionDigits: maxFractionDigits(abs),
      }).format(value)
    case 'game_units':
      return formatMeasureValue(gameUnitsToMeters(value), 'meters', intlTag)
    case 'meters':
      return new Intl.NumberFormat(intlTag, {
        style: 'unit',
        unit: 'meter',
        unitDisplay: 'narrow',
        maximumFractionDigits: maxFractionDigits(abs),
      }).format(value)
    case 'damage':
      return new Intl.NumberFormat(intlTag, { maximumFractionDigits: 0 }).format(value)
    default:
      return new Intl.NumberFormat(intlTag, { maximumFractionDigits: maxFractionDigits(abs) }).format(value)
  }
}

/** Une position, entière. */
export function formatPosition(position: number, intlTag: string): string {
  return new Intl.NumberFormat(intlTag, { maximumFractionDigits: 0 }).format(position)
}

// ─── Dimensions ──────────────────────────────────────────────────────────────

export function dimensionsOf(profile: AscensionProfile): AscensionDimension[] {
  return (profile.dimensions ?? []).filter((d) => (d.measures ?? []).length > 0)
}

/** La dimension choisie ; si elle n'existe plus (autre période, autre titre), la première. */
export function resolveSelectedDimension(
  dimensions: AscensionDimension[],
  key: string | null,
): AscensionDimension | undefined {
  return dimensions.find((d) => d.key === key) ?? dimensions[0]
}

export function findMeasure(dimensions: AscensionDimension[], measureKey: string): AscensionMeasure | undefined {
  for (const d of dimensions) {
    const found = (d.measures ?? []).find((m) => m.key === measureKey)
    if (found) return found
  }
  return undefined
}

export interface PositionRow {
  key: string
  label: string
  position: number | null
  previous: number | null
}

export function buildPositionRows(dimensions: AscensionDimension[]): PositionRow[] {
  return dimensions.map((d) => ({
    key: d.key,
    label: d.label,
    position: d.position ?? null,
    previous: d.previous_position ?? null,
  }))
}

export interface DetailRow {
  key: string
  label: string
  /** La valeur du joueur, mise en forme. */
  valueText: string
  /** Valeur des autres joueurs, mise en forme ; absente quand la mesure n'a pas de position. */
  referenceText: string | null
  gap: number | null
  gapBar: GapBar | null
  matches: number
  source: string
}

export function buildDetailRows(dimension: AscensionDimension, intlTag: string): DetailRow[] {
  return (dimension.measures ?? []).map((m) => {
    const ranked = m.position != null && m.reference != null
    const gap = relativeGap(m)
    return {
      key: m.key,
      label: m.label,
      valueText: formatMeasureValue(m.value, m.unit, intlTag),
      referenceText: ranked ? formatMeasureValue(m.reference as number, m.unit, intlTag) : null,
      gap,
      gapBar: gap == null ? null : gapBar(gap),
      matches: m.matches,
      source: m.source,
    }
  })
}

// ─── Points forts, à travailler, cartes de preuve ────────────────────────────

export type HighlightSide = 'strength' | 'improve'

export interface HighlightFact {
  key: string
  label: string
  kind: HighlightKind
  valueText: string
  referenceText: string | null
}

function normalizeKind(kind: string): HighlightKind {
  return kind === 'trend' ? 'trend' : 'level'
}

/**
 * Un point fort ou à travailler est servi sans unité : elle se lit sur la mesure du même nom. Si la
 * mesure a disparu de la réponse, la valeur s'écrit brute.
 */
const FALLBACK_UNIT = 'count'

export interface ProofCard {
  key: string
  side: HighlightSide
  kind: HighlightKind
  label: string
  valueText: string
  referenceText: string | null
  position: number | null
  matches: number | null
  /** Valeur et référence sur une échelle commune (0 à `scaleMax`), pour dessiner les barres. */
  value: number
  reference: number | null
  scaleMax: number
}

/** Marge au-dessus de la plus grande valeur affichée, pour que la barre ne touche pas le bord. */
const SCALE_HEADROOM = 1.25

function proofCard(
  h: AscensionHighlight,
  side: HighlightSide,
  dimensions: AscensionDimension[],
  intlTag: string,
): ProofCard {
  const measure = findMeasure(dimensions, h.measure_key)
  const unit = measure?.unit ?? FALLBACK_UNIT
  const reference = h.reference ?? null
  const top = Math.max(Math.abs(h.value), Math.abs(reference ?? 0))
  return {
    key: h.measure_key,
    side,
    kind: normalizeKind(h.kind),
    label: h.label,
    valueText: formatMeasureValue(h.value, unit, intlTag),
    referenceText: reference == null ? null : formatMeasureValue(reference, unit, intlTag),
    position: measure?.position ?? null,
    matches: measure?.matches ?? null,
    value: h.value,
    reference,
    scaleMax: top > 0 ? top * SCALE_HEADROOM : 1,
  }
}

/** Une carte par point fort puis par point à travailler, dans l'ordre servi. */
export function buildProofCards(profile: AscensionProfile, intlTag: string): { strengths: ProofCard[]; toWork: ProofCard[] } {
  const dims = dimensionsOf(profile)
  return {
    strengths: (profile.strengths ?? []).map((h) => proofCard(h, 'strength', dims, intlTag)),
    toWork: (profile.to_improve ?? []).map((h) => proofCard(h, 'improve', dims, intlTag)),
  }
}

/** Faits du « profil en bref » : l'unité vient de la mesure quand elle existe. */
export function buildBriefFacts(
  highlights: AscensionHighlight[] | null,
  dimensions: AscensionDimension[],
  intlTag: string,
): HighlightFact[] {
  return (highlights ?? []).map((h) => {
    const unit = findMeasure(dimensions, h.measure_key)?.unit ?? FALLBACK_UNIT
    return {
      key: h.measure_key,
      label: h.label,
      kind: normalizeKind(h.kind),
      valueText: formatMeasureValue(h.value, unit, intlTag),
      referenceText: h.reference == null ? null : formatMeasureValue(h.reference, unit, intlTag),
    }
  })
}

// ─── Leviers de la note ──────────────────────────────────────────────────────

/** Nombre de leviers montrés dans « À travailler » : le levier principal et le deuxième. */
export const LEVERS_SHOWN = 2

/** Un sous-levier : une mesure du profil qui sert le levier, au format des faits du « profil en bref ». */
export interface SubLeverFact {
  key: string
  label: string
  /** La valeur du joueur, mise en forme. */
  valueText: string
  /** Valeur des autres joueurs, mise en forme ; null sans référence. */
  referenceText: string | null
  /** Genre du marquage « à travailler » quand les seuils classent déjà la mesure ; null sinon. */
  kind: HighlightKind | null
}

export interface LeverFact {
  key: string
  label: string
  /** Gain de note attendu, en points par match. */
  gain: number
  /** Nombre de matchs que l écart au palier suivant représente à ce gain ; null quand il ne se calcule pas. */
  matches: number | null
  /** Les sous-leviers du levier, la position la plus basse d abord ; vide : le levier s affiche seul. */
  subs: SubLeverFact[]
}

export interface LeverModel {
  /** Libellé du palier suivant ; les leviers mènent à lui. */
  nextLabel: string
  facts: LeverFact[]
}

/**
 * Les leviers de la note vers le palier suivant, du plus gros gain au plus petit, chacun avec ses
 * sous-leviers (la mesure classée par les seuils garde son marquage « à travailler »). Sans palier suivant
 * (note non fiable ou sommet de l échelle) il n y a pas de levier.
 */
export function buildLeverModel(profile: AscensionProfile, intlTag: string): LeverModel | null {
  const next = profile.next_tier
  const dims = dimensionsOf(profile)
  const facts = (profile.levers ?? [])
    .filter((c) => c.gain >= MIN_DISPLAYED_GAIN)
    .slice(0, LEVERS_SHOWN)
    .map((c) => ({
      key: c.key,
      label: c.label,
      gain: c.gain,
      matches: c.matches ?? null,
      subs: (c.sub_levers ?? []).map((s) => {
        const unit = findMeasure(dims, s.key)?.unit ?? FALLBACK_UNIT
        return {
          key: s.key,
          label: s.label,
          valueText: formatMeasureValue(s.value, unit, intlTag),
          referenceText: s.reference == null ? null : formatMeasureValue(s.reference, unit, intlTag),
          kind: s.to_improve_kind ? normalizeKind(s.to_improve_kind) : null,
        }
      }),
    }))
  return next && facts.length > 0 ? { nextLabel: next.next.label, facts } : null
}

/**
 * Les mesures classées « à travailler » qui ne sont sous aucun des leviers affichés : celles qui le sont
 * s affichent sous leur levier, pas deux fois.
 */
export function withoutLeverSubs(facts: HighlightFact[], levers: LeverModel | null): HighlightFact[] {
  if (!levers) return facts
  const shown = new Set(levers.facts.flatMap((f) => f.subs.map((s) => s.key)))
  return facts.filter((f) => !shown.has(f.key))
}

// ─── Palier suivant ──────────────────────────────────────────────────────────

export interface TierGainRow {
  key: string
  label: string
  gain: number
}

export interface TierModel {
  scale: 'lusr' | 'csr'
  currentLabel: string
  nextLabel: string
  gap: number
  gains: TierGainRow[]
  maxGain: number
}

/** Sous ce gain (en points de note), l affichage à une décimale écrit « +0,0 » : le gain n informe pas. */
export const MIN_DISPLAYED_GAIN = 0.05

export function buildTierModel(tier: AscensionNextTier): TierModel {
  const gains = (tier.components ?? [])
    .filter((c) => c.gain >= MIN_DISPLAYED_GAIN)
    .map((c) => ({ key: c.key, label: c.label, gain: c.gain }))
  return {
    scale: tier.scale === 'csr' ? 'csr' : 'lusr',
    currentLabel: tier.current.label,
    nextLabel: tier.next.label,
    gap: tier.gap,
    gains,
    maxGain: gains.reduce((m, g) => Math.max(m, g.gain), 0),
  }
}

/**
 * Le palier suivant des parties classées se lit en points de CSR et ne sert pas de gains par composante :
 * il prend la forme du palier commun pour passer par le même bloc.
 */
export function rankedTierAsTier(ranked: AscensionRankedTier): AscensionNextTier {
  return { scale: 'csr', current: ranked.current, next: ranked.next, gap: ranked.gap, components: [] }
}

// ─── Cartes et modes ─────────────────────────────────────────────────────────

export interface ContextRow {
  key: string
  label: string
  matches: number
  /** Écart de taux de victoire en points (12 = +12 points). */
  points: number
  pointsText: string
}

/** Les contextes triés du meilleur écart au pire. */
export function buildContextRows(contexts: AscensionContext[] | null): ContextRow[] {
  return (contexts ?? [])
    .map((c) => {
      const points = c.win_rate_gap * 100
      return {
        key: `${c.kind}:${c.key}`,
        label: c.label,
        matches: c.matches,
        points,
        pointsText: formatSignedFixed(points, 0),
      }
    })
    .sort((a, b) => b.points - a.points)
}

/** Borne de l'échelle des écarts : le plus grand écart en valeur absolue (jamais nul). */
export function contextScaleMax(rows: ContextRow[]): number {
  return Math.max(1, ...rows.map((r) => Math.abs(r.points)))
}

// ─── Niveau au fil d'une session ─────────────────────────────────────────────

/** La FDA moyenne par rang de match, au format des graphes à barres ; vide si la courbe n'est pas servie. */
export function buildSessionSeries(
  curve: AscensionSessionPoint[] | null,
  seriesLabel: string,
): ChartSeries<ChartPointStacked>[] {
  const points = [...(curve ?? [])].sort((a, b) => a.rank - b.rank)
  if (points.length === 0) return []
  return [
    {
      key: 'fda-par-rang',
      datapoints: points.map((p) => ({ category: String(p.rank), components: { [seriesLabel]: p.fda } })),
    },
  ]
}

// ─── États de la page ────────────────────────────────────────────────────────

export type ProfilePhase = 'building' | 'no-dimension' | 'ready'

export function profilePhase(profile: AscensionProfile): ProfilePhase {
  if (!profile.enough_data) return 'building'
  return dimensionsOf(profile).length === 0 ? 'no-dimension' : 'ready'
}
