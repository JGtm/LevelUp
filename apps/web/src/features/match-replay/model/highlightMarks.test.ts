/**
 * highlightMarks — la pose des temps forts sur la frise : un repère par moment, à l'instant de son début,
 * avec le nom accessible qui dit nature, chrono et joueur.
 */
import { describe, expect, it } from 'vitest'

import type { HighlightMoment } from '@/lib/api/types'

import { placeHighlightMarks } from './highlightMarks'

function moment(over: Partial<HighlightMoment> = {}): HighlightMoment {
  return {
    id: 'm1',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: '2533274800000001',
    gamertag: 'Alice',
    start_replay_ms: 20_000,
    end_replay_ms: 28_000,
    start_match_ms: 12_000,
    end_match_ms: 20_000,
    clip_duration_s: 8,
    ...over,
  }
}

// Film de 100 images de 1 s ; gameplay de l'image 10 à l'image 90 (échelle de la frise : 80 images).
const BASE = {
  frameIntervalMs: 1000,
  scale: { from: 10, span: 80 },
  clockOf: (ms: number) => `film${ms}`,
  locale: 'fr' as const,
}

describe('placeHighlightMarks', () => {
  it('pose le repère à l’instant du début du moment, en ratio de l’échelle de la frise', () => {
    const [mark] = placeHighlightMarks([moment()], BASE)
    // image 20 : (20 − 10) / 80
    expect(mark.ratio).toBeCloseTo(0.125, 6)
    expect(mark.frame).toBe(20)
    expect(mark.id).toBe('m1')
    expect(mark.xuid).toBe('2533274800000001')
  })

  it('le nom accessible dit la nature, le chrono du match et le joueur', () => {
    const [mark] = placeHighlightMarks([moment()], BASE)
    expect(mark.label).toBe('Temps fort : Série à 0:12, Alice')
  })

  it('sans chrono du match, le chrono de la frise', () => {
    const [mark] = placeHighlightMarks([moment({ start_match_ms: undefined })], BASE)
    expect(mark.label).toBe('Temps fort : Série à film20000, Alice')
  })

  it('un joueur sans nom : le nom accessible ne le dit pas', () => {
    const [mark] = placeHighlightMarks([moment({ gamertag: undefined })], BASE)
    expect(mark.label).toBe('Temps fort : Série à 0:12')
  })

  it('un moment qui commence avant le coup d’envoi reste sur la frise, collé à son début', () => {
    const [mark] = placeHighlightMarks([moment({ start_replay_ms: 4000 })], BASE)
    expect(mark.ratio).toBe(0)
    expect(mark.frame).toBe(10)
  })

  it('un moment qui commence après la fin reste sur la frise, collé à sa fin', () => {
    const [mark] = placeHighlightMarks([moment({ start_replay_ms: 95_000 })], BASE)
    expect(mark.ratio).toBe(1)
    expect(mark.frame).toBe(90)
  })

  it('ordonne les repères du plus tôt au plus tard', () => {
    const marks = placeHighlightMarks(
      [moment({ id: 'b', start_replay_ms: 60_000 }), moment({ id: 'a', start_replay_ms: 15_000 })],
      BASE,
    )
    expect(marks.map((m) => m.id)).toEqual(['a', 'b'])
  })

  it('aucun repère quand la frise n’a pas d’étendue ou que le pas du film est inconnu', () => {
    expect(placeHighlightMarks([moment()], { ...BASE, scale: { from: 0, span: 0 } })).toEqual([])
    expect(placeHighlightMarks([moment()], { ...BASE, frameIntervalMs: 0 })).toEqual([])
  })

  it('anglais : le nom accessible suit la langue', () => {
    const [mark] = placeHighlightMarks([moment()], { ...BASE, locale: 'en' })
    expect(mark.label).toBe('Highlight: Série at 0:12, Alice')
  })
})
