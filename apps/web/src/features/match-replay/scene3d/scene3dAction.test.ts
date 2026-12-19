/**
 * Tests de l'adaptation de l'action de la page à la scène : les encres que seule la 3D lit, la date fractionnaire
 * des tirs (lue dans le document brut de la scène) et les noms de la source d'un tir de véhicule.
 */
import { describe, expect, it, vi } from 'vitest'

import type { ServedReplayDocument } from '@jgtm/infinite-theater-3d-scene'

import type { ReplayInks } from '../layers/useReplayInks'
import type { ShotFxEntry, VehicleShotSource } from '../model/shotFx'
import { normalizeMapObjectives } from '../layers/objectivesLayer'
import { pageAction3dOf, sceneActionOf, sceneInksOf, type PageAction } from './scene3dAction'

vi.mock('@/lib/accessibility/resolveToken', () => ({ resolveToken: (token: string) => `ink:${token}` }))
vi.mock('@/lib/accessibility/scales', () => ({ shiftLightness: (color: string, step: number) => `${color}@${step}` }))

const INKS = {
  fx: { tint: { kinetic: 'k', neutral: 'n' }, core: 'c' },
  shroud: { core: 'sc', glow: 'sg' },
} as unknown as ReplayInks

function shot(over: Partial<ShotFxEntry> = {}): ShotFxEntry {
  return { frame: 10, slot: 2, x: 0, y: 0, h: null, fam: 'plain', tint: 'neutral', seed: 12, vehicleShot: null, ...over }
}

const actionOf = (shotFx: ShotFxEntry[]): PageAction => ({ shotFx }) as unknown as PageAction
const docOf = (frameIntervalMs: number | undefined, shots: { t: number; slot: number; o?: number }[]): ServedReplayDocument =>
  ({ frameIntervalMs, shots }) as unknown as ServedReplayDocument

describe('sceneInksOf', () => {
  it('ajoute aux encres de la 2D ce que seule la 3D lit, sans toucher le reste', () => {
    const inks = sceneInksOf(INKS)
    expect(inks.body).toEqual({ overshield: 'ink:legendary' })
    expect(inks.shroud).toEqual({ core: 'sc', glow: 'sg', cell: 'sg@-0.3' })
    expect(inks.fx.tint).toEqual({ kinetic: 'k', neutral: 'n', plasma_green: 'n' })
    expect(inks.fx.core).toBe('c')
  })
})

describe('sceneActionOf', () => {
  it('date un tir à l’image fractionnaire : l’image, plus son décalage ramené au pas de la grille', () => {
    const out = sceneActionOf(actionOf([shot({ index: 0 })]), docOf(100, [{ t: 10, slot: 2, o: 25 }]))
    expect(out.shotFx[0]?.time).toBe(10.25)
    expect(out.shotFx[0]?.frame).toBe(10)
  })

  it('laisse un tir à l’image entière : sans rang (rafale), sans pas de grille, sans décalage, ou si le document diffère', () => {
    const doc = docOf(100, [{ t: 10, slot: 2, o: 25 }])
    expect(sceneActionOf(actionOf([shot()]), doc).shotFx[0]?.time).toBe(10)
    expect(sceneActionOf(actionOf([shot({ index: 0 })]), docOf(undefined, [{ t: 10, slot: 2, o: 25 }])).shotFx[0]?.time).toBe(10)
    expect(sceneActionOf(actionOf([shot({ index: 0 })]), docOf(100, [{ t: 10, slot: 2 }])).shotFx[0]?.time).toBe(10)
    expect(sceneActionOf(actionOf([shot({ index: 0 })]), docOf(100, [{ t: 11, slot: 2, o: 25 }])).shotFx[0]?.time).toBe(10)
    expect(sceneActionOf(actionOf([shot({ index: 3 })]), doc).shotFx[0]?.time).toBe(10)
  })

  it('donne à la source d’un tir de véhicule et à son montage les noms de la scène', () => {
    const source: VehicleShotSource = {
      mount: { classe: 'tourelle', ax: 0.1, ay: -0.2, reach: 0.3 },
      arme: 'vehicule',
      family: 'warthog',
      headingDeg: 90,
      shooterHeadingDeg: null,
    }
    const out = sceneActionOf(actionOf([shot({ vehicleShot: source })]), docOf(100, []))
    expect(out.shotFx[0]?.vehicleShot).toEqual({
      mount: { mountClass: 'turret', ax: 0.1, ay: -0.2, reach: 0.3 },
      weaponSource: 'vehicle',
      family: 'warthog',
      headingDeg: 90,
      shooterHeadingDeg: null,
    })
    const byPlayer = sceneActionOf(
      actionOf([shot({ vehicleShot: { ...source, mount: null, arme: 'joueur' } })]),
      docOf(100, []),
    )
    expect(byPlayer.shotFx[0]?.vehicleShot).toMatchObject({ mount: null, weaponSource: 'player' })
  })
})

describe('objectifs de la carte', () => {
  it('une zone de colline du document arrive à la scène avec son étendue verticale et son type, un repère avec 0', () => {
    const objectifs = normalizeMapObjectives({
      zones: [
        { role: 'koth_hill', team: -1, x: 8, y: 2, z: 5, family: 'cylinder', radius: 3, fwdX: 1, fwdY: 0, upZ: 6.5, downZ: 1.5, typeId: 4242 },
      ],
      markers: [{ role: 'flag_spawn', team: 0, x: 1, y: 1, z: 1 }],
    })
    const action = pageAction3dOf({ mapObjectives: objectifs, inks: INKS, show: {}, baseFps: 20 } as unknown as Parameters<typeof pageAction3dOf>[0])
    const [zone, repere] = action.mapObjectives
    expect(zone).toMatchObject({ kind: 'zone', upZ: 6.5, downZ: 1.5, typeId: 4242 })
    expect(zone.upZ).toBeGreaterThan(0)
    expect(repere).toMatchObject({ kind: 'marker', upZ: 0, downZ: 0, typeId: 0 })
  })
})

describe('sceneActionOf sans document', () => {
  it('laisse chaque tir à son image entière (pas nul), sans inventer de document', () => {
    const out = sceneActionOf(actionOf([shot({ index: 0 }), shot({ frame: 40, slot: 3 })]), undefined)
    expect(out.shotFx.map((fx) => fx.time)).toEqual([10, 40])
  })
})
