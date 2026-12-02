/**
 * Tests — fitStageBox (la boîte de la vue 3D : 16:9 fixe, la plus grande qui tienne).
 *
 * Ce qu'ils protègent : que la boîte garde ses proportions quelle que soit la fenêtre (la scène 3D a un champ de vision
 * vertical fixe, donc une boîte plus large montrerait plus de décor au lieu d'agrandir l'image), qu'elle ne soit
 * bornée ni par la forme de la carte ni par le plafond de la toile 2D, et qu'elle ne sorte jamais de la largeur offerte.
 */
import { describe, expect, it } from 'vitest'

import { CANVAS_HEIGHT_CEILING, CANVAS_HEIGHT_MIN } from '../hooks/useReplayView'
import { fitStageBox, STAGE_ASPECT } from './stageBox'

describe('fitStageBox', () => {
  it('écran large limité en hauteur : la hauteur libre décide, la largeur en découle au 16:9', () => {
    expect(fitStageBox(2400, 800)).toEqual({ width: 1422, height: 800 })
  })

  it('écran étroit limité en largeur : la largeur offerte décide, la hauteur en découle au 16:9', () => {
    expect(fitStageBox(800, 900)).toEqual({ width: 800, height: 450 })
  })

  it('garde toujours les proportions, hors arrondi de pixel', () => {
    for (const [w, h] of [[1920, 1000], [1280, 600], [900, 2000], [1366, 720]] as const) {
      const box = fitStageBox(w, h)
      expect(Math.abs(box.width / box.height - STAGE_ASPECT)).toBeLessThan(0.02)
    }
  })

  it('ne dépasse jamais la largeur offerte', () => {
    for (const w of [321, 640, 777, 1024, 1919]) {
      expect(fitStageBox(w, 5000).width).toBeLessThanOrEqual(w)
    }
  })

  it('ne connaît pas le plafond de la toile 2D : au-dessus de 720 px, l image grandit', () => {
    const box = fitStageBox(3000, 1300)
    expect(box.height).toBe(1300)
    expect(box.height).toBeGreaterThan(CANVAS_HEIGHT_CEILING)
  })

  it('plancher : sous la hauteur minimale offerte, la boîte garde le plancher et la page défile', () => {
    expect(fitStageBox(2400, 100)).toEqual({ width: 640, height: CANVAS_HEIGHT_MIN })
    expect(fitStageBox(2400, -50).height).toBe(CANVAS_HEIGHT_MIN)
  })

  it('plancher et largeur étroite : la largeur reste la borne dure, jamais un débordement', () => {
    const box = fitStageBox(400, 100)
    expect(box.width).toBe(400)
    expect(box.height).toBe(225)
  })

  it('largeur pas encore mesurée : pas de largeur, la hauteur libre (au plancher)', () => {
    expect(fitStageBox(0, 700)).toEqual({ width: 0, height: 700 })
    expect(fitStageBox(0, 10).height).toBe(CANVAS_HEIGHT_MIN)
  })

  it('est une fonction pure : mêmes offres, même boîte', () => {
    expect(fitStageBox(1777, 833)).toEqual(fitStageBox(1777, 833))
  })
})
