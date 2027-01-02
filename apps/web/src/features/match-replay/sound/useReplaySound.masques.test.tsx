/**
 * useReplaySound.masques.test.tsx — LA BASCULE EN PLEINE LECTURE ET L'EXPORT : masquer un joueur
 * coupe ses sons à venir sans déplacer le curseur ni recharger un fichier, et la piste prêtée à
 * l'export porte les mêmes coupures que la page.
 */
import { act, renderHook } from '@testing-library/react'

vi.mock('@/features/settings/queries', () => ({ useSettings: () => ({ data: undefined }) }))
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import type { HiddenPlayers } from '../model/playerPanelLogic'
import { type FakeContext, flushAudio, installFakeAudio } from '../test/fakeAudio'
import { testReplayDoc } from '../test/testDoc'

import { useReplaySound } from './useReplaySound'

let ctx: FakeContext
let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  localStorage.clear()
  const fake = installFakeAudio()
  ctx = fake.ctx
  fetchMock = fake.fetchMock
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const vie = (slot: number, xuid: string) => ({
  slot, team: -1, xuid, startFrame: 0, endFrame: 100,
  points: [{ t: 0, x: 0, y: 0 }, { t: 100, x: 1, y: 0 }],
})

const DOC = testReplayDoc({
  frameIntervalMs: 100,
  tracks: [vie(1, 'A'), vie(2, 'B')],
  abilityImpulses: [
    { slot: 1, t: 10, family: 'thruster' },
    { slot: 1, t: 20, family: 'thruster' },
    { slot: 2, t: 21, family: 'thruster' },
    { slot: 1, t: 30, family: 'thruster' },
  ],
})
const A: ReplayPlayer = { xuid: 'A', lives: DOC.tracks.filter((t) => t.slot === 1) }
const KILLS: never[] = []

async function mount() {
  const hook = renderHook(
    ({ hidden }: { hidden: HiddenPlayers | null }) =>
      useReplaySound(DOC, KILLS, 1, { allegiance: NO_ALLEGIANCE, endMatch: null, locale: undefined, hidden }),
    { initialProps: { hidden: null as HiddenPlayers | null } },
  )
  act(() => hook.result.current.toggle())
  await act(async () => { await flushAudio() })
  act(() => hook.result.current.tick(500))
  return hook
}

describe('useReplaySound — joueurs masqués', () => {
  it('coupe en pleine lecture puis rend le son, sans rejouer ni recharger', async () => {
    const { result, rerender } = await mount()
    act(() => result.current.tick(1_100))
    expect(ctx.sources).toHaveLength(1)
    const charges = fetchMock.mock.calls.length
    rerender({ hidden: [A] })
    act(() => result.current.tick(2_000))
    expect(ctx.sources).toHaveLength(1)
    act(() => result.current.tick(2_100))
    expect(ctx.sources).toHaveLength(2)
    rerender({ hidden: null })
    act(() => result.current.tick(3_000))
    expect(ctx.sources).toHaveLength(3)
    expect(fetchMock.mock.calls).toHaveLength(charges)
    expect(result.current.available).toBe(true)
  })

  it('la piste de l’export porte les mêmes coupures', async () => {
    const { result, rerender } = await mount()
    expect(result.current.exportTrack().timeline).toHaveLength(4)
    rerender({ hidden: [A] })
    expect(result.current.exportTrack().timeline.map((e) => e.ms)).toEqual([2_100])
  })
})
