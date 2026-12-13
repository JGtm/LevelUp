/**
 * tendancesZones.logic : le builder PUR de la carte « Zones touchées » de Tendances : de
 * `weapon_zones` (réponse de l'API) à la grille du wrapper `Heatmap2DChart`, une ligne par zone du
 * corps de la cible puis « Sans zone », pour une arme à la fois.
 *
 * MÊME GRILLE QUE « PRÉCISION PAR ARME » (`tendancesGridPoints.logic`) : douze mois, une colonne
 * d'espacement, les horizons 365, 90, 30 et 7 j ; mêmes seuils, même rampe divergente. La couleur est
 * l'écart de la case à la moyenne des mois de la ligne (`z`) ; le nombre écrit est la part de la zone
 * dans les touches des matchs aux zones connues, en pourcentage entier.
 *
 * UNE CASE VIDE DIT POURQUOI : « Zones inconnues » (aucun match de la réponse n'a ses zones, état
 * `unknown`), « Pas assez de matchs » (mois sous le seuil) ou « Arme non utilisée ». Le choix de l'arme
 * est un état de page : `zonesWeaponOf` relie l'arme demandée à l'arme réellement servie.
 */
import type { HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import { HIT_ZONES_TEXT } from '@/components/hitzones/hitZones.text'
import type { TrendsWeaponPrecision, TrendsWeaponZones } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { clampZ } from './tendances.logic'
import { buildGridPoints, type CellView, type GridCellSlot } from './tendancesGridPoints.logic'
import {
  DECIMALS_INTEGER_PERCENT,
  MIN_WEAPON_MONTH_MATCHES,
  percent,
  type WeaponCellDetail,
} from './tendancesWeaponPrecision.logic'

/** Clé de la ligne « Sans zone » dans l'API (les sept autres sont celles de `HitZoneKey`). */
const NONE_ZONE = 'none'

export interface ZonesGrid {
  /** Nombre de lignes (hauteur proportionnelle). */
  rows: number
  labels: string[]
  series: { key: string; datapoints: HeatmapCellPoint[] }[]
}

export interface ZonesWeaponOption {
  value: string
  label: string
}

/** La carte se montre quand le titre a des zones et que la réponse en porte la liste des lignes. */
export function zonesCardShown(zones: TrendsWeaponZones | null | undefined): zones is TrendsWeaponZones {
  return zones != null && zones.state !== 'unavailable' && (zones.rows ?? []).length > 0
}

/** « Zones inconnues pour ces matchs » : aucune case n'a de valeur faute de zones. */
export function zonesUnknown(zones: TrendsWeaponZones): boolean {
  return zones.state === 'unknown'
}

/** La liste « Arme » : « Toutes armes » (identifiant vide) puis les armes, dans l'ordre servi. */
export function zonesWeaponOptions(zones: TrendsWeaponZones): ZonesWeaponOption[] {
  return (zones.weapons ?? []).map((w) => ({ value: w.weapon_id, label: w.label }))
}

/**
 * L'arme réellement affichée : la demandée si la liste la porte, sinon « Toutes armes » (le serveur recopie
 * l'arme demandée dans `selected_weapon_id` même quand elle a quitté la liste : cette valeur ne fait pas foi).
 */
export function zonesWeaponOf(zones: TrendsWeaponZones, chosen: string): string {
  return (zones.weapons ?? []).some((w) => w.weapon_id === chosen) ? chosen : ''
}

/**
 * L'arme choisie est périmée : la réponse est celle de sa requête (le serveur l'a recopiée) et la liste ne la
 * porte pas. La page repart alors sur « Toutes armes » ; la réponse suivante porte la liste vide d'identifiant
 * et ne redéclenche rien.
 */
export function zonesWeaponIsStale(zones: TrendsWeaponZones | null | undefined, chosen: string): boolean {
  if (!zones || chosen === '' || zones.selected_weapon_id !== chosen) return false
  return zonesWeaponOf(zones, chosen) !== chosen
}

/** Le libellé de ligne de la carte « Précision par arme » qui porte l'arme choisie (« Toutes armes » : sans identifiant). */
export function precisionRowOfWeapon(
  precision: TrendsWeaponPrecision | null | undefined,
  weaponId: string,
): string | undefined {
  return precision?.rows?.find((r) => (r.weapon_id ?? '') === weaponId)?.label
}

/** L'identifiant de l'arme d'une ligne de « Précision par arme », retrouvé par son libellé (undefined : ligne inconnue). */
export function weaponOfPrecisionRow(
  precision: TrendsWeaponPrecision | null | undefined,
  label: string,
): string | undefined {
  const row = precision?.rows?.find((r) => r.label === label)
  return row === undefined ? undefined : (row.weapon_id ?? '')
}

function zoneLabel(zone: string, locale: Locale): string {
  const t = HIT_ZONES_TEXT[locale]
  if (zone === NONE_ZONE) return t.noneLabel
  return (t.zones as Record<string, string | undefined>)[zone] ?? zone
}

type EmptyReason = 'unknown' | 'not_enough' | 'unused'

function emptyReason(unknown: boolean, view: CellView, month: boolean): EmptyReason {
  if (unknown) return 'unknown'
  if (month && view.matches > 0 && view.matches < MIN_WEAPON_MONTH_MATCHES) return 'not_enough'
  return 'unused'
}

function emptyLines(reason: EmptyReason, view: CellView, locale: Locale): string[] {
  const t = getTendancesText(locale)
  if (reason === 'unknown') return [t.zonesTipUnknown]
  if (reason === 'not_enough') return [t.weaponsTipNotEnough(view.matches, MIN_WEAPON_MONTH_MATCHES)]
  return [t.weaponsTipUnused]
}

function pointOf(unknown: boolean, locale: Locale, slot: GridCellSlot, view: CellView): HeatmapCellPoint {
  const { label, x, header, horizon } = slot
  const { value } = view
  if (value == null) {
    const detail: WeaponCellDetail = { header, lines: emptyLines(emptyReason(unknown, view, !horizon), view, locale) }
    return { x, y: label, value: null, detail }
  }
  const t = getTendancesText(locale)
  const lines = [t.zonesTipHits(percent(value, DECIMALS_INTEGER_PERCENT, locale), Math.round(view.hits))]
  if (horizon && view.prevValue != null) {
    lines.push(t.weaponsTipBefore(percent(view.prevValue, DECIMALS_INTEGER_PERCENT, locale)))
  }
  const detail: WeaponCellDetail = {
    count: percent(value, DECIMALS_INTEGER_PERCENT, locale),
    header,
    lines,
  }
  return { x, y: label, value: view.z == null ? 0 : clampZ(view.z), detail }
}

/** La grille des huit lignes de zones ; `null` quand la carte ne se montre pas. */
export function buildZonesGrid(
  zones: TrendsWeaponZones | null | undefined,
  months: readonly string[] | null | undefined,
  locale: Locale,
): ZonesGrid | null {
  if (!zonesCardShown(zones)) return null
  const rows = (zones.rows ?? []).map((r) => ({ label: zoneLabel(r.zone, locale), cells: r.cells }))
  const unknown = zonesUnknown(zones)
  const datapoints = buildGridPoints(rows, months ?? [], locale, (slot, view) =>
    pointOf(unknown, locale, slot, view),
  )
  return {
    rows: rows.length,
    labels: rows.map((r) => r.label),
    series: [{ key: 'trends-zones', datapoints }],
  }
}
