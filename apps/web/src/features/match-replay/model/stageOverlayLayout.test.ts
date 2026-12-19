/**
 * Tests — stageOverlayLayout (la place de la mini-carte et du fil des éliminations dans la boîte du plan).
 *
 * Ce qu'ils protègent : le côté de la mini-carte (30 % de la hauteur de la boîte, entre 120 et 220 px) ; que le fil plein ne
 * chevauche JAMAIS la mini-carte et reste dans la boîte, quelle que soit la hauteur ; que le fil reste centré tant
 * qu'il y a la place ; que la 2D n'est pas décalée.
 */
import { describe, expect, it } from 'vitest'

import { COTES_FIL_PLAN } from './cotesFilPlan'
import { COTES_MINIMAP, minimapBottomPx, minimapSidePx, planFeedOffsetPx } from './stageOverlayLayout'

const F = COTES_FIL_PLAN.hauteurMaxPx

describe('minimapSidePx', () => {
  it('vaut 30 % de la hauteur de la boîte, arrondi, entre le plancher et le plafond', () => {
    expect(minimapSidePx(471)).toBe(141)
    expect(minimapSidePx(600)).toBe(180)
    expect(minimapSidePx(720)).toBe(216)
  })

  it('donne le côté voulu dans les trois cadres : Standard 141 px, Cinéma et plein écran 220 px (plafond)', () => {
    // Hauteurs de boîte : Standard mesuré à l'écran (471), Cinéma (900, barre de 57 px posée sur le bas), plein écran (1080).
    expect(minimapSidePx(471)).toBe(141)
    expect(minimapSidePx(900, 57)).toBe(COTES_MINIMAP.maxPx)
    expect(minimapSidePx(1080, 57)).toBe(COTES_MINIMAP.maxPx)
  })

  it('garde un plafond de 220 px pour les grandes boîtes : le côté croît puis plafonne', () => {
    let precedent = 0
    for (let h = 400; h <= 3000; h += 50) {
      const cote = minimapSidePx(h)
      expect(cote, `h=${h}`).toBeGreaterThanOrEqual(precedent)
      expect(cote, `h=${h}`).toBeLessThanOrEqual(COTES_MINIMAP.maxPx)
      precedent = cote
    }
    expect(minimapSidePx(1080)).toBe(220)
    expect(minimapSidePx(3000)).toBe(220)
  })

  it('garde un plancher de 120 px pour les petites boîtes', () => {
    expect(minimapSidePx(399)).toBe(COTES_MINIMAP.minPx)
    expect(minimapSidePx(380)).toBe(COTES_MINIMAP.minPx)
    expect(minimapSidePx(350)).toBe(COTES_MINIMAP.minPx)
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
    const h = 380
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
    const h = 380
    const side = minimapSidePx(h)
    const centre = h / 2 + planFeedOffsetPx(h, side)
    const une = COTES_FIL_PLAN.ligneHauteurPx
    expect(centre + une / 2).toBeLessThanOrEqual(h - COTES_MINIMAP.margePx - side)
  })
})

describe('la barre de lecture posée sur le bas de la boîte (Cinéma) : ce que les calques du bas lui laissent', () => {
  const BARRES = [0, 57, 77] as const

  it('la mini-carte se pose au-dessus de la barre : sa marge basse s ajoute à la place de la barre', () => {
    expect(minimapBottomPx(0)).toBe(COTES_MINIMAP.margePx)
    expect(minimapBottomPx(57)).toBe(COTES_MINIMAP.margePx + 57)
  })

  it('son côté reste celui de la boîte seule quand la boîte est haute, barre ou non', () => {
    for (const h of [720, 900, 1024, 1440]) {
      for (const barre of BARRES) expect(minimapSidePx(h, barre), `h=${h} barre=${barre}`).toBe(minimapSidePx(h))
    }
  })

  it('PROPRIÉTÉ : la mini-carte ne passe jamais sous la barre et le fil ne la chevauche jamais, de 200 à 2200 px de haut', () => {
    const { margePx } = COTES_MINIMAP
    for (const barre of BARRES) {
      for (let h = 200; h <= 2200; h += 1) {
        const side = minimapSidePx(h, barre)
        if (side === 0) continue
        const miniBas = h - minimapBottomPx(barre)
        const miniHaut = miniBas - side
        expect(h - miniBas, `h=${h} barre=${barre}`).toBeGreaterThanOrEqual(barre)
        const centre = h / 2 + planFeedOffsetPx(h, side, barre)
        expect(centre + F / 2, `h=${h} barre=${barre}`).toBeLessThanOrEqual(miniHaut)
        expect(centre - F / 2, `h=${h} barre=${barre}`).toBeGreaterThanOrEqual(margePx)
      }
    }
  })

  it('en 2D (pas de mini-carte), le fil plein centré ne descend jamais sous la barre : il monte si la boîte est basse', () => {
    expect(planFeedOffsetPx(900, null, 77)).toBe(0)
    const h = 220
    const offset = planFeedOffsetPx(h, null, 77)
    expect(offset).toBeLessThan(0)
    expect(h / 2 + offset + F / 2).toBeLessThanOrEqual(h - 77)
  })
})
