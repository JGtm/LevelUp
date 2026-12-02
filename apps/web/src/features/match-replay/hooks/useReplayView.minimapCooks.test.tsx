/**
 * Tests — LA CUISSON DES CALQUES STATIQUES PENDANT QUE LA MINI-CARTE SUIT UN JOUEUR (`useReplayView` + `useReplayStaticLayers`).
 *
 * Hypothèse examinée : « la fenêtre de la mini-carte change à chaque image, donc les calques statiques (zones, objectifs,
 * traits du relief) se recuisent à chaque image ». Mesure : elle est FAUSSE, le suivi garde déjà la cuisson tant que le
 * décalage reste dans la marge (`cookIsReusable`). Sur 600 images d'un joueur qui court (0,04 unité par image, soit 2,3 px de
 * toile), la toile cuit 19 fois et non 600 : une cuisson tous les 72 px de décalage. Ce qui coûtait, c'est la SURFACE de chaque
 * cuisson (720 x 720 x densité²) et de chaque image, pas leur nombre.
 *
 * Ce qu'ils prouvent :
 *  1. le nombre de cuissons ne dépend pas du nombre d'images, seulement de la distance parcourue : mêmes cuissons pour 300, 600
 *     ou 1200 images sur la même distance ;
 *  2. un calque cuit pour la mini-carte a la densité de l'affichage (côté affiché x densité de l'écran), pas celle du repère de 720 px ;
 *  3. la 2D ne porte pas de densité réduite : son cadrage est celui d'avant.
 */
import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { metersToGameUnits } from '@/lib/formatters/distance'

import { cookIsReusable, type CanvasView } from '../model/replayView'
import { recordingContext } from '../test/recordingContext'
import { testReplayDoc } from '../test/testDoc'
import type { ObjectiveElementReady } from '../layers/objectivesLayer'
import { useReplayStaticLayers } from '../layers/useReplayStaticLayers'
import { CANVAS_HEIGHT_CEILING, useReplayView } from './useReplayView'

const paintObjectives = vi.hoisted(() => vi.fn())
vi.mock('../layers/objectivesLayer', () => ({ drawObjectivesLayer: paintObjectives }))

const DOC = testReplayDoc({ frameIntervalMs: 50, frameCount: 10, bounds: { minX: 0, minY: 0, maxX: 400, maxY: 200 } })
const RADIUS = metersToGameUnits(18)
const DPR = 2
const REDRAW = () => {}
const ZONES = { zones: [], bigColors: [], fineInk: 'i', locale: 'fr' } as const
const ELEMENTS = [{ role: 'zone', team: 0, x: 10, y: 10, z: 0, kind: 'zone', halfX: 1, halfY: 1 } as ObjectiveElementReady]
const COLOR = () => 'c'
const Z = { min: 0, max: 1 }

beforeEach(() => {
  paintObjectives.mockReset()
  vi.stubGlobal('devicePixelRatio', DPR)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(() => recordingContext().ctx as never)
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

/** La toile en mini-carte de `side` px, cadrée sur un joueur à l'abscisse `x`, et ses calques cuits. */
function useChain({ x, side }: { x: number; side: number | null }) {
  const minimap = side === null ? null : { at: { x, y: 100 }, radiusUnits: RADIUS }
  const { canvasView } = useReplayView({ doc: DOC, width: 1600, freeHeight: 900, minimap, minimapSidePx: side })
  const layers = useReplayStaticLayers({
    view: canvasView,
    redraw: REDRAW,
    follow: minimap !== null,
    zones: ZONES as never,
    heat: { grid: null, ramp: [] },
    reliefLines: null,
    objectives: { elements: ELEMENTS, colorOfTeam: COLOR, neutralOutline: 'o', z: Z },
  })
  return { canvasView, layers }
}

/** Fait courir le joueur de `distance` unités en `images` images, et rend le nombre de cuissons. */
function courir(images: number, distance: number, side: number) {
  const h = renderHook((p: { x: number; side: number | null }) => useChain(p), { initialProps: { x: 100, side } })
  for (let i = 1; i <= images; i++) h.rerender({ x: 100 + (distance * i) / images, side })
  return { ...h, cuissons: paintObjectives.mock.calls.length }
}

describe('mini-carte : cuisson des calques statiques pendant le suivi', () => {
  it('le nombre de cuissons ne dépend pas du nombre d’images, seulement de la distance parcourue', () => {
    const distance = 24 // 600 images x 0,04 unité
    const parImages = [300, 600, 1200].map((n) => {
      paintObjectives.mockReset()
      return courir(n, distance, 160).cuissons
    })
    expect(parImages[0]).toBe(parImages[1])
    expect(parImages[1]).toBe(parImages[2])
    // Une cuisson tous les 72 px de décalage (10 % de la toile) : loin de une par image.
    expect(parImages[1]).toBeGreaterThan(10)
    expect(parImages[1]).toBeLessThan(40)
  })

  it('un joueur immobile ne cuit qu’une fois, quel que soit le nombre d’images', () => {
    expect(courir(1200, 0, 160).cuissons).toBe(1)
  })

  it.each([160, 306, 367])('le calque cuit a la densité de l’affichage pour une mini-carte de %i px', (side) => {
    const h = courir(3, 0.1, side)
    const cuit = h.result.current.layers.objectivesRef.current as HTMLCanvasElement
    expect([cuit.width, cuit.height]).toEqual([Math.round(side * DPR), Math.round(side * DPR)])
    // Avant : 720 x 720 x densité.
    expect(cuit.width).toBeLessThan(CANVAS_HEIGHT_CEILING * DPR)
  })

  it('une mini-carte qui change de côté (fenêtre redimensionnée) recuit à la nouvelle densité', () => {
    const h = renderHook((p: { x: number; side: number | null }) => useChain(p), { initialProps: { x: 100, side: 160 } })
    const avant = h.result.current.canvasView
    h.rerender({ x: 100, side: 306 })
    expect(h.result.current.canvasView.pixelScale).toBeCloseTo(306 / CANVAS_HEIGHT_CEILING, 9)
    expect(cookIsReusable(avant, h.result.current.canvasView)).toBe(false)
    expect(paintObjectives).toHaveBeenCalledTimes(2)
  })

  it('la 2D ne porte aucune densité réduite : le cadrage est celui d’avant', () => {
    const h = renderHook(() => useChain({ x: 100, side: null }))
    const view: CanvasView = h.result.current.canvasView
    expect('pixelScale' in view).toBe(false)
    const cuit = h.result.current.layers.objectivesRef.current as HTMLCanvasElement
    expect([cuit.width, cuit.height]).toEqual([Math.round(view.width * DPR), Math.round(view.height * DPR)])
  })

  it('la densité réduite ne dépasse jamais celle de l’écran, même sur une boîte plus grande que le repère', () => {
    const h = renderHook(() => useChain({ x: 100, side: 1000 }))
    expect(h.result.current.canvasView.pixelScale).toBe(1)
  })
})
