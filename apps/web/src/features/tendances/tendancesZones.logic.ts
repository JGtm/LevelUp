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
 * `unknown`, ou l'arme a servi dans cette case d'après la carte « Précision par arme » du dessus : les matchs de
 * la case n'ont pas de zones), « Pas assez de matchs » (mois sous le seuil) ou « Arme non utilisée » (l'arme n'a
 * aucun match dans la case). Le choix de l'arme est un état de page : `zonesWeaponOf` relie l'arme demandée à
 * l'arme réellement servie.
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
  weaponRowLabels,
} from './tendancesWeaponPrecision.logic'

/** Clé de la ligne « Sans zone » dans l'API (les cinq autres sont celles de `HitZoneGroup`). */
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

/** Le libellé d'ordonnée de la ligne de « Précision par arme » qui porte l'arme choisie (« Toutes armes » : sans identifiant). */
export function precisionRowOfWeapon(
  precision: TrendsWeaponPrecision | null | undefined,
  weaponId: string,
): string | undefined {
  const rows = precision?.rows ?? []
  const index = rows.findIndex((r) => (r.weapon_id ?? '') === weaponId)
  return index < 0 ? undefined : weaponRowLabels(rows)[index]
}

/**
 * L'identifiant de l'arme d'une ligne de « Précision par arme », retrouvé par son libellé d'ordonnée, que
 * `weaponRowLabels` rend unique (undefined : ligne inconnue). L'identifiant vient de la ligne, jamais du libellé API.
 */
export function weaponOfPrecisionRow(
  precision: TrendsWeaponPrecision | null | undefined,
  label: string,
): string | undefined {
  const rows = precision?.rows ?? []
  const index = weaponRowLabels(rows).indexOf(label)
  return index < 0 ? undefined : (rows[index].weapon_id ?? '')
}

function zoneLabel(zone: string, locale: Locale): string {
  const t = HIT_ZONES_TEXT[locale]
  if (zone === NONE_ZONE) return t.noneLabel
  return (t.zones as Record<string, string | undefined>)[zone] ?? zone
}

type EmptyReason = 'unknown' | 'not_enough' | 'unused'

/** Matchs de la carte « Précision par arme » par colonne (l'abscisse de la case) pour l'arme montrée. */
type PlayedByColumn = ReadonlyMap<string, number>

function emptyReason(unknown: boolean, view: CellView, month: boolean, played: number): EmptyReason {
  if (unknown) return 'unknown'
  if (month && view.matches > 0 && view.matches < MIN_WEAPON_MONTH_MATCHES) return 'not_enough'
  // Aucun match aux zones connues, mais l'arme a servi dans cette case : le film n'a pas donné ses zones.
  if (played > 0) return 'unknown'
  return 'unused'
}

function emptyLines(reason: EmptyReason, view: CellView, locale: Locale): string[] {
  const t = getTendancesText(locale)
  if (reason === 'unknown') return [t.zonesTipUnknown]
  if (reason === 'not_enough') return [t.weaponsTipNotEnough(view.matches, MIN_WEAPON_MONTH_MATCHES)]
  return [t.weaponsTipUnused]
}

function pointOf(
  unknown: boolean,
  played: PlayedByColumn,
  locale: Locale,
  slot: GridCellSlot,
  view: CellView,
): HeatmapCellPoint {
  const { label, x, header, horizon } = slot
  const { value } = view
  if (value == null) {
    const reason = emptyReason(unknown, view, !horizon, played.get(x) ?? 0)
    const detail: WeaponCellDetail = { header, lines: emptyLines(reason, view, locale) }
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

/**
 * Les matchs de l'arme montrée dans la carte « Précision par arme », par colonne : la ligne « Toutes armes » ou
 * celle de l'arme servie. Vide sans carte de précision ou sans ligne pour cette arme.
 */
function playedByColumn(
  zones: TrendsWeaponZones,
  precision: TrendsWeaponPrecision | null | undefined,
  months: readonly string[],
  locale: Locale,
): PlayedByColumn {
  const played = new Map<string, number>()
  const weaponId = zonesWeaponOf(zones, zones.selected_weapon_id)
  const row = precision?.rows?.find((r) => (r.weapon_id ?? '') === weaponId)
  if (!row) return played
  buildGridPoints([{ label: row.label, cells: row.accuracy }], months, locale, (slot, view) => {
    played.set(slot.x, view.matches)
    return { x: slot.x, y: slot.label, value: null }
  })
  return played
}

/** La grille des six lignes de zones ; `null` quand la carte ne se montre pas. */
export function buildZonesGrid(
  zones: TrendsWeaponZones | null | undefined,
  months: readonly string[] | null | undefined,
  locale: Locale,
  precision?: TrendsWeaponPrecision | null,
): ZonesGrid | null {
  if (!zonesCardShown(zones)) return null
  const rows = (zones.rows ?? []).map((r) => ({ label: zoneLabel(r.zone, locale), cells: r.cells }))
  const unknown = zonesUnknown(zones)
  const played = playedByColumn(zones, precision, months ?? [], locale)
  const datapoints = buildGridPoints(rows, months ?? [], locale, (slot, view) =>
    pointOf(unknown, played, locale, slot, view),
  )
  return {
    rows: rows.length,
    labels: rows.map((r) => r.label),
    series: [{ key: 'trends-zones', datapoints }],
  }
}
