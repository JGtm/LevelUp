/**
 * sceneDocument.test.ts — le document complet du bureau, fabriqué pour la scène : les champs que le document public ne
 * publie pas traversent, `damage` devient `damages` (sans les lignes sans victime), `actions` est dérivée, `shots[].o`
 * vaut 0 quand il manque ; le plein débit des pistes et des projectiles, la pose des accroches et la détonation des lancers
 * sont relus comme la frontière de la scène les relit.
 */
import { describe, expect, it } from 'vitest'

import { testReplayDoc } from '../test/testDoc'
import { sceneDocumentOf, type FullReplayJson } from './sceneDocument'

function raw(extra: Record<string, unknown>): FullReplayJson {
  return { ...testReplayDoc(), ...extra } as unknown as FullReplayJson
}

describe('sceneDocumentOf', () => {
  it('les champs du schéma 127 et les causes traversent tels quels', () => {
    const ammoReads = [{ slot: 1, t: 2, ms: 3, w: 4, src: 'k', mag: 5 }]
    const drawnWeapons = [{ slot: 1, t: 2, d: 3 }]
    const killCauses = [{ feedMs: 10, killer: 'x-a', class: 'melee' }]
    const doc = sceneDocumentOf(raw({ ammoReads, drawnWeapons, killCauses }))
    expect(doc.ammoReads).toEqual(ammoReads)
    expect(doc.drawnWeapons).toEqual(drawnWeapons)
    expect(doc.killCauses).toEqual(killCauses)
  })

  it('`damage` devient `damages` et écarte les lignes sans victime', () => {
    const doc = sceneDocumentOf(raw({ damage: [{ t: 1, body: 1, shield: 0, effect: 'a', slot: 4, by: 2 }, { t: 2, body: 1, shield: 0, effect: 'a' }] }))
    expect(doc.damages).toHaveLength(1)
    expect(doc.damages[0]).toMatchObject({ slot: 4, by: 2 })
  })

  it('`shots[].o` vaut 0 quand il manque et se garde quand il est là', () => {
    const doc = sceneDocumentOf(raw({ shots: [{ t: 1, x: 0, y: 0, slot: 1 }, { t: 2, x: 0, y: 0, slot: 1, o: 7 }] }))
    expect(doc.shots.map((s) => s.o)).toEqual([0, 7])
  })

  it('sans les champs complets : des listes vides, jamais undefined', () => {
    const doc = sceneDocumentOf(raw({}))
    expect(doc.ammoReads).toEqual([])
    expect(doc.drawnWeapons).toEqual([])
    expect(doc.killCauses).toEqual([])
    expect(doc.actions).toEqual([])
    expect(doc.damages).toEqual([])
  })
})

/** Les champs que la scène lit sur une piste et un projectile, que les types du contrat ne portent pas. */
interface Lu {
  tracks: { fullRate?: Record<string, number[]> }[]
  projectiles: { p: unknown[]; z?: number[]; fullRate?: Record<string, number[]>; attach?: unknown }[]
}

describe('sceneDocumentOf : le plein débit relu comme la scène le relit', () => {
  const FRAME_MS = 50
  const lu = (doc: FullReplayJson) => sceneDocumentOf(doc) as unknown as Lu & ReturnType<typeof sceneDocumentOf>

  it('piste : colonnes différentielles décodées en images, unités du monde et degrés', () => {
    const doc = lu(
      raw({
        frameIntervalMs: FRAME_MS,
        tracks: [
          {
            slot: 1,
            points: [],
            fullRate: {
              t: [100, 50, 50],
              x: [1234, 100, -34],
              y: [-500, 0, 250],
              z: [10, 10, 10],
              gaps: [2],
              aimT: [100, 100],
              h: [0, 1024],
              p: [1024, -1024],
            },
          },
        ],
      }),
    )
    const fr = doc.tracks[0].fullRate
    expect(fr?.t).toEqual([2, 3, 4])
    expect(fr?.x).toEqual([12.34, 13.34, 13])
    expect(fr?.y).toEqual([-5, -5, -2.5])
    expect(fr?.z).toEqual([0.1, 0.2, 0.3])
    expect(fr?.gaps).toEqual([2])
    expect(fr?.aimT).toEqual([2, 4])
    expect(fr?.h[0]).toBeCloseTo((0.5 * 360) / 4096, 9)
    expect(fr?.h[1]).toBeCloseTo((1024.5 * 360) / 4096, 9)
    expect(fr?.p[0]).toBeCloseTo((1024.5 * 360) / 2048 - 180, 9)
    expect(fr?.p[1]).toBeCloseTo((0.5 * 360) / 2048 - 180, 9)
  })

  it('piste sans visée : `aimT`, `h` et `p` sont des tableaux vides, jamais absents', () => {
    const doc = lu(
      raw({
        frameIntervalMs: FRAME_MS,
        tracks: [{ slot: 2, points: [], fullRate: { t: [50], x: [100], y: [200], z: [300] } }],
      }),
    )
    const fr = doc.tracks[0].fullRate
    expect(fr?.aimT).toEqual([])
    expect(fr?.h).toEqual([])
    expect(fr?.p).toEqual([])
    expect(fr?.gaps).toEqual([])
    expect(fr?.x).toEqual([1])
  })

  it('piste sans plein débit, ou document sans `frameIntervalMs` : aucun plein débit', () => {
    const sans = lu(raw({ frameIntervalMs: FRAME_MS, tracks: [{ slot: 3, points: null }] }))
    expect(sans.tracks[0].fullRate).toBeUndefined()
    expect(sans.tracks[0].points).toEqual([])
    const sansIntervalle = lu(raw({ tracks: [{ slot: 3, points: [], fullRate: { t: [50], x: [100] } }] }))
    expect('fullRate' in sansIntervalle.tracks[0]).toBe(false)
  })

  it('projectile : vol décodé, hauteur gardée seulement si elle suit `p` point pour point', () => {
    const doc = lu(
      raw({
        frameIntervalMs: FRAME_MS,
        projectiles: [
          { slot: 1, p: [[0, 1, 2], [1, 1, 2]], z: [5, 6], fullRate: { t: [100, 50], x: [1000, 50], y: [-100, 0], z: [200, 25] } },
          { slot: 2, p: [[0, 1, 2], [1, 1, 2]], z: [5] },
          { slot: 3, p: null },
        ],
      }),
    )
    const [a, b, c] = doc.projectiles
    expect(a.fullRate).toEqual({ t: [2, 3], x: [10, 10.5], y: [-1, -1], z: [2, 2.25] })
    expect(a.z).toEqual([5, 6])
    expect(b.z).toBeUndefined()
    expect(b.fullRate).toBeUndefined()
    expect(c.p).toEqual([])
  })

  it('projectile accroché : la pose en quanta devient des unités du monde, une pose incomplète est écartée', () => {
    const doc = lu(
      raw({
        frameIntervalMs: FRAME_MS,
        projectiles: [
          { slot: 1, p: [], attach: { fromFrame: 10, parentSlot: 4, node: 7, pose: [32768, 0, 65535] } },
          { slot: 2, p: [], attach: { fromFrame: 10, parentSlot: 4, node: 7, pose: [1, 2] } },
          { slot: 3, p: [], attach: { parentSlot: 4, node: 7, pose: [1, 2, 3] } },
        ],
      }),
    )
    const [a, b, c] = doc.projectiles
    expect(a.attach).toEqual({ fromFrame: 10, parentSlot: 4, node: 7, pose: [0, -2, 2] })
    expect(b.attach).toBeUndefined()
    expect(c.attach).toBeUndefined()
  })

  it('lancer sans vol : la détonation n’est gardée que complète', () => {
    const doc = sceneDocumentOf(
      raw({
        grenades: [
          { slot: 1, deto: { t: 5, x: 1, y: 2, z: 3 } },
          { slot: 2, deto: { t: 5, x: 1, y: 2 } },
          { slot: 3 },
        ],
      }),
    )
    const [a, b, c] = doc.grenades as { deto?: unknown }[]
    expect(a.deto).toEqual({ t: 5, x: 1, y: 2, z: 3 })
    expect(b.deto).toBeUndefined()
    expect('deto' in c).toBe(false)
  })
})
