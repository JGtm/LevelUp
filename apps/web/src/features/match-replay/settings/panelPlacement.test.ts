/**
 * panelPlacement.test.ts — OÙ SE POSE LE PANNEAU DES RÉGLAGES : au-dessus de la colonne en Standard, sur le bord droit du
 * bloc au Cinéma, toujours dans le bloc de la page et dans la fenêtre, sans recouvrir son bouton ni la barre de lecture,
 * avec une hauteur maximale qui ne le laisse jamais sortir par le bas.
 */
import { describe, expect, it } from 'vitest'

import { panelPlacement, type PlacementRects } from './panelPlacement'

const VIEWPORT = { width: 1440, height: 900 }
const WIDTH = 416

/** Un bouton de 32 px dont le bas est `bottom` et le bord gauche `left`. */
const bouton = (bottom: number, left = 900) => ({ left, right: left + 32, bottom })
const rects = (r: Partial<PlacementRects> & Pick<PlacementRects, 'trigger'>): PlacementRects => ({
  column: null, block: null, grid: null, bar: null, ...r,
})

describe('panelPlacement', () => {
  it('en Standard, le haut du panneau est celui du plan et son bord gauche celui de la colonne : la carte reste visible', () => {
    const p = panelPlacement('standard', rects({ trigger: bouton(56), column: { left: 1010 }, block: { top: 96 } }), VIEWPORT, WIDTH)
    expect(p.left).toBe(1010)
    expect(p.top).toBe(96)
    expect(p.maxHeight).toBe(900 - 96 - 8)
  })

  it('au Cinéma, le panneau se pose sur le bord droit de la fenêtre, sous le bouton', () => {
    const p = panelPlacement('cinema', rects({ trigger: bouton(48), block: { top: 12 } }), VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
    expect(p.top).toBe(48 + 8)
  })

  it('au Cinéma, la colonne cachée ne compte pas : même avec une colonne mesurée, le bord droit gagne', () => {
    const p = panelPlacement('cinema', rects({ trigger: bouton(48), column: { left: 20 }, block: { top: 12 } }), VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
  })

  it('en Standard sans colonne mesurable, il se range à droite sous le bouton plutôt que de disparaître', () => {
    const p = panelPlacement('standard', rects({ trigger: bouton(48) }), VIEWPORT, WIDTH)
    expect(p.left).toBe(1440 - 416 - 8)
    expect(p.top).toBe(56)
  })

  it('reste dans la fenêtre : une colonne trop à droite ramène le panneau, une fenêtre étroite aussi', () => {
    const droite = panelPlacement('standard', rects({ trigger: bouton(56), column: { left: 1300 }, block: { top: 96 } }), VIEWPORT, WIDTH)
    expect(droite.left).toBe(1440 - 416 - 8)
    const etroite = panelPlacement('cinema', rects({ trigger: bouton(40) }), { width: 380, height: 700 }, WIDTH)
    expect(etroite.left).toBe(8)
  })

  it('la hauteur maximale compte depuis le haut du panneau et ne descend pas sous un plancher, même sur un écran bas', () => {
    const basse = panelPlacement('standard', rects({ trigger: bouton(56), column: { left: 1010 }, block: { top: 96 } }), { width: 1440, height: 400 }, WIDTH)
    expect(basse.maxHeight).toBe(400 - 96 - 8)
    const tresBasse = panelPlacement('standard', rects({ trigger: bouton(56), column: { left: 1010 }, block: { top: 380 } }), { width: 1440, height: 400 }, WIDTH)
    expect(tresBasse.maxHeight).toBeGreaterThanOrEqual(240)
    expect(tresBasse.top).toBeLessThanOrEqual(400 - 240)
  })

  it('le haut ne passe jamais sous la marge de la fenêtre', () => {
    const p = panelPlacement('standard', rects({ trigger: bouton(-40), column: { left: 1010 }, block: { top: -300 } }), VIEWPORT, WIDTH)
    expect(p.top).toBe(8)
  })
})

describe('panelPlacement — dans le bloc de la page, ni sur le bouton ni sur la barre', () => {
  /** Mesures du 02/12 : Standard 1 440 x 900, grille 34-1406, colonne à 1 045, bouton 1016-1048 x 165-197, barre à 657. */
  const STANDARD = rects({
    trigger: { left: 1016, right: 1048, bottom: 197 },
    column: { left: 1045 }, block: { top: 145 }, grid: { left: 34, right: 1406 }, bar: { top: 657 },
  })
  /** Cinéma 1 366 x 768, grille 16-1350, bas du bouton à 204, barre posée sur le plan à 692. */
  const CINEMA = rects({
    trigger: { left: 1299, right: 1331, bottom: 204 },
    block: { top: 152 }, grid: { left: 16, right: 1350 }, bar: { top: 692 },
  })

  it('Standard : le panneau ne dépasse pas la grille à droite et, croisant le bouton en largeur, passe dessous', () => {
    const p = panelPlacement('standard', STANDARD, VIEWPORT, WIDTH)
    expect(p.left + WIDTH).toBeLessThanOrEqual(1406)
    expect(p.top).toBeGreaterThanOrEqual(197 + 8)
  })

  it('Standard : sa hauteur maximale s’arrête au-dessus de la barre de lecture', () => {
    const p = panelPlacement('standard', STANDARD, VIEWPORT, WIDTH)
    expect(p.top + p.maxHeight).toBeLessThanOrEqual(657 - 8)
  })

  it('Cinéma : le bord droit du panneau est celui de la grille, son haut sous le bouton, son bas au-dessus de la barre', () => {
    const p = panelPlacement('cinema', CINEMA, { width: 1366, height: 768 }, WIDTH)
    expect(p.left + WIDTH).toBe(1350)
    expect(p.top).toBe(204 + 8)
    expect(p.top + p.maxHeight).toBeLessThanOrEqual(692 - 8)
  })

  it('un écran bas : le panneau défile à l’intérieur plutôt que de recouvrir la barre', () => {
    const p = panelPlacement('cinema', { ...CINEMA, bar: { top: 400 } }, { width: 1366, height: 768 }, WIDTH)
    expect(p.top + p.maxHeight).toBeLessThanOrEqual(400 - 8)
    expect(p.maxHeight).toBeGreaterThanOrEqual(120)
  })

  it('une grille plus étroite que le panneau : il reste collé au bord gauche de la grille', () => {
    const p = panelPlacement('cinema', rects({ trigger: bouton(40, 300), grid: { left: 20, right: 380 } }), VIEWPORT, WIDTH)
    expect(p.left).toBe(20)
  })
})
