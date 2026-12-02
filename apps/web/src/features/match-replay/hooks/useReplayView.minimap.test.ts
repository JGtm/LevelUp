/**
 * useReplayView.minimap.test.ts — LE CADRAGE DE LA TOILE QUAND ELLE EST LA MINI-CARTE du rejeu 3D.
 *
 * Ce qui se verrouille :
 *  1. la fenêtre est centrée sur le joueur suivi, son plus petit demi-côté vaut la portée de son radar (le cercle entier du radar est visible) ;
 *  2. l'orientation retenue pour la carte est celle de la mini-carte : le joueur y tombe au centre, quel que
 *     soit le nombre de quarts de tour ;
 *  3. LE CADRAGE DE LA 2D N'EST PAS TOUCHÉ : palier et centre du zoom de l'utilisateur sont intacts pendant la
 *     mini-carte, ses gestes y sont éteints, et il retrouve sa vue telle qu'il l'avait laissée ;
 *  4. sans joueur suivi ou sans portée : la carte entière (la fenêtre du cadre), sans rayon deviné ;
 *  5. LA TAILLE DE DESSIN : un carré fixe (le plafond de hauteur de la 2D) avec la mini-carte, que l'écran réduit ; celle de la 2D (conteneur, hauteur offerte)
 *     ne change pas sans elle, et le cercle du radar reste entier dans la fenêtre carrée.
 */
import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { QUARTER_TURNS, type QuarterTurns } from '@/lib/replay/orientation'
import { testReplayDoc } from '../test/testDoc'
import { turnWorld } from '../test/orientationOracle'
import { projectTo } from '../model/replayView'
import type { MinimapRadar } from '../model/minimapFrame'
import { CANVAS_HEIGHT_CEILING, useReplayView } from './useReplayView'

const DOC = testReplayDoc({
  frameIntervalMs: 50,
  frameCount: 10,
  bounds: { minX: 0, minY: 0, maxX: 400, maxY: 200 },
})
const span = (b: { minX: number; maxX: number }) => b.maxX - b.minX
const smallest = (b: { minX: number; maxX: number; minY: number; maxY: number }) => Math.min(b.maxX - b.minX, b.maxY - b.minY)

function mount(minimap: MinimapRadar | null, turns: QuarterTurns = 0) {
  return renderHook(
    ({ mm }: { mm: MinimapRadar | null }) => useReplayView({ doc: DOC, turns, width: 1200, freeHeight: 600, minimap: mm }),
    { initialProps: { mm: minimap } },
  )
}

describe('useReplayView — la mini-carte', () => {
  it('centre la fenêtre sur le joueur suivi ; le plus petit demi-côté vaut la portée du radar', () => {
    const { result } = mount({ at: { x: 150, y: 80 }, radiusUnits: 10 })
    const b = result.current.canvasView.bounds
    expect(smallest(b)).toBeCloseTo(20, 9)
    expect((b.minX + b.maxX) / 2).toBeCloseTo(150, 9)
    expect((b.minY + b.maxY) / 2).toBeCloseTo(80, 9)
    // Le joueur tombe au milieu de la toile.
    const px = projectTo(result.current.canvasView, { x: 150, y: 80 })
    expect(px.x).toBeCloseTo(result.current.renderWidth / 2, 6)
    expect(px.y).toBeCloseTo(result.current.renderHeight / 2, 6)
  })

  it.each(QUARTER_TURNS)('à %i quart(s) de tour, le joueur suivi tombe au milieu de la toile', (turns) => {
    const { result } = mount({ at: { x: 150, y: 80 }, radiusUnits: 10 }, turns)
    expect(result.current.turns).toBe(turns)
    const v = result.current.canvasView
    const px = projectTo(v, { x: 150, y: 80 })
    expect(px.x).toBeCloseTo(result.current.renderWidth / 2, 6)
    expect(px.y).toBeCloseTo(result.current.renderHeight / 2, 6)
    expect(smallest(v.bounds)).toBeCloseTo(20, 9)
    // La carte ne tourne pas avec le joueur : un autre point garde sa place relative d'après le quart de tour retenu.
    const a = projectTo(v, { x: 160, y: 80 })
    const turned = turnWorld({ x: 160, y: 80 }, turns, DOC.bounds)
    const centre = turnWorld({ x: 150, y: 80 }, turns, DOC.bounds)
    const scale = (v.width - 2 * v.pad) / span(v.bounds)
    expect(a.x - px.x).toBeCloseTo((turned.x - centre.x) * scale, 6)
    expect(a.y - px.y).toBeCloseTo(-(turned.y - centre.y) * scale, 6)
  })

  it('le zoom de la 2D est intact pendant la mini-carte, et revient tel quel', () => {
    const { result, rerender } = mount(null)
    act(() => result.current.zoom.zoomIn())
    act(() => result.current.zoom.zoomIn())
    act(() => result.current.zoom.panStep(1, 1))
    const { level, center } = result.current.zoom
    const cadrage2d = result.current.canvasView.bounds
    expect(level).toBe(2)

    rerender({ mm: { at: { x: 300, y: 150 }, radiusUnits: 10 } })
    expect(smallest(result.current.canvasView.bounds)).toBeCloseTo(20, 9)
    expect(result.current.zoom.level).toBe(level)
    expect(result.current.zoom.center).toEqual(center)
    // Les gestes de cadrage sont éteints tant que la mini-carte est à l'écran.
    const z = result.current.zoom
    expect([z.canZoomIn, z.canZoomOut, z.canPan]).toEqual([false, false, false])
    act(() => {
      z.zoomIn()
      z.zoomOut()
      z.reset()
      z.panStep(-1, 0)
      z.panBy(50, 50)
      z.zoomAt(1, { x: 0, y: 0 })
      z.focusOn({ x: 10, y: 10 }, 3)
    })
    expect(result.current.zoom.level).toBe(level)
    expect(result.current.zoom.center).toEqual(center)

    rerender({ mm: null })
    expect(result.current.canvasView.bounds).toEqual(cadrage2d)
    expect(result.current.zoom.level).toBe(level)
    expect(result.current.zoom.canZoomOut).toBe(true)
  })

  it('suit le joueur à chaque position sans toucher au zoom', () => {
    const { result, rerender } = mount({ at: { x: 100, y: 100 }, radiusUnits: 10 })
    rerender({ mm: { at: { x: 200, y: 120 }, radiusUnits: 10 } })
    const b = result.current.canvasView.bounds
    expect((b.minX + b.maxX) / 2).toBeCloseTo(200, 9)
    expect((b.minY + b.maxY) / 2).toBeCloseTo(120, 9)
    expect(result.current.zoom.level).toBe(1)
  })

  it.each([
    ['sans joueur suivi', { at: null, radiusUnits: 10 }],
    ['sans portée connue', { at: { x: 150, y: 80 }, radiusUnits: null }],
  ] as const)('%s : la carte entière, dans le cadre carré de la mini-carte', (_nom, minimap) => {
    const { result } = mount(minimap)
    const b = result.current.canvasView.bounds
    // Le cadre est un carré qui contient toute la scène, centré dessus : aucun rayon deviné, rien de rogné.
    expect(span(b)).toBeCloseTo(b.maxY - b.minY, 9)
    expect(b.minX).toBeLessThanOrEqual(0)
    expect(b.maxX).toBeGreaterThanOrEqual(400)
    expect(b.minY).toBeLessThanOrEqual(0)
    expect(b.maxY).toBeGreaterThanOrEqual(200)
    expect((b.minX + b.maxX) / 2).toBeCloseTo(200, 9)
    expect((b.minY + b.maxY) / 2).toBeCloseTo(100, 9)
  })
})

describe('useReplayView — la taille de dessin de la mini-carte', () => {
  it('est un carré du plafond de hauteur de la 2D, quelle que soit la forme du conteneur et même sans joueur suivi', () => {
    for (const mm of [{ at: { x: 150, y: 80 }, radiusUnits: 10 }, { at: null, radiusUnits: null }]) {
      const { result } = mount(mm)
      expect(result.current.renderWidth).toBe(CANVAS_HEIGHT_CEILING)
      expect(result.current.renderHeight).toBe(CANVAS_HEIGHT_CEILING)
    }
  })

  it('le cercle du radar reste entier : la fenêtre est carrée et ses deux côtés valent deux fois la portée', () => {
    const { result } = mount({ at: { x: 150, y: 80 }, radiusUnits: 10 })
    const b = result.current.canvasView.bounds
    expect(b.maxX - b.minX).toBeCloseTo(20, 9)
    expect(b.maxY - b.minY).toBeCloseTo(20, 9)
  })

  it('la 2D ne change pas : sans côté demandé, la taille de dessin suit le conteneur et la hauteur offerte', () => {
    const sans = mount(null).result.current
    expect(sans.renderWidth).toBe(1200)
    expect(sans.renderHeight).toBe(sans.screen.height)
    expect(sans.renderHeight).not.toBe(sans.renderWidth)
  })

  it('largeur pas encore mesurée : pas de dessin, comme en 2D', () => {
    const { result } = renderHook(() => useReplayView({ doc: DOC, width: 0, freeHeight: 600, minimap: { at: null, radiusUnits: null } }))
    expect(result.current.renderWidth).toBe(0)
  })
})
