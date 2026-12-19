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
  head: { state: 'known', head_hits: head, share: head / hits },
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

/** Ligne d'arme servie avec sa classe et son rôle (pastille, filtre et lignes par rôle). */
export const classedLine = (
  id: string,
  label: string,
  weaponClass: string | undefined,
  role: string | undefined,
  shots: number,
  hits: number,
  head = 0,
): PrecisionLine => ({
  ...zonedLine(id, label, shots, hits, head),
  ...(weaponClass ? { weapon_class: weaponClass } : {}),
  ...(role ? { weapon_role: role } : {}),
})

/** Bloc de lignes d'armes données, « Toutes armes » fixe. */
export const blockOf = (weapons: PrecisionLine[], over: Partial<PrecisionBlock> = {}): PrecisionBlock => ({
  total: zonedLine(undefined, 'Toutes armes', 1000, 400, 80),
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 6,
  ...over,
})
