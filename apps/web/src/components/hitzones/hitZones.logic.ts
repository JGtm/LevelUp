/**
 * Logique pure de la carte « Zones touchées » : parts, paliers, textes d'infobulle, contexte d'en-tête.
 * Aucune couleur ni DOM ici : la teinte d'un palier vient de `lib/accessibility/zoneRamp.ts`, le rendu des
 * composants. Toute part se calcule sur `zones.hits` (somme des huit termes, « sans zone » comprise). Les deux bras
 * comptent pour une zone, les deux jambes aussi (`HitZoneGroup`).
 */
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'
import { ZONE_STEP_EDGES, zoneStepOf, type ZoneStep } from '@/lib/accessibility/zoneRamp'

import type { PrecisionZones } from './hitZones.types'
import { HIT_ZONES_TEXT } from './hitZones.text'
import { HIT_ZONE_GROUPS, ZONE_GROUP_MEMBERS, type HitZoneGroup } from './spartanShape'

/** Valeur affichée quand la zone est inconnue. */
export const NO_VALUE = '—'

export interface HitZoneRow {
  key: HitZoneGroup
  hits: number
  /** Part des touches (0..1). */
  share: number
  step: ZoneStep
}

export interface HitZoneNone {
  hits: number
  share: number
}

/** Les zones sont lues : état `known` et au moins une touche répartie. Sinon la carte se grise. */
export function zonesAreKnown(zones: PrecisionZones): boolean {
  return zones.state === 'known' && (zones.hits ?? 0) > 0
}

/** Touches d'une zone affichée : la somme des zones du contrat qu'elle réunit. */
export function zoneGroupHits(zones: PrecisionZones, group: HitZoneGroup): number {
  return ZONE_GROUP_MEMBERS[group].reduce((sum, key) => sum + (zones[key] ?? 0), 0)
}

/** Les cinq zones affichées dans leur ordre, avec leur part et leur palier ; `null` quand les zones sont inconnues. */
export function hitZoneRows(zones: PrecisionZones): HitZoneRow[] | null {
  if (!zonesAreKnown(zones)) return null
  const total = zones.hits ?? 0
  return HIT_ZONE_GROUPS.map((key) => {
    const hits = zoneGroupHits(zones, key)
    const share = hits / total
    return { key, hits, share, step: zoneStepOf(share) }
  })
}

/** Touches « sans zone » et leur part ; `null` quand les zones sont inconnues. */
export function hitZoneNone(zones: PrecisionZones): HitZoneNone | null {
  if (!zonesAreKnown(zones)) return null
  const hits = zones.none ?? 0
  return { hits, share: hits / (zones.hits ?? 1) }
}

export function formatCount(n: number, locale: Locale): string {
  return new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 0 }).format(Math.round(n))
}

export function formatPct(ratio: number, locale: Locale): string {
  return new Intl.NumberFormat(intlLocale(locale), { style: 'percent', maximumFractionDigits: 0 }).format(ratio)
}

/** Infobulle d'une zone : « Tête · 34 % des touches (703) » ; sans lecture : « Tête · zone inconnue, film sans zone ». */
export function hitZoneTip(key: HitZoneGroup, rows: readonly HitZoneRow[] | null, locale: Locale): string {
  const t = HIT_ZONES_TEXT[locale]
  const row = rows?.find((r) => r.key === key)
  if (!row) return t.zoneTipUnknown(t.zones[key])
  return t.zoneTip(t.zones[key], formatPct(row.share, locale), formatCount(row.hits, locale))
}

/** Infobulle de « Sans zone » : deux lignes. */
export function hitZoneNoneTip(none: HitZoneNone, locale: Locale): string {
  return HIT_ZONES_TEXT[locale].noneTip(formatPct(none.share, locale), formatCount(none.hits, locale))
}

/** Part d'une zone affichée sur la figure : « 34 % », ou « — » quand la zone est inconnue. */
export function hitZoneValue(key: HitZoneGroup, rows: readonly HitZoneRow[] | null, locale: Locale): string {
  const row = rows?.find((r) => r.key === key)
  return row ? formatPct(row.share, locale) : NO_VALUE
}

/** Contexte gris de l'en-tête : « 11 208 touches », ou « — » quand les zones sont inconnues. */
export function hitZonesContext(zones: PrecisionZones, locale: Locale): string {
  if (!zonesAreKnown(zones)) return NO_VALUE
  const hits = zones.hits ?? 0
  return HIT_ZONES_TEXT[locale].hits(formatCount(hits, locale), Math.round(hits))
}

/** Contexte de la variante compacte : « <joueur> · <arme> ». */
export function compactContext(who: string, weapon: string): string {
  return `${who} · ${weapon}`
}

/** Les cinq libellés de la légende : « < 10 % », « 10–20 % », « 20–30 % », « 30–40 % », « ≥ 40 % ». */
export function stepLabels(locale: Locale): string[] {
  const t = HIT_ZONES_TEXT[locale]
  const n = ZONE_STEP_EDGES.length
  return [0, 1, 2, 3, 4].map((i) => {
    if (i === 0) return t.stepBelow(formatPct(ZONE_STEP_EDGES[0], locale))
    if (i === n) return t.stepFrom(formatPct(ZONE_STEP_EDGES[n - 1], locale))
    return t.stepBetween(formatCount(ZONE_STEP_EDGES[i - 1] * 100, locale), formatPct(ZONE_STEP_EDGES[i], locale))
  })
}

/** Épingle : un clic sur la zone épinglée la retire, un clic sur une autre la remplace. */
export function nextPin(current: HitZoneGroup | null, clicked: HitZoneGroup): HitZoneGroup | null {
  return current === clicked ? null : clicked
}
