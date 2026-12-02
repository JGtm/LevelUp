/**
 * matchClipColumns — la durée que la sélection garde pour un moment est celle du clip que la page de rendu produira : elle
 * nourrit le total « environ X s » de la barre « Générer les clips ».
 */
import { describe, expect, it } from 'vitest'

import { totalSeconds } from '@/features/_shared/clips/clipStateLogic'
import type { HighlightMoment } from '@/lib/api/types'

import { pickedMomentOfMatch } from './matchClipColumns'

function moment(id: string, startMs: number, endMs: number): HighlightMoment {
  return { id, rank: 1, kind: 'series', kind_label: 'Série', score: 3, xuid: '1', start_replay_ms: startMs, end_replay_ms: endMs }
}

describe('pickedMomentOfMatch', () => {
  it('un moment de 5 s compte 8 s, un moment de 30 s compte 20 s, dans le total', () => {
    const court = pickedMomentOfMatch('m1', moment('a', 100_000, 105_000))
    const long = pickedMomentOfMatch('m1', moment('b', 200_000, 230_000))
    expect(court.durationS).toBe(8)
    expect(long.durationS).toBe(20)
    expect(totalSeconds([court.durationS, long.durationS])).toBe(28)
  })
})
