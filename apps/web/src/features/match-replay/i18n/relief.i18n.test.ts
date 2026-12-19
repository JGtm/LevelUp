import { describe, expect, it } from 'vitest'

import { EN_RELIEF, FR_RELIEF } from './relief.i18n'

describe('infobulle du fond Relief du panneau des réglages', () => {
  it('dit la lumière de l’ÉCRAN (haut à gauche, D-15), jamais un point cardinal de la carte', () => {
    expect(FR_RELIEF.backgroundHint).toContain('haut à gauche')
    expect(EN_RELIEF.backgroundHint).toContain('upper left')
    for (const hint of [FR_RELIEF.backgroundHint, EN_RELIEF.backgroundHint]) expect(hint).not.toMatch(/nord|north/i)
  })

  it('la variante avec la part du maillage garde la même lumière, en une seule phrase', () => {
    expect(FR_RELIEF.backgroundMeshFmt(46)).toContain('haut à gauche')
    expect(EN_RELIEF.backgroundMeshFmt(46)).toContain('upper left')
    expect(FR_RELIEF.backgroundMeshFmt(46)).toContain('46 %')
  })
})

describe('le fond « Satellite » du panneau des réglages du rejeu', () => {
  it('se nomme « Satellite » dans chaque langue, jamais « Vue 3D » ni « 3D view » (la vue 3D du rejeu garde son nom)', () => {
    expect(FR_RELIEF.vue3d).toBe('Satellite')
    expect(EN_RELIEF.vue3d).toBe('Satellite')
    for (const hint of [FR_RELIEF.vue3dHint, EN_RELIEF.vue3dHint]) expect(hint).not.toMatch(/vue 3d|3d view/i)
  })
})
