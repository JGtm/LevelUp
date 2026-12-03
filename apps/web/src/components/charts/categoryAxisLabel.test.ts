import { describe, expect, it } from 'vitest'

import { categoryAxisLabelOptions, categoryLabels } from './categoryAxisLabel'

describe('categoryAxisLabel', () => {
  it('écrit toutes les étiquettes (jamais d’intervalle automatique qui en masque)', () => {
    expect(categoryAxisLabelOptions(false)).toMatchObject({ interval: 0, rotate: 0 })
    expect(categoryAxisLabelOptions(true)).toMatchObject({ interval: 0, rotate: 30 })
  })

  it('met un nom de plusieurs mots sur plusieurs lignes, sauf quand l’étiquette est penchée', () => {
    expect(categoryLabels(['Dégâts infligés/min', 'Frags/min'], false)).toEqual(['Dégâts\ninfligés/min', 'Frags/min'])
    expect(categoryLabels(['Dégâts infligés/min'], true)).toEqual(['Dégâts infligés/min'])
  })
})
