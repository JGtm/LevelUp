/**
 * Tests — ce que la mini-carte donne au cadrage de la toile : le joueur suivi par la scène, sa position à l'image
 * montrée, la portée de son radar en unités du jeu.
 *
 * Ce qu'ils protègent :
 *  1. Mini-carte éteinte : `null`, la toile garde le cadrage du zoom de l'utilisateur, et aucune boucle ne tourne.
 *  2. Mini-carte allumée : la position du joueur suivi se relit à chaque image d'écran, sur la cellule de dessin.
 *  3. La portée est convertie des mètres en unités du jeu ; absente ou inexploitable, elle reste inconnue.
 *  4. Un joueur absent du roster, ou sans position, ne donne pas de position ; changer de joueur ne sert jamais la
 *     position du précédent.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { METERS_PER_GAME_UNIT } from '@/lib/formatters/distance'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import { testReplayDoc } from '../test/testDoc'
import { useMinimapFraming } from './useMinimapFraming'

const DOC = testReplayDoc({ frameIntervalMs: 100, frameCount: 200 })

function playerAt(xuid: string, x: number, y: number): ReplayPlayer {
  return {
    xuid,
    lives: [{ slot: 1, team: 0, xuid, startFrame: 0, endFrame: 100, points: [{ t: 0, x, y }, { t: 100, x: x + 100, y }] }] as never,
  }
}
const A = playerAt('A', 0, 0)
const B = playerAt('B', 500, 300)
const NOBODY_YET: ReplayPlayer = { xuid: 'C', lives: [] }

let queue: Array<{ id: number; cb: FrameRequestCallback }> = []
let nextId = 1

beforeEach(() => {
  queue = []
  nextId = 1
  vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
    const id = nextId++
    queue.push({ id, cb })
    return id
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => {
    queue = queue.filter((q) => q.id !== id)
  })
})

afterEach(() => vi.unstubAllGlobals())

function tick() {
  const due = queue
  queue = []
  act(() => {
    for (const q of due) q.cb(0)
  })
}

interface Props {
  active: boolean
  followedXuid: string | null
  radarRangeM: number | null | undefined
}
const ROSTER = [A, B, NOBODY_YET]

function mount(initial: Props, frameRef = { current: 20 }) {
  const hook = renderHook(
    (p: Props) => useMinimapFraming({ doc: DOC, players: ROSTER, frameRef, ...p }),
    { initialProps: initial },
  )
  return { ...hook, frameRef }
}

describe('useMinimapFraming', () => {
  it('éteinte : null, et aucune boucle ne tourne', () => {
    const { result } = mount({ active: false, followedXuid: 'A', radarRangeM: 18 })
    expect(result.current).toBeNull()
    expect(queue).toHaveLength(0)
  })

  it('allumée : la position du joueur suivi et la portée en unités du jeu', () => {
    const { result } = mount({ active: true, followedXuid: 'A', radarRangeM: 18 })
    expect(result.current).toEqual({ at: { x: 20, y: 0 }, radiusUnits: 18 / METERS_PER_GAME_UNIT })
  })

  it('relit la cellule de dessin à chaque image d’écran, fractionnaire comprise', () => {
    const { result, frameRef } = mount({ active: true, followedXuid: 'A', radarRangeM: 18 })
    frameRef.current = 20.5
    tick()
    expect(result.current?.at).toEqual({ x: 20.5, y: 0 })
    frameRef.current = 60
    tick()
    expect(result.current?.at).toEqual({ x: 60, y: 0 })
  })

  it('une portée absente reste inconnue', () => {
    expect(mount({ active: true, followedXuid: 'A', radarRangeM: null }).result.current?.radiusUnits).toBeNull()
    expect(mount({ active: true, followedXuid: 'A', radarRangeM: undefined }).result.current?.radiusUnits).toBeNull()
    expect(mount({ active: true, followedXuid: 'A', radarRangeM: 0 }).result.current?.radiusUnits).toBeNull()
  })

  it('aucun joueur suivi, joueur hors roster, ou sans position : pas de position', () => {
    expect(mount({ active: true, followedXuid: null, radarRangeM: 18 }).result.current?.at).toBeNull()
    expect(mount({ active: true, followedXuid: 'inconnu', radarRangeM: 18 }).result.current?.at).toBeNull()
    expect(mount({ active: true, followedXuid: 'C', radarRangeM: 18 }).result.current?.at).toBeNull()
  })

  it('changer de joueur suivi ne sert jamais la position du précédent', () => {
    const { result, rerender } = mount({ active: true, followedXuid: 'A', radarRangeM: 18 })
    expect(result.current?.at).toEqual({ x: 20, y: 0 })
    rerender({ active: true, followedXuid: 'C', radarRangeM: 18 })
    expect(result.current?.at).toBeNull()
    rerender({ active: true, followedXuid: 'B', radarRangeM: 18 })
    expect(result.current?.at).toEqual({ x: 520, y: 300 })
  })

  it('quitter la vue 3D arrête la boucle', () => {
    const { result, rerender } = mount({ active: true, followedXuid: 'A', radarRangeM: 18 })
    expect(queue.length).toBeGreaterThan(0)
    rerender({ active: false, followedXuid: 'A', radarRangeM: 18 })
    expect(result.current).toBeNull()
    expect(queue).toHaveLength(0)
  })
})
