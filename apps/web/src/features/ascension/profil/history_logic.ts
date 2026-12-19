/**
 * Logique pure des deux blocs ajoutés au Profil : l'évolution des six dimensions (une courbe par
 * dimension, position de 0 à 100 par tranche de la période) et la distance des frags par arme
 * (intervalle p25 à p75 et médiane, en mètres). Les libellés arrivent résolus par le serveur ; les
 * distances passent par `formatMeasureValue` (seule conversion unités du jeu vers mètres).
 */
import { gameUnitsToMeters } from '@/lib/formatters/distance'
import { formatDateRange } from '@/lib/formatters'
import type { AscensionDimension, AscensionDimensionHistory, AscensionProfile, AscensionWeaponRange } from '../types'
import { formatMeasureValue, formatPosition } from './profil_logic'

// ─── Évolution des dimensions ────────────────────────────────────────────────

export interface HistoryPointView {
  key: string
  /** Place de la tranche sur la période servie, de 0 à 1 (milieu de la tranche). */
  x: number
  /** Position de la tranche, de 0 à 100. */
  value: number
  /** Phrase lue au survol : période de la tranche, valeur, nombre de matchs. */
  tooltip: string
}

export interface HistoryRowView {
  key: string
  label: string
  points: HistoryPointView[]
  /** Position de la dernière tranche, écrite ; vide sans tranche. */
  lastText: string
}

export type HistoryTipVars = { range: string; value: string; n: number }

const time = (iso: string) => Date.parse(iso)

/**
 * Une rangée par dimension servie, dans l'ordre servi. Toutes partagent le même axe de temps (du début
 * de la première tranche à la fin de la dernière), pour que les courbes se lisent côte à côte.
 */
export function buildHistoryRows(
  history: AscensionDimensionHistory[] | null,
  intlTag: string,
  tip: (vars: HistoryTipVars) => string,
): HistoryRowView[] {
  const list = history ?? []
  const all = list.flatMap((h) => h.points ?? [])
  const start = Math.min(...all.map((p) => time(p.from)))
  const span = Math.max(...all.map((p) => time(p.to))) - start
  return list.map((h) => {
    const points = (h.points ?? []).map((p) => {
      const mid = (time(p.from) + time(p.to)) / 2
      const value = formatPosition(p.value, intlTag)
      return {
        key: p.from,
        x: span > 0 ? (mid - start) / span : 0.5,
        value: p.value,
        tooltip: tip({ range: formatDateRange(p.from, p.to, intlTag), value, n: p.matches }),
      }
    })
    const last = points[points.length - 1]
    return {
      key: h.dimension.key,
      label: h.dimension.label,
      points,
      lastText: last ? formatPosition(last.value, intlTag) : '',
    }
  })
}

/** Vrai quand aucune dimension n'a de tranche (moins de 40 matchs sur la période). */
export function historyIsEmpty(rows: HistoryRowView[]): boolean {
  return rows.every((r) => r.points.length === 0)
}

// ─── Distance des frags par arme ─────────────────────────────────────────────

/** Clé de la dimension Tir, dont le détail porte la distance des frags par arme. */
export const SHOOTING_DIMENSION_KEY = 'shooting'

/** Pas possibles des graduations, en mètres : le plus petit qui garde au plus cinq intervalles. */
const SCALE_STEPS_METERS = [10, 20, 50, 100, 200] as const
const SCALE_MAX_INTERVALS = 5

export interface WeaponRangeView {
  key: string
  label: string
  image: string | null
  kills: number
  /** Bornes de l'intervalle et médiane, en mètres. */
  low: number
  high: number
  median: number
  medianText: string
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
}

export interface WeaponRangeScale {
  /** Borne haute de l'échelle commune, en mètres. */
  max: number
  ticks: { value: number; label: string }[]
}

export type WeaponTipVars = { label: string; low: string; median: string; high: string }

export function buildWeaponRangeRows(
  ranges: AscensionWeaponRange[] | null,
  intlTag: string,
  tip: (vars: WeaponTipVars) => string,
): WeaponRangeView[] {
  return (ranges ?? []).map((r) => {
    const text = (units: number) => formatMeasureValue(units, 'game_units', intlTag)
    return {
      key: r.weapon.key,
      label: r.weapon.label,
      image: r.weapon.image ?? null,
      kills: r.kills,
      low: gameUnitsToMeters(r.p25),
      high: gameUnitsToMeters(r.p75),
      median: gameUnitsToMeters(r.median),
      medianText: text(r.median),
      tooltip: tip({ label: r.weapon.label, low: text(r.p25), median: text(r.median), high: text(r.p75) }),
    }
  })
}

/** Échelle commune : de 0 à un multiple du pas qui contient le plus haut quartile, graduée à ce pas. */
export function buildWeaponRangeScale(rows: WeaponRangeView[], intlTag: string): WeaponRangeScale {
  const top = Math.max(0, ...rows.map((r) => r.high))
  const step = SCALE_STEPS_METERS.find((s) => Math.ceil(top / s) <= SCALE_MAX_INTERVALS) ?? SCALE_STEPS_METERS[SCALE_STEPS_METERS.length - 1]
  const max = Math.max(step, Math.ceil(top / step) * step)
  const ticks: WeaponRangeScale['ticks'] = []
  for (let v = 0; v <= max; v += step) {
    ticks.push({ value: v, label: formatMeasureValue(v, 'meters', intlTag) })
  }
  return { max, ticks }
}

/**
 * Le titre sert la distance des frags quand le profil porte au moins une mesure tirée du film : sans, la
 * section n'a pas lieu d'être ; avec, une liste vide veut dire « pas assez de frags mesurés ».
 */
export function titleServesFilmMeasures(profile: Pick<AscensionProfile, 'dimensions'>): boolean {
  const dims: AscensionDimension[] = profile.dimensions ?? []
  return dims.some((d) => (d.measures ?? []).some((m) => m.source === 'film'))
}
