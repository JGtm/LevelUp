/**
 * useReplayHighlights — les temps forts de l'API deviennent des repères de la frise, et un clic sur un repère
 * saute au début du moment, fait suivre son joueur par la caméra et, en 3D, la met en position de le suivre.
 */
import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { HighlightMoment } from '@/lib/api/types'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import { testReplayDoc } from '../test/testDoc'
import { useReplayHighlights } from './useReplayHighlights'

function moment(over: Partial<HighlightMoment> = {}): HighlightMoment {
  return {
    id: 'm1',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: 'x-a',
    gamertag: 'Alice',
    start_replay_ms: 3000,
    end_replay_ms: 5000,
    start_match_ms: 1000,
    end_match_ms: 3000,
    clip_duration_s: 8,
    ...over,
  }
}

const player = (xuid: string): ReplayPlayer => ({ xuid, lives: [] }) as unknown as ReplayPlayer
const DOC = testReplayDoc({ frameIntervalMs: 100, frameCount: 200 })

function monter(over: Partial<Parameters<typeof useReplayHighlights>[0]> = {}) {
  const seekToFrame = vi.fn()
  const onFollow = vi.fn()
  const settleCamera = vi.fn()
  const hook = renderHook(() =>
    useReplayHighlights({
      doc: DOC,
      playWindow: null,
      moments: [moment()],
      locale: 'fr',
      players: [player('x-a'), player('x-b')],
      seekToFrame,
      cameraFollow: { player: null, onFollow },
      settleCamera,
      ...over,
    }),
  )
  return { hook, seekToFrame, onFollow, settleCamera }
}

describe('useReplayHighlights', () => {
  it('un repère par moment, sur l’échelle du film entier quand la fenêtre de gameplay n’est pas établie', () => {
    const { hook } = monter()
    const [mark] = hook.result.current.highlights
    expect(mark).toMatchObject({ id: 'm1', xuid: 'x-a', frame: 30 })
    expect(mark.ratio).toBeCloseTo(30 / 199, 6)
  })

  it('aucun moment : aucun repère', () => {
    const { hook } = monter({ moments: [] })
    expect(hook.result.current.highlights).toEqual([])
  })

  it('un clic saute au début du moment, suit son joueur et règle la caméra', () => {
    const { hook, seekToFrame, onFollow, settleCamera } = monter()
    hook.result.current.onSelect('m1')
    expect(seekToFrame).toHaveBeenCalledWith(30)
    expect(onFollow).toHaveBeenCalledWith('x-a')
    expect(settleCamera).toHaveBeenCalledTimes(1)
  })

  it('un joueur absent du roster : le saut a lieu, personne n’est suivi (jamais un joueur deviné)', () => {
    const { hook, seekToFrame, onFollow, settleCamera } = monter({ players: [player('x-b')] })
    hook.result.current.onSelect('m1')
    expect(seekToFrame).toHaveBeenCalledWith(30)
    expect(onFollow).not.toHaveBeenCalled()
    expect(settleCamera).not.toHaveBeenCalled()
  })

  it('un repère inconnu : rien ne se passe', () => {
    const { hook, seekToFrame, onFollow } = monter()
    hook.result.current.onSelect('inconnu')
    expect(seekToFrame).not.toHaveBeenCalled()
    expect(onFollow).not.toHaveBeenCalled()
  })

  it('le nom accessible suit la langue demandée', () => {
    const { hook } = monter({ locale: 'en' })
    expect(hook.result.current.highlights[0].label).toBe('Highlight: Série at 0:01, Alice')
  })
})
