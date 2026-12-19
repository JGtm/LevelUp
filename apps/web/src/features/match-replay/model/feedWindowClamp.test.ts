import { describe, expect, it } from 'vitest'

import { clampFragsToWindowEnd } from './feedWindowClamp'
import { feedAt, type ReplayFeedEntry, type ReplayKill } from './killFeedLogic'

const frag = (replayMs: number, xuid = 'k'): ReplayFeedEntry => ({
  key: `k-${xuid}-${replayMs}`,
  replayMs,
  kill: { xuid, victimXuid: 'v', victimGamertag: 'V', replayMs, medals: [] } as unknown as ReplayKill,
  medal: null,
  death: null,
})

const medalLine = (replayMs: number): ReplayFeedEntry => ({ key: `m-${replayMs}`, replayMs, kill: null, medal: null, death: null })

describe('clampFragsToWindowEnd : le fil montre toute élimination du film', () => {
  it('ramène au dernier instant de la fenêtre un frag daté juste après lui', () => {
    const out = clampFragsToWindowEnd([frag(10_000), frag(540_007)], 540_000)
    expect(out.map((e) => e.replayMs)).toEqual([10_000, 540_000])
    expect(out[1].kill?.replayMs).toBe(540_000)
  })

  it('le frag ramené entre dans le fil à l’instant de fin de lecture', () => {
    const out = clampFragsToWindowEnd([frag(10_000), frag(540_007)], 540_000)
    expect(feedAt(out, 540_000)).toHaveLength(2)
  })

  it('ne touche pas un frag daté avant la fin ni l’entrée d’origine', () => {
    const entries = [frag(10_000), frag(540_000)]
    const out = clampFragsToWindowEnd(entries, 540_000)
    expect(out[0]).toBe(entries[0])
    expect(out[1]).toBe(entries[1])
  })

  it('sans fenêtre, rien ne change', () => {
    const entries = [frag(10_000), frag(540_007)]
    expect(clampFragsToWindowEnd(entries, null)).toBe(entries)
  })

  it('garde le fil trié quand une ligne qui n’est pas un frag suit la fin', () => {
    const out = clampFragsToWindowEnd([frag(10_000), medalLine(540_003), frag(540_007)], 540_000)
    expect(out.map((e) => e.replayMs)).toEqual([10_000, 540_000, 540_003])
  })
})
