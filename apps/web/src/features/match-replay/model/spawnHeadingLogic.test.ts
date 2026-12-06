/**
 * spawnHeadingLogic.test.ts — l'ordre des sources du cap d'une apparition (décision D-4) : l'axe du point
 * d'apparition de la variante de carte à moins de 2 m, sinon le premier cap lu dans les 2 s qui suivent,
 * sinon rien (anneau seul).
 */
import { describe, expect, it } from 'vitest'

import {
  nearestSpawnPoint,
  resolveSpawnHeading,
  SPAWN_AIM_WINDOW_MS,
  SPAWN_ATTACH_RADIUS_M,
  type SpawnPoint,
} from './spawnHeadingLogic'

const WINDOW = 60 // 2 s à 30 images par seconde

const points: SpawnPoint[] = [
  { x: 10, y: 0, z: 1, h: 90 },
  { x: 11.5, y: 0, z: 1, h: 270 },
  { x: 50, y: 50, z: 1, h: 0 },
]

describe('les seuils nommés', () => {
  it('2 m pour rattacher une vie à un point, 2 s pour lire un cap', () => {
    expect(SPAWN_ATTACH_RADIUS_M).toBe(2)
    expect(SPAWN_AIM_WINDOW_MS).toBe(2000)
  })
})

describe('nearestSpawnPoint', () => {
  it('rend le point le plus proche à moins de 2 m', () => {
    expect(nearestSpawnPoint(points, { x: 11.3, y: 0, z: 1 })).toEqual(points[1])
    expect(nearestSpawnPoint(points, { x: 10.2, y: 0.1, z: 1 })).toEqual(points[0])
  })

  it('rend null au-delà de 2 m, et la limite est exclue', () => {
    expect(nearestSpawnPoint(points, { x: 20, y: 0, z: 1 })).toBeNull()
    expect(nearestSpawnPoint([{ x: 0, y: 0, z: 0, h: 5 }], { x: 2, y: 0, z: 0 })).toBeNull()
    expect(nearestSpawnPoint([{ x: 0, y: 0, z: 0, h: 5 }], { x: 1.99, y: 0, z: 0 })).not.toBeNull()
  })

  it('compte la hauteur quand elle est connue : un point d’un autre étage n’est pas le bon', () => {
    const autreEtage: SpawnPoint[] = [{ x: 0, y: 0, z: 4, h: 45 }]
    expect(nearestSpawnPoint(autreEtage, { x: 0.2, y: 0, z: 0.1 })).toBeNull()
    expect(nearestSpawnPoint(autreEtage, { x: 0.2, y: 0, z: 3.9 })).toEqual(autreEtage[0])
  })

  it('lit la distance dans le plan quand la hauteur de la vie est inconnue', () => {
    const autreEtage: SpawnPoint[] = [{ x: 0, y: 0, z: 4, h: 45 }]
    expect(nearestSpawnPoint(autreEtage, { x: 0.2, y: 0 })).toEqual(autreEtage[0])
  })

  it('ne rend rien sans point', () => {
    expect(nearestSpawnPoint([], { x: 0, y: 0 })).toBeNull()
    expect(nearestSpawnPoint(undefined, { x: 0, y: 0 })).toBeNull()
    expect(nearestSpawnPoint(null, { x: 0, y: 0 })).toBeNull()
  })
})

describe('resolveSpawnHeading — l’ordre des sources', () => {
  const life = (pts: { t: number; x: number; y: number; z?: number; h?: number }[]) => pts

  it('1. l’axe du point d’apparition l’emporte sur le cap lu', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 100, x: 10.1, y: 0, z: 1, h: 33 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 90, source: 'point' })
  })

  it('1. un axe à 0 degré est une valeur, pas une absence', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 0, x: 50, y: 50, z: 1 }]),
      frame: 0,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 0, source: 'point' })
  })

  it('1. la vie prend l’axe même quand aucun cap n’est lu (apparition initiale)', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 0, x: 10, y: 0, z: 1 }, { t: 400, x: 12, y: 0, z: 1 }]),
      frame: 0,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 90, source: 'point' })
  })

  it('2. sans point à moins de 2 m, le premier cap lu dans les 2 s qui suivent', () => {
    const r = resolveSpawnHeading({
      points: life([
        { t: 100, x: 30, y: 30, z: 1 },
        { t: 110, x: 30, y: 30, z: 1, h: 123 },
        { t: 120, x: 30, y: 30, z: 1, h: 200 },
      ]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 123, source: 'aim' })
  })

  it('2. le cap lu à l’image d’apparition elle-même compte, et 0 est un cap', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 100, x: 30, y: 30, z: 1, h: 0 }, { t: 105, x: 30, y: 30, z: 1, h: 77 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 0, source: 'aim' })
  })

  it('2. la fenêtre est fermée à 2 s : un cap à la dernière image de la fenêtre compte, un cap après non', () => {
    const base = { t: 100, x: 30, y: 30, z: 1 }
    const dedans = resolveSpawnHeading({
      points: life([base, { t: 100 + WINDOW, x: 30, y: 30, z: 1, h: 10 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(dedans).toEqual({ deg: 10, source: 'aim' })
    const dehors = resolveSpawnHeading({
      points: life([base, { t: 100 + WINDOW + 1, x: 30, y: 30, z: 1, h: 10 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(dehors).toEqual({ deg: null, source: 'ring' })
  })

  it('2. un cap lu AVANT l’image d’apparition n’est jamais emprunté', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 50, x: 30, y: 30, z: 1, h: 99 }, { t: 100, x: 30, y: 30, z: 1 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: null, source: 'ring' })
  })

  it('3. ni point ni cap : anneau seul', () => {
    const r = resolveSpawnHeading({
      points: life([{ t: 0, x: 30, y: 30, z: 1 }]),
      frame: 0,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: null, source: 'ring' })
  })

  it('carte sans point (absent, nul ou vide) : cap lu, puis anneau', () => {
    for (const spawns of [undefined, null, []] as const) {
      const lu = resolveSpawnHeading({
        points: life([{ t: 0, x: 10, y: 0, z: 1, h: 15 }]),
        frame: 0,
        spawns,
        windowFrames: WINDOW,
      })
      expect(lu).toEqual({ deg: 15, source: 'aim' })
      const anneau = resolveSpawnHeading({
        points: life([{ t: 0, x: 10, y: 0, z: 1 }]),
        frame: 0,
        spawns,
        windowFrames: WINDOW,
      })
      expect(anneau).toEqual({ deg: null, source: 'ring' })
    }
  })

  it('rattache la vie à la position de l’image d’apparition, pas à celle du premier point', () => {
    // Le premier point est loin du point d'apparition, la position à l'image d'apparition lui est proche.
    const r = resolveSpawnHeading({
      points: life([{ t: 0, x: 40, y: 40, z: 1 }, { t: 100, x: 10, y: 0, z: 1 }]),
      frame: 100,
      spawns: points,
      windowFrames: WINDOW,
    })
    expect(r).toEqual({ deg: 90, source: 'point' })
  })
})
