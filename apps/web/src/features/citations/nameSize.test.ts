import { describe, expect, it } from 'vitest'

import { citationNameSizeClass } from './nameSize'

describe('citationNameSizeClass', () => {
  it('garde 12 px pour un nom court ou moyen', () => {
    expect(citationNameSizeClass('Éliminations')).toBe('text-[12px]')
    expect(citationNameSizeClass('Maîtrise du Marteau')).toBe('text-[12px]')
  })

  it('réduit d’un cran les noms longs relevés sur le parc', () => {
    for (const name of ['Maîtrise du Marteau antigravité', 'Maîtrise de la Carabine à impulsion', 'Artilleur de Warthog lance-roquettes']) {
      expect(citationNameSizeClass(name)).toBe('text-3xs')
    }
  })
})
