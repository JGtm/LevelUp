/**
 * soundOwners.test.ts — SEUL / MASQUER coupent les sons du joueur : la même règle que les calques
 * (`ownershipShown`), appliquée aux sons de la piste et aux moteurs de véhicules.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import type { ReplayKill } from '../model/killFeedLogic'
import { testReplayDoc } from '../test/testDoc'

import { buildSoundTimeline } from './replaySound'
import { audibleBy } from './soundOwners'
import { audibleEnginePlans } from './vehicleEngineMute'
import { planVehicleEngines } from './vehicleEngineSound'

const vie = (slot: number, xuid: string, startFrame: number, endFrame: number) => ({
  slot, team: -1, xuid, startFrame, endFrame,
  points: [{ t: startFrame, x: 0, y: 0 }, { t: endFrame, x: 1, y: 0 }],
})

/** 10 Hz. Le slot 1 est à A puis à B (réattribué) ; C tient le slot 2, le bot le slot 3. */
const TRACKS = [vie(1, 'A', 0, 100), vie(1, 'B', 101, 200), vie(2, 'C', 0, 200), vie(3, '', 0, 200)]

const DOC = testReplayDoc({ frameIntervalMs: 100, tracks: TRACKS })
const joueur = (xuid: string, slot: number, from: number): ReplayPlayer => ({
  xuid,
  lives: DOC.tracks.filter((t) => t.slot === slot && t.startFrame === from),
})
const A = joueur('A', 1, 0)
const B = joueur('B', 1, 101)
const C = joueur('C', 2, 0)
const BOT: ReplayPlayer = { ...joueur('bot:Zed', 3, 0), bot: true }

const thruster = (slot: number, t: number) => ({ slot, t, family: 'thruster' })

function heard(doc: ReturnType<typeof testReplayDoc>, hidden: ReplayPlayer[] | null, kills: ReplayKill[] = []) {
  const audible = audibleBy(hidden)
  return buildSoundTimeline(doc, kills, undefined, () => 'ally', 0, 'fr')
    .filter((e) => audible(e))
    .map((e) => `${e.stem}@${e.ms}`)
}

function kill(xuid: string, victimXuid: string): ReplayKill {
  return { replayMs: 1_000, xuid, victimXuid, weaponKey: 'hinf_br75', weaponImageUrl: '', medals: [] } as unknown as ReplayKill
}

describe('sons de joueur — Masquer', () => {
  const doc = testReplayDoc({
    frameIntervalMs: 100,
    tracks: TRACKS,
    abilityImpulses: [thruster(1, 50), thruster(2, 60), thruster(3, 70), thruster(1, 150)],
  })

  it('sans joueur masqué, tout sonne', () => {
    expect(heard(doc, null)).toHaveLength(4)
  })

  it('tait le joueur masqué, et lui seul', () => {
    expect(heard(doc, [C])).toEqual(['thruster_activate@5000', 'thruster_activate@7000', 'thruster_activate@15000'])
  })

  it('un slot réattribué se lit à l’instant du son', () => {
    expect(heard(doc, [A])).toEqual(['thruster_activate@6000', 'thruster_activate@7000', 'thruster_activate@15000'])
    expect(heard(doc, [B])).toEqual(['thruster_activate@5000', 'thruster_activate@6000', 'thruster_activate@7000'])
  })

  it('un bot compte comme un joueur', () => {
    expect(heard(doc, [BOT])).toEqual(['thruster_activate@5000', 'thruster_activate@6000', 'thruster_activate@15000'])
  })

  it('« Seul » (tous les autres masqués) ne laisse que le joueur seul', () => {
    expect(heard(doc, [B, C, BOT])).toEqual(['thruster_activate@5000'])
  })

  it('un son dont le joueur ne se lit pas reste', () => {
    const inconnu = testReplayDoc({ frameIntervalMs: 100, tracks: TRACKS, abilityImpulses: [thruster(9, 50)] })
    expect(heard(inconnu, [A, B, C, BOT])).toHaveLength(1)
  })

  it('une arme lâchée à la mort est à celui dont la vie vient de finir', () => {
    const lache = testReplayDoc({
      frameIntervalMs: 100,
      tracks: [vie(4, 'C', 0, 40)],
      weaponChanges: [{ slot: 4, t: 41, kind: 'dropped' }],
    })
    const c: ReplayPlayer = { xuid: 'C', lives: lache.tracks }
    expect(heard(lache, [c])).toEqual([])
  })
})

describe('sons à plusieurs joueurs', () => {
  const doc = testReplayDoc({ frameIntervalMs: 100, tracks: TRACKS })

  it('une élimination s’entend dès que le tueur ou la victime est affiché', () => {
    expect(heard(doc, [A], [kill('A', 'C')])).toEqual(['hinf_br75@1000'])
    expect(heard(doc, [C], [kill('A', 'C')])).toEqual(['hinf_br75@1000'])
    expect(heard(doc, [A, C], [kill('A', 'C')])).toEqual([])
  })

  it('une poussée qui touche deux joueurs s’entend tant que l’un d’eux est affiché', () => {
    const souffle = testReplayDoc({
      frameIntervalMs: 100,
      tracks: TRACKS,
      knockbacks: [{ slot: 2, t: 20, by: 1 }, { slot: 3, t: 21, by: 1 }],
    })
    expect(heard(souffle, [A, C])).toEqual(['repulsor_kill@2000'])
    expect(heard(souffle, [A, C, BOT])).toEqual([])
  })
})

describe('sons sans joueur', () => {
  const doc = testReplayDoc({
    frameIntervalMs: 100,
    tracks: TRACKS,
    weaponPads: [{ weapon: 'hinf_br75', x: 0, y: 0, spawns: [30] }],
  } as never)

  it('l’apparition d’un socle reste quand tout le monde est masqué', () => {
    expect(heard(doc, [A, B, C, BOT])).toEqual(['objective_pad_spawn@3000'])
  })
})

describe('moteurs de véhicules', () => {
  const samples = Array.from({ length: 101 }, (_, t) => ({ t, x: t * 0.5, y: 0 }))
  const vehicule = (rides: { slot: number; t0: number; t1: number; xuid?: string }[]) =>
    testReplayDoc({
      frameIntervalMs: 100,
      tracks: TRACKS,
      vehicles: [{ slot: 50, gen: 0, family: 'ghost', end: 'unknown', t0: 0, t1: 100, t1max: 100, samples, rides: rides.map((r) => ({ src: 'x', ...r })) }],
    } as never)
  const moteurs = (doc: ReturnType<typeof testReplayDoc>, hidden: ReplayPlayer[] | null) =>
    audibleEnginePlans(doc, planVehicleEngines(doc.vehicles, 100), hidden).flatMap((p) => p.episodes)

  it('sans joueur masqué, le plan est celui d’avant', () => {
    const doc = vehicule([{ slot: 1, t0: 0, t1: 100 }])
    const plans = planVehicleEngines(doc.vehicles, 100)
    expect(audibleEnginePlans(doc, plans, null)).toBe(plans)
  })

  it('un moteur dont l’occupant est masqué se tait, sans démarrage ni extinction', () => {
    const [ep] = moteurs(vehicule([{ slot: 1, t0: 0, t1: 100 }]), [A])
    expect(ep).toMatchObject({ sansEnter: true, sansExit: true, arrets: [{ t0Ms: 0, t1Ms: 10_000 }] })
  })

  it('à deux occupants, le moteur sonne tant que l’un d’eux est affiché', () => {
    const [ep] = moteurs(vehicule([{ slot: 1, t0: 0, t1: 100 }, { slot: 2, t0: 0, t1: 40 }]), [A])
    expect(ep.arrets).toEqual([{ t0Ms: 4_000, t1Ms: 10_000 }])
    expect(ep.sansEnter).toBeUndefined()
    expect(ep.sansExit).toBe(true)
  })

  it('un changement de conducteur tait la seule part du joueur masqué', () => {
    const [ep] = moteurs(vehicule([{ slot: 1, t0: 0, t1: 40 }, { slot: 2, t0: 50, t1: 100 }]), [A])
    expect(ep.arrets).toEqual([{ t0Ms: 0, t1Ms: 5_000 }])
    expect(ep.sansEnter).toBe(true)
    expect(ep.sansExit).toBeUndefined()
  })
})
