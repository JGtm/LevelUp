/**
 * panelPlacement.test.ts — OÙ SE POSE LE PANNEAU DES RÉGLAGES : au-dessus de la colonne en Standard, sur le bord droit au
 * Cinéma, toujours dans la fenêtre, avec une hauteur maximale qui ne le laisse jamais sortir par le bas.
 */
import { describe, expect, it } from 'vitest'

import { panelPlacement } from './panelPlacement'

const VIEWPORT = { width: 1440, height: 900 }
const WIDTH = 416

describe('panelPlacement', () => {
  it('en Standard, le haut du panneau est celui du plan et son bord gauche celui de la colonne : la carte reste visible', () => {
    const p = panelPlacement('standard', { trigger: { bottom: 56 }, column: { left: 1010 }, block: { top: 96 } }, VIEWPORT, WIDTH)
    expect(p.left).toBe(1010)
    expect(p.top).toBe(96)
    expect(p.maxHeight).toBe(900 - 96 - 8)
  })

  it('au Cinéma, le panneau se pose sur le bord droit de la fenêtre, sous le bouton', () => {
    const p = panelPlacement('cinema', { trigger: { bottom: 48 }, column: null, block: { top: 12 } }, VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
    expect(p.top).toBe(48 + 8)
  })

  it('au Cinéma, la colonne cachée ne compte pas : même avec une colonne mesurée, le bord droit gagne', () => {
    const p = panelPlacement('cinema', { trigger: { bottom: 48 }, column: { left: 20 }, block: { top: 12 } }, VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
  })

  it('en Standard sans colonne mesurable, il se range à droite sous le bouton plutôt que de disparaître', () => {
    const p = panelPlacement('standard', { trigger: { bottom: 48 }, column: null, block: null }, VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
    expect(p.top).toBe(56)
  })

  it('reste dans la fenêtre : une colonne trop à droite ramène le panneau, une fenêtre étroite aussi', () => {
    const droite = panelPlacement('standard', { trigger: { bottom: 56 }, column: { left: 1300 }, block: { top: 96 } }, VIEWPORT, WIDTH)
    expect(droite.left).toBe(1440 - 416 - 8)
    const etroite = panelPlacement('cinema', { trigger: { bottom: 40 }, column: null, block: null }, { width: 380, height: 700 }, WIDTH)
    expect(etroite.left).toBe(8)
  })

  it('la hauteur maximale compte depuis le haut du panneau et ne descend pas sous un plancher, même sur un écran bas', () => {
    const basse = panelPlacement('standard', { trigger: { bottom: 56 }, column: { left: 1010 }, block: { top: 96 } }, { width: 1440, height: 400 }, WIDTH)
    expect(basse.maxHeight).toBe(400 - 96 - 8)
    const tresBasse = panelPlacement('standard', { trigger: { bottom: 56 }, column: { left: 1010 }, block: { top: 380 } }, { width: 1440, height: 400 }, WIDTH)
    expect(tresBasse.maxHeight).toBeGreaterThanOrEqual(240)
    expect(tresBasse.top).toBeLessThanOrEqual(400 - 240)
  })

  it('le haut ne passe jamais sous la marge de la fenêtre', () => {
    const p = panelPlacement('standard', { trigger: { bottom: -40 }, column: { left: 1010 }, block: { top: -300 } }, VIEWPORT, WIDTH)
    expect(p.top).toBe(8)
  })
})
