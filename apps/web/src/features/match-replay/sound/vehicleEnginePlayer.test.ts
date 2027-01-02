/**
 * vehicleEnginePlayer.test.ts — le démarrage et l'extinction des moteurs en LECTURE DIRECTE quand le plan
 * porte `sansEnter` / `sansExit` (occupant masqué au début ou jusqu'à la fin de l'épisode).
 */
import { beforeEach, describe, expect, it } from 'vitest'

import { FakeContext } from '../test/fakeAudio'

import { VehicleEnginePlayer } from './vehicleEnginePlayer'
import type { EngineEpisode } from './vehicleEngineSound'

const STEMS = ['vehicle_warthog_enter', 'vehicle_warthog_loop', 'vehicle_warthog_exit']
const BUFFERS = new Map(STEMS.map((stem) => [stem, { duration: 2, stem } as unknown as AudioBuffer]))

let ctx: FakeContext

beforeEach(() => {
  ctx = new FakeContext()
})

/** Lit un épisode en continu, d'avant son début à après sa fin, et rend les stems partis. */
function played(episode: EngineEpisode): string[] {
  const player = new VehicleEnginePlayer({
    ctx: ctx as unknown as BaseAudioContext,
    out: ctx.createGain() as unknown as AudioNode,
    bufferOf: (stem) => BUFFERS.get(stem),
  })
  player.setPlans([{ family: 'warthog', episodes: [episode] }])
  for (let ms = 500; ms <= 6_500; ms += 500) {
    player.sync(ms)
    ctx.currentTime += 0.5
  }
  return ctx.sources.map((s) => (s.buffer as unknown as { stem: string }).stem)
}

describe('VehicleEnginePlayer — moteur d un occupant masqué', () => {
  it('occupant affiché : le démarrage et l extinction sonnent', () => {
    expect(played({ t0Ms: 1_000, t1Ms: 5_000, arrets: [] })).toEqual(STEMS)
  })

  it('masqué au début : aucun son de démarrage', () => {
    const stems = played({ t0Ms: 1_000, t1Ms: 5_000, arrets: [{ t0Ms: 1_000, t1Ms: 2_500 }], sansEnter: true })
    expect(stems).toEqual(['vehicle_warthog_loop', 'vehicle_warthog_exit'])
  })

  it('masqué jusqu à la fin : aucun son d extinction', () => {
    const stems = played({ t0Ms: 1_000, t1Ms: 5_000, arrets: [{ t0Ms: 3_500, t1Ms: 5_000 }], sansExit: true })
    expect(stems).toEqual(['vehicle_warthog_enter', 'vehicle_warthog_loop'])
  })
})
