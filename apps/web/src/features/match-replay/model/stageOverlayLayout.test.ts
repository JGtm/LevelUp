/**
 * Tests — stageOverlayLayout (la place de la mini-carte et du fil des éliminations dans la boîte du plan).
 *
 * Ce qu'ils protègent : le côté de la mini-carte (30 % de la hauteur, entre 160 et 300 px) ; que le fil plein ne
 * chevauche JAMAIS la mini-carte et reste dans la boîte, quelle que soit la hauteur ; que le fil reste centré tant
 * qu'il y a la place ; que la 2D n'est pas décalée.
 */
import { describe, expect, it } from 'vitest'

import { COTES_FIL_PLAN } from './cotesFilPlan'
import { COTES_MINIMAP, minimapSidePx, planFeedOffsetPx } from './stageOverlayLayout'

const F = COTES_FIL_PLAN.hauteurMaxPx

describe('minimapSidePx', () => {
  it('vaut 30 % de la hauteur de la boîte, arrondi', () => {
    expect(minimapSidePx(720)).toBe(216)
    expect(minimapSidePx(900)).toBe(270)
  })

  it('est borné entre 160 et 300 px', () => {
    expect(minimapSidePx(450)).toBe(COTES_MINIMAP.minPx)
    expect(minimapSidePx(360)).toBe(COTES_MINIMAP.minPx)
    expect(minimapSidePx(1200)).toBe(COTES_MINIMAP.maxPx)
    expect(minimapSidePx(3000)).toBe(COTES_MINIMAP.maxPx)
  })

  it('cède de la taille quand une boîte très basse ne laisse pas la place du fil plein, jusqu à 0', () => {
    expect(minimapSidePx(250)).toBeLessThan(COTES_MINIMAP.minPx)
    expect(minimapSidePx(250)).toBeGreaterThan(0)
    expect(minimapSidePx(100)).toBe(0)
  })

  it('est une fonction pure : mêmes offres, même côté', () => {
    expect(minimapSidePx(777)).toBe(minimapSidePx(777))
  })
})

describe('planFeedOffsetPx', () => {
  it('2D (pas de mini-carte) : jamais décalé, quelle que soit la hauteur', () => {
    for (const h of [200, 360, 720, 1500]) expect(planFeedOffsetPx(h, null)).toBe(0)
  })

  it('boîte haute : le fil reste centré (décalage nul)', () => {
    for (const h of [600, 720, 900, 1200]) expect(planFeedOffsetPx(h, minimapSidePx(h))).toBe(0)
  })

  it('boîte juste assez basse pour que le centre touche la mini-carte : le fil monte, jamais il ne descend', () => {
    const h = 450
    const offset = planFeedOffsetPx(h, minimapSidePx(h))
    expect(offset).toBeLessThan(0)
  })

  it('PROPRIÉTÉ : le fil plein ne chevauche jamais la mini-carte et reste dans la boîte, de 160 à 2200 px de haut', () => {
    const { margePx } = COTES_MINIMAP
    for (let h = 160; h <= 2200; h += 1) {
      const side = minimapSidePx(h)
      if (side === 0) continue
      const centre = h / 2 + planFeedOffsetPx(h, side)
      const filHaut = centre - F / 2
      const filBas = centre + F / 2
      const miniHaut = h - margePx - side
      expect(filBas, `h=${h}`).toBeLessThanOrEqual(miniHaut)
      expect(filHaut, `h=${h}`).toBeGreaterThanOrEqual(margePx)
    }
  })

  it('un fil de moins de cinq lignes, centré sur le même point, tient a fortiori au-dessus de la mini-carte', () => {
    const h = 450
    const side = minimapSidePx(h)
    const centre = h / 2 + planFeedOffsetPx(h, side)
    const une = COTES_FIL_PLAN.ligneHauteurPx
    expect(centre + une / 2).toBeLessThanOrEqual(h - COTES_MINIMAP.margePx - side)
  })
})
