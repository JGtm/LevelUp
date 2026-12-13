/**
 * Jeu de données de la carte « Zones touchées » : les huit lignes de zones d'une arme (le BR75 de
 * `tendancesWeaponPrecision.fixture`), avec un mois sous le seuil, un mois sans match et un horizon
 * comparé. `weapon_zones` complet, ou à l'état « zones inconnues ».
 */
import type { TrendsWeaponCells, TrendsWeaponZones, TrendsZoneRow } from '@/lib/api/types'

import { weaponCells, weaponHorizons, weaponMonths } from './tendancesWeaponPrecision.fixture'

const ZONE_KEYS = ['head', 'chest', 'pelvis', 'left_arm', 'right_arm', 'left_leg', 'right_leg', 'none'] as const

/** Une ligne de zone : mois 0 et 11 renseignés, mois 1 sous le seuil (3 matchs), les autres sans match. */
function zoneCells(value: number): TrendsWeaponCells {
  return weaponCells(
    {
      0: { value, z: -1, matches: 22, hits: 412 },
      1: { matches: 3, shots: 40, hits: 12 },
      11: { value: value + 0.04, z: 2, matches: 24, hits: 450 },
    },
    {
      365: { value, z: 0.4, hits: 1200 },
      90: { value: value + 0.03, z: 1.4, prev_value: value - 0.03, hits: 600 },
    },
  )
}

function emptyCells(): TrendsWeaponCells {
  const none = { matches: 0, shots: 0, hits: 0 }
  return {
    months: weaponMonths({}),
    horizons: weaponHorizons({ 365: none, 90: none, 30: none, 7: none }),
  }
}

export function zoneRows(known = true): TrendsZoneRow[] {
  const values = [0.34, 0.28, 0.12, 0.05, 0.06, 0.04, 0.05, 0.06]
  return ZONE_KEYS.map((zone, i) => ({ zone, cells: known ? zoneCells(values[i]) : emptyCells() }))
}

export function weaponZones(overrides: Partial<TrendsWeaponZones> = {}): TrendsWeaponZones {
  return {
    weapons: [
      { weapon_id: '', label: 'Toutes armes' },
      { weapon_id: 'br75', label: 'BR75' },
      { weapon_id: 'disrupteur', label: 'Disrupteur' },
    ],
    selected_weapon_id: '',
    state: 'known',
    rows: zoneRows(),
    ...overrides,
  }
}
