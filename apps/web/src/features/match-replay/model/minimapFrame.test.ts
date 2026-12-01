/**
 * Tests — le cadrage de la mini-carte du rejeu 3D : centrée sur le joueur suivi, demi-largeur = portée de son radar.
 *
 * Ce qu'ils protègent :
 *  1. Joueur suivi ET portée connue : la fenêtre est centrée sur lui, sa demi-largeur vaut la portée en unités du jeu.
 *  2. L'orientation choisie pour la carte est respectée : la fenêtre se lit dans le repère tourné, et le même joueur
 *     y tombe au même endroit que dans la projection 2D.
 *  3. Pas de joueur (ou pas de position), ou portée absente : la carte entière, jamais un rayon deviné.
 *  4. Une portée plus large que la carte retombe sur la carte entière.
 *  5. La portée en mètres se convertit par le facteur du dépôt, et une portée inexploitable est une portée inconnue.
 */
import { describe, expect, it } from 'vitest'

import { METERS_PER_GAME_UNIT } from '@/lib/formatters/distance'
import { orientBounds, viewOrientation, type QuarterTurns } from '@/lib/replay/orientation'
import type { ReplayBounds } from '@/lib/api/types'

import { frameBounds, visibleBounds } from '../../../lib/replay/replayLogic'
import { minimapBounds, radarRadiusUnits } from './minimapFrame'

const SCENE: ReplayBounds = { minX: 0, maxX: 400, minY: 0, maxY: 200, minZ: -5, maxZ: 15 }
const span = (b: ReplayBounds) => ({ w: b.maxX - b.minX, h: b.maxY - b.minY })
const centre = (b: ReplayBounds) => ({ x: (b.minX + b.maxX) / 2, y: (b.minY + b.maxY) / 2 })

/** Le cadre d'une toile 1000 x 500 (marge 24) sur la scène tournée de `turns` quarts de tour. */
function frameOf(turns: QuarterTurns) {
  const turned = orientBounds(SCENE, turns)
  return { frame: frameBounds(turned, 1000, 500, 24), orient: viewOrientation(turns, SCENE) }
}

describe('minimapBounds', () => {
  it('centre la fenêtre sur le joueur, demi-largeur = la portée du radar', () => {
    const { frame, orient } = frameOf(0)
    const b = minimapBounds(frame, orient, { at: { x: 150, y: 80 }, radiusUnits: 10 })
    expect(centre(b)).toEqual({ x: 150, y: 80 })
    expect(span(b).w).toBeCloseTo(20, 9)
    // Même forme que la toile : la hauteur suit la largeur au rapport du cadre.
    expect(span(b).h / span(b).w).toBeCloseTo(span(frame).h / span(frame).w, 9)
    expect(b.minZ).toBe(SCENE.minZ)
    expect(b.maxZ).toBe(SCENE.maxZ)
  })

  it('reste centrée sur le joueur au bord de la carte, sans se décaler', () => {
    const { frame, orient } = frameOf(0)
    const b = minimapBounds(frame, orient, { at: { x: 2, y: 3 }, radiusUnits: 10 })
    expect(centre(b)).toEqual({ x: 2, y: 3 })
  })

  it.each([0, 1, 2, 3] as QuarterTurns[])('respecte l’orientation de la carte : %i quart(s) de tour', (turns) => {
    const { frame, orient } = frameOf(turns)
    const at = { x: 120, y: 60 }
    const b = minimapBounds(frame, orient, { at, radiusUnits: 10 })
    expect(span(b).w).toBeCloseTo(20, 9)
    // Le joueur, tourné comme la carte, est au centre de la fenêtre.
    const turned = orient ? rotated(at, orient.turns, orient.pivot) : at
    expect(centre(b).x).toBeCloseTo(turned.x, 9)
    expect(centre(b).y).toBeCloseTo(turned.y, 9)
  })

  it('sans joueur suivi : la carte entière, comme la 2D à 1x', () => {
    const { frame, orient } = frameOf(0)
    const entiere = minimapBounds(frame, orient, { at: null, radiusUnits: 10 })
    expect(entiere).toEqual(visibleBounds(frame, 1, centre(frame).x, centre(frame).y))
  })

  it.each([null, 0, -3, Number.NaN, Number.POSITIVE_INFINITY])('portée %s : la carte entière, jamais un rayon deviné', (radiusUnits) => {
    const { frame, orient } = frameOf(0)
    const b = minimapBounds(frame, orient, { at: { x: 150, y: 80 }, radiusUnits })
    expect(b).toEqual(visibleBounds(frame, 1, centre(frame).x, centre(frame).y))
  })

  it('une portée plus large que la carte retombe sur la carte entière', () => {
    const { frame, orient } = frameOf(0)
    const b = minimapBounds(frame, orient, { at: { x: 150, y: 80 }, radiusUnits: span(frame).w })
    expect(b).toEqual(visibleBounds(frame, 1, centre(frame).x, centre(frame).y))
  })
})

describe('radarRadiusUnits', () => {
  it('convertit les mètres en unités du jeu par le facteur du dépôt', () => {
    expect(radarRadiusUnits(18)).toBeCloseTo(18 / METERS_PER_GAME_UNIT, 12)
    expect(radarRadiusUnits(24)).toBeCloseTo(24 / METERS_PER_GAME_UNIT, 12)
  })

  it.each([null, undefined, 0, -1, Number.NaN, Number.POSITIVE_INFINITY])('portée %s : inconnue', (metres) => {
    expect(radarRadiusUnits(metres)).toBeNull()
  })
})

/** Le quart de tour horaire autour du pivot, écrit ici à part pour ne pas relire la fonction testée. */
function rotated(p: { x: number; y: number }, turns: QuarterTurns, pivot: { x: number; y: number }) {
  const dx = p.x - pivot.x
  const dy = p.y - pivot.y
  const [rx, ry] = [[dx, dy], [dy, -dx], [-dx, -dy], [-dy, dx]][turns]
  return { x: pivot.x + rx, y: pivot.y + ry }
}
