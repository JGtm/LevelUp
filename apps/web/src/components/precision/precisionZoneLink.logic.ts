/**
 * Lien entre le bloc « Précision » et la carte « Zones touchées » (pages à silhouette : Synthèse, onglet Arsenal du
 * match). Le bloc choisit une ligne par sa clé (`total` pour « Toutes armes », sinon l'arme) ; la carte choisit une
 * arme par sa clé (`''` pour « Toutes armes »). Ce fichier traduit l'une dans l'autre et donne à la carte les zones de
 * la ligne choisie : un seul état, dans la page, pour les deux.
 */
import { ALL_WEAPONS_KEY, type HitZonesWeaponOption } from '@/components/hitzones/HitZonesCard'
import type { PrecisionBlock, PrecisionZones } from '@/lib/api/types'

import type { PrecisionLineRow, PrecisionRow } from './precisionBlock.logic'

/** Les lignes du bloc que la sélection peut viser : « Toutes armes » et les lignes à barre (pas les lignes grisées). */
export interface ZoneLinkRows {
  total: PrecisionLineRow
  rows: readonly PrecisionRow[]
}

/** La carte « Zones touchées » existe pour ce bloc : le titre a les zones et la ligne « Toutes armes » les porte. */
export function showsZonesCard(block: PrecisionBlock): boolean {
  return block.zones_capable && block.total.zones.state !== 'unavailable'
}

/** Clé de ligne du bloc vers clé d'arme de la carte. */
export function cardKeyOf(blockKey: string, totalKey: string): string {
  return blockKey === totalKey ? ALL_WEAPONS_KEY : blockKey
}

/** Clé d'arme de la carte vers clé de ligne du bloc. */
export function blockKeyOf(cardKey: string, totalKey: string): string {
  return cardKey === ALL_WEAPONS_KEY ? totalKey : cardKey
}

/** Les lignes à barre, chaque ligne dépliable suivie de ses lignes, dépliée ou non. */
function barRows(rows: readonly PrecisionRow[]): PrecisionLineRow[] {
  return rows.flatMap((r) => (r.off ? [] : [r, ...barRows(r.group?.children ?? [])]))
}

/** La liste de la carte : les lignes à barre du bloc dans son ordre, les armes d'un rôle en retrait sous lui. */
export function zoneLinkWeapons({ rows }: ZoneLinkRows): HitZonesWeaponOption[] {
  return barRows(rows).map((r) => ({ key: r.key, label: r.label, ...(r.indent ? { indent: true } : {}) }))
}

/** Clé de la ligne dépliable qui contient `key`, ou `undefined`. */
export function groupKeyOf(rows: readonly PrecisionRow[], key: string): string | undefined {
  return rows.find((r) => !r.off && r.group?.children.some((c) => c.key === key))?.key
}

/** La ligne choisie ; une clé qui n'est plus dans le bloc (autre tri, autre période) retombe sur « Toutes armes ». */
export function selectedLine({ total, rows }: ZoneLinkRows, blockKey: string): PrecisionLineRow {
  if (blockKey === total.key) return total
  return barRows(rows).find((r) => r.key === blockKey) ?? total
}

/** Zones de la ligne choisie, que la carte dessine. */
export function selectedZones(link: ZoneLinkRows, blockKey: string): PrecisionZones {
  return selectedLine(link, blockKey).line.zones
}
