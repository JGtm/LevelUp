/**
 * Logique de la barre décomposée par zone du bloc « Précision » (plan des zones, 4.2) : état d'une ligne,
 * segments et largeurs, remplissage, petit texte, légende, infobulles de segment et de piste. Les
 * composants n'en font que le rendu ; les couleurs viennent des jetons `precision-*` et de la rampe
 * `lib/accessibility/zoneRamp.ts`.
 *
 * La barre se lit sur les TIRS : le fond de la piste est le manqué, puis de gauche à droite la tête, le
 * torse, le bassin, le bras gauche, le bras droit, la jambe gauche, la jambe droite et « sans zone ».
 * Largeur d'un segment = précision × part de la zone. Zones inconnues ou arme sans aucune zone : un seul
 * segment gris de la largeur de la précision ; titre sans zones : un seul segment bleu.
 */
import type { CSSProperties } from 'react'

import type { PrecisionZones } from '@/components/hitzones/hitZones.types'
import type { PrecisionLine } from '@/lib/api/types'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { zoneRampColor, type ZonePaletteKey, type ZoneStep, type ZoneTheme } from '@/lib/accessibility/zoneRamp'
import type { Locale } from '@/lib/i18n/locale'

import { clamp01, formatCount, formatPct, type PrecisionLineRow, type PrecisionRow } from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'
import { PRECISION_ZONE_ORDER, type PrecisionZoneKey } from './precisionZones.types'

// ── État d'une ligne ────────────────────────────────────────────────────────

/**
 * `known` : zones lues ; `unknown` : aucun match aux zones connues ; `nozone` : toutes les touches sont « sans
 * zone » (le M41, par exemple) ; `unavailable` : titre sans zones.
 */
export type PrecisionZoneView =
  | { state: 'known'; zones: PrecisionZones; hits: number }
  | { state: 'unknown' | 'nozone' | 'unavailable' }

/** Marge d'arrondi des touches fractionnaires du décodeur : sous elle, « sans zone » vaut toutes les touches. */
const HITS_EPSILON = 0.005

/** Ce que la barre montre pour une ligne : l'état de ses zones, avec leurs touches quand elles sont lues. */
export function precisionZoneView(line: PrecisionLine): PrecisionZoneView {
  const zones = line.zones
  if (zones.state === 'unavailable') return { state: 'unavailable' }
  const hits = zones.hits ?? 0
  if (zones.state !== 'known' || hits <= 0) return { state: 'unknown' }
  if ((zones.none ?? 0) >= hits - HITS_EPSILON) return { state: 'nozone' }
  return { state: 'known', zones, hits }
}

// ── Segments ────────────────────────────────────────────────────────────────

/** Un segment : une zone, ou le segment unique gris (`unknown`) ou bleu (`hit`). */
export type PrecisionSegmentKind = PrecisionZoneKey | 'unknown' | 'hit'

export interface PrecisionBarSegment {
  kind: PrecisionSegmentKind
  /** Largeur en % de la piste (= des tirs). */
  widthPct: number
  /** Touches de la zone (segments de zone seulement) ; sert l'infobulle. */
  hits?: number
  /** Trait net de 2 px à gauche : posé dès qu'un segment visible précède. */
  separator: boolean
}

/** Segments de la barre, de gauche à droite ; le reste de la piste est le manqué. */
export function precisionBarSegments(line: PrecisionLine): PrecisionBarSegment[] {
  const accuracyPct = clamp01(line.accuracy) * 100
  const view = precisionZoneView(line)
  if (view.state === 'unavailable') return [{ kind: 'hit', widthPct: accuracyPct, separator: false }]
  if (view.state !== 'known') return [{ kind: 'unknown', widthPct: accuracyPct, separator: false }]
  let drawn = 0
  return PRECISION_ZONE_ORDER.map((kind) => {
    const hits = view.zones[kind] ?? 0
    const widthPct = (accuracyPct * hits) / view.hits
    const segment: PrecisionBarSegment = { kind, widthPct, hits, separator: widthPct > 0 && drawn > 0 }
    drawn += widthPct
    return segment
  })
}

// ── Remplissage ─────────────────────────────────────────────────────────────

/** Remplissage d'un segment : un jeton `precision-*`, ou un palier de la rampe (hachuré : côté droit d'un membre). */
export type PrecisionSegmentFill = { token: SemanticToken } | { step: ZoneStep; hatched: boolean }

/** Couleur de chaque segment (4.2) ; le manqué est la piste `bg-muted`. */
export const PRECISION_SEGMENT_FILL: Record<PrecisionSegmentKind, PrecisionSegmentFill> = {
  head: { token: 'precision-head' },
  chest: { step: 4, hatched: false },
  pelvis: { step: 2, hatched: false },
  left_arm: { step: 0, hatched: false },
  right_arm: { step: 0, hatched: true },
  left_leg: { step: 3, hatched: false },
  right_leg: { step: 3, hatched: true },
  none: { token: 'precision-unknown' },
  unknown: { token: 'precision-unknown' },
  hit: { token: 'precision-body' },
}

/** Palette et thème résolus (`useZonePaint`). */
export interface PrecisionPaint {
  palette: ZonePaletteKey
  theme: ZoneTheme
}

/** Bande des hachures : 3,3 px de teinte puis 2,7 px de fond de carte, à 135° (45 % de fond). */
const HATCH_TINT_PX = 3.3
const HATCH_PERIOD_PX = 6

/** Style d'un segment : jeton ou rampe ; les hachures sont une image, le plein une couleur. */
export function precisionFillStyle(kind: PrecisionSegmentKind, paint: PrecisionPaint): CSSProperties {
  const fill = PRECISION_SEGMENT_FILL[kind]
  if ('token' in fill) return { backgroundColor: tokenCssVar(fill.token) }
  const color = zoneRampColor(paint.palette, paint.theme, fill.step)
  if (!fill.hatched) return { backgroundColor: color }
  return {
    backgroundImage: `repeating-linear-gradient(135deg, ${color} 0 ${HATCH_TINT_PX}px, var(--card) ${HATCH_TINT_PX}px ${HATCH_PERIOD_PX}px)`,
  }
}

/** Trait net de 2 px de la couleur de la carte entre deux segments. */
export const PRECISION_SEPARATOR_SHADOW = 'inset 2px 0 0 var(--card)'

// ── Petit texte sous la valeur ──────────────────────────────────────────────

/** Petit texte sous la valeur ; `dot` : carré de la couleur de tête devant. Titre sans zones : rien. */
export function precisionCaption(line: PrecisionLine, locale: Locale): { dot: boolean; text: string } | null {
  const t = PRECISION_TEXT[locale]
  const view = precisionZoneView(line)
  switch (view.state) {
    case 'known':
      return { dot: true, text: t.captionHeadShare(formatPct(clamp01((view.zones.head ?? 0) / view.hits), 0, locale)) }
    case 'unknown':
      return { dot: false, text: t.captionHeadUnknown }
    case 'nozone':
      return { dot: false, text: t.captionNoZone }
    default:
      return null
  }
}

// ── Légende ─────────────────────────────────────────────────────────────────

export type PrecisionLegendKey = PrecisionZoneKey | 'miss' | 'approx' | 'hit'

/**
 * Entrées de la légende : les sept zones, « sans zone » et « manqué » ; plus « estimé » si une ligne est
 * approximative. Titre sans zones : touché, manqué.
 */
export function precisionLegendKeys(rows: readonly PrecisionRow[], zonesCapable: boolean): PrecisionLegendKey[] {
  const keys: PrecisionLegendKey[] = zonesCapable ? [...PRECISION_ZONE_ORDER, 'miss'] : ['hit', 'miss']
  if (rows.some((r) => r.line?.approximate)) keys.push('approx')
  return keys
}

/** Segment dont la pastille de la légende reprend le remplissage ; le manqué a la pastille de la piste, « estimé » n'en a pas. */
export function precisionLegendSwatch(key: PrecisionLegendKey): PrecisionSegmentKind | null {
  return key === 'miss' || key === 'approx' ? null : key
}

export function precisionLegendLabel(key: PrecisionLegendKey, locale: Locale): string {
  const t = PRECISION_TEXT[locale]
  if (key === 'miss') return t.legendMiss
  if (key === 'approx') return t.legendApprox
  if (key === 'hit') return t.legendHit
  return t.zones[key]
}

// ── Infobulles de segment et de piste ───────────────────────────────────────

/** Infobulle d'un segment de zone : « BR75 · Tête » puis « 703 touches : 34 % des touches, 14,6 % des tirs ». */
export function precisionSegmentTip(row: PrecisionLineRow, segment: PrecisionBarSegment, locale: Locale): string[] {
  const t = PRECISION_TEXT[locale]
  const { line } = row
  const view = precisionZoneView(line)
  const hits = segment.hits ?? 0
  const ofHits = view.state === 'known' ? hits / view.hits : 0
  // Même grandeur que la largeur du segment : précision x part de la zone (les zones ne couvrent que les matchs a zones).
  const ofShots = clamp01(line.accuracy) * clamp01(ofHits)
  return [
    t.tipSegmentTitle(row.label, t.zones[segment.kind as PrecisionZoneKey]),
    t.tipSegmentBody(
      t.hits(formatCount(hits, locale), Math.round(hits)),
      formatPct(clamp01(ofHits), 0, locale),
      formatPct(clamp01(ofShots), 1, locale),
    ),
  ]
}

/**
 * Nom accessible de la barre : les lignes de l'infobulle de ligne, puis, quand les zones sont lues, chaque zone
 * touchée avec sa part des touches (le détail que la souris donne segment par segment, lisible sans souris).
 */
export function precisionBarAriaLabel(line: PrecisionLine, rowLines: readonly string[], locale: Locale): string {
  const t = PRECISION_TEXT[locale]
  const view = precisionZoneView(line)
  const parts = [...rowLines]
  if (view.state === 'known') {
    const zones = PRECISION_ZONE_ORDER.filter((kind) => (view.zones[kind] ?? 0) > 0).map(
      (kind) => `${t.zones[kind]} ${formatPct(clamp01((view.zones[kind] ?? 0) / view.hits), 0, locale)}`,
    )
    if (zones.length > 0) parts.push(t.ariaZones(zones.join(', ')))
  }
  return parts.join('. ')
}

/** Infobulle de la piste : « BR75 » puis « 2 757 tirs manqués : 57,1 % des tirs ». */
export function precisionMissTip(row: PrecisionLineRow, locale: Locale): string[] {
  const t = PRECISION_TEXT[locale]
  const { line } = row
  const miss = Math.max(0, line.shots - line.hits)
  const ofShots = line.shots > 0 ? miss / line.shots : 0
  return [row.label, t.tipMiss(formatCount(miss, locale), Math.round(miss), formatPct(clamp01(ofShots), 1, locale))]
}
