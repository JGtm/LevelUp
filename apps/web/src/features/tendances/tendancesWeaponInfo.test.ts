/** L'aide (i) de la carte « Précision par arme » écrit les nombres que le code applique. */
import { describe, expect, it } from 'vitest'

import { getTendancesText } from './i18n'
import { MATRIX_HORIZONS } from './tendancesMatrix.logic'
import { MIN_WEAPON_MONTH_MATCHES } from './tendancesWeaponPrecision.logic'

describe('aide de la précision par arme', () => {
  it('les nombres viennent des constantes, sans variable laissée', () => {
    for (const locale of ['fr', 'en'] as const) {
      const text = getTendancesText(locale).weaponsInfo(MATRIX_HORIZONS[0], 7)
      expect(text).toContain('7')
      expect(text).not.toMatch(/\{\w+\}/)
    }
    expect(getTendancesText('fr').weaponsInfo(MATRIX_HORIZONS[0], MIN_WEAPON_MONTH_MATCHES)).toContain(
      `à partir de ${MIN_WEAPON_MONTH_MATCHES} matchs`,
    )
  })
})
