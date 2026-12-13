/**
 * Jeu de données de la carte « Précision par arme » : une ligne « Toutes armes », deux armes
 * (BR75, Disrupteur : toutes deux avec leur part de têtes) et une arme jamais tirée dans l'année.
 */
import type {
  TrendsWeaponCells,
  TrendsWeaponHorizonCell,
  TrendsWeaponMonthCell,
  TrendsWeaponRow,
} from '@/lib/api/types'

import { MONTHS } from './tendances.fixture'

/** Douze mois ; `cells[i]` absent = mois sans match (`matches: 0`). */
export function weaponMonths(
  cells: Record<number, Partial<TrendsWeaponMonthCell>>,
): TrendsWeaponMonthCell[] {
  return MONTHS.map((_, i) => {
    const cell = cells[i]
    return cell === undefined ? { matches: 0, shots: 0, hits: 0 } : { matches: 20, shots: 200, hits: 80, ...cell }
  })
}

/** Les horizons 365, 90, 30 et 7 ; `overrides` remplace une cellule par nombre de jours. */
export function weaponHorizons(
  overrides: Partial<Record<number, Partial<TrendsWeaponHorizonCell>>> = {},
): TrendsWeaponHorizonCell[] {
  return [365, 90, 30, 7].map((days) => ({
    days,
    matches: 40,
    shots: 400,
    hits: 160,
    ...overrides[days],
  }))
}

export function weaponCells(
  months: Record<number, Partial<TrendsWeaponMonthCell>>,
  horizons: Partial<Record<number, Partial<TrendsWeaponHorizonCell>>> = {},
): TrendsWeaponCells {
  return { months: weaponMonths(months), horizons: weaponHorizons(horizons) }
}

/** Les lignes de la carte, têtes comprises (Halo Infinite). */
export function weaponRows(): TrendsWeaponRow[] {
  return [
    {
      label: 'Toutes armes',
      head_state: 'known',
      accuracy: weaponCells(
        { 0: { value: 0.41, z: 0.3 }, 11: { value: 0.45, z: 1.2 } },
        { 365: { value: 0.42, z: 0.5 }, 7: { value: 0.46, z: 3.4, prev_value: 0.401 } },
      ),
      heads: weaponCells(
        { 0: { value: 0.17, z: -0.2 } },
        { 365: { value: 0.18, z: 0 } },
      ),
    },
    {
      weapon_id: 'br75',
      label: 'BR75',
      head_state: 'known',
      accuracy: weaponCells(
        { 0: { value: 0.429, z: -1, shots: 212, hits: 91 }, 1: { matches: 3, shots: 40, hits: 12 } },
        { 365: { value: 0.43, z: 0.4 }, 7: { value: 0.429, z: 2, prev_value: 0.401, shots: 212, hits: 91 } },
      ),
      heads: weaponCells(
        { 0: { value: 0.29, z: 1, shots: 212, hits: 91 } },
        { 365: { value: 0.3, z: 0.2 } },
      ),
    },
    {
      weapon_id: 'disrupteur',
      label: 'Disrupteur',
      head_state: 'known',
      accuracy: weaponCells({ 0: { value: 0.5, z: 0 } }, { 365: { value: 0.5, z: 0 } }),
      heads: weaponCells({ 0: { value: 0.09, z: 0, hits: 40 } }, { 365: { value: 0.09, z: 0 } }),
    },
    {
      weapon_id: 'sentinelle',
      label: 'Sentinelle',
      head_state: 'known',
      accuracy: { months: weaponMonths({}), horizons: weaponHorizons({ 365: { matches: 0, shots: 0, hits: 0 }, 90: { matches: 0, shots: 0, hits: 0 }, 30: { matches: 0, shots: 0, hits: 0 }, 7: { matches: 0, shots: 0, hits: 0 } }) },
      heads: { months: weaponMonths({}), horizons: weaponHorizons({ 365: { matches: 0, shots: 0, hits: 0 }, 90: { matches: 0, shots: 0, hits: 0 }, 30: { matches: 0, shots: 0, hits: 0 }, 7: { matches: 0, shots: 0, hits: 0 } }) },
    },
  ]
}

/** Halo 5 : précision seule, la tête n'est pas fournie. */
export function weaponRowsNoHeads(): TrendsWeaponRow[] {
  return weaponRows()
    .filter((r) => r.head_state === 'known' && r.weapon_id !== 'sentinelle')
    .map((r) => ({ label: r.label, weapon_id: r.weapon_id, head_state: 'unavailable', accuracy: r.accuracy }))
}
