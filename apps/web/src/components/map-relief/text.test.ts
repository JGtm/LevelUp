/**
 * Tests - text : le fond « Satellite » des commandes de la Tactique et d'« Occupation du terrain ».
 */
import { describe, expect, it } from 'vitest'

import { KNOWN_LOCALES } from '@/lib/i18n/generated/locales'

import { RELIEF_VIEW_TEXT } from './text'

describe('RELIEF_VIEW_TEXT - le fond Satellite', () => {
  it('se nomme « Satellite » dans chaque langue de config/locales.toml, avec une infobulle', () => {
    for (const locale of KNOWN_LOCALES) {
      expect(RELIEF_VIEW_TEXT[locale].vue3d).toBe('Satellite')
      expect(RELIEF_VIEW_TEXT[locale].vue3dHint.length).toBeGreaterThan(10)
    }
  })

  it('aucun texte du fond ne dit plus « Vue 3D » ni « 3D view »', () => {
    for (const locale of KNOWN_LOCALES) {
      const { vue3d, vue3dHint } = RELIEF_VIEW_TEXT[locale]
      expect(`${vue3d} ${vue3dHint}`).not.toMatch(/vue 3d|3d view/i)
    }
  })
})
