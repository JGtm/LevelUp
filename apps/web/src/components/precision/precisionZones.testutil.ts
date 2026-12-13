import type { PrecisionBlock, PrecisionLine, PrecisionZones } from '@/lib/api/types'

/** Fixtures des tests de pages à silhouette : un bloc dont chaque ligne porte ses zones (construites en code). */

const zonesOf = (hits: number, head: number): PrecisionZones => ({
  state: 'known',
  hits,
  head,
  chest: Math.round(hits * 0.3),
  pelvis: Math.round(hits * 0.05),
  left_arm: Math.round(hits * 0.05),
  right_arm: Math.round(hits * 0.05),
  left_leg: Math.round(hits * 0.05),
  right_leg: Math.round(hits * 0.05),
  none: hits - head - Math.round(hits * 0.3) - 4 * Math.round(hits * 0.05),
})

export const zonedLine = (id: string | undefined, label: string, shots: number, hits: number, head: number): PrecisionLine => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: zonesOf(hits, head),
  head: { state: 'known', head_hits: head, share: head / hits, bar_share: head / hits },
})

export const ZONED_BLOCK: PrecisionBlock = {
  total: zonedLine(undefined, 'Toutes armes', 400, 200, 60),
  weapons: [zonedLine('br75', 'BR75', 250, 120, 50), zonedLine('needler', 'Needler', 100, 60, 6), zonedLine('mk50', 'MK50', 50, 20, 4)],
  zones_capable: true,
  detail: 'available',
  match_count: 1,
}

/** Même bloc pour un titre sans zones (Halo 5) : pas de capacité, zones « unavailable ». */
export const NO_ZONES_BLOCK: PrecisionBlock = {
  ...ZONED_BLOCK,
  zones_capable: false,
  total: { ...ZONED_BLOCK.total, zones: { state: 'unavailable' }, head: { state: 'unavailable' } },
  weapons: (ZONED_BLOCK.weapons ?? []).map((w) => ({ ...w, zones: { state: 'unavailable' }, head: { state: 'unavailable' } })),
}
