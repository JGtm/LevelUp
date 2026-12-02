/**
 * highlightsTable.logic — l'ordre des colonnes, l'emplacement des colonnes ajoutées, le tri de chaque colonne.
 */
import { describe, expect, it } from 'vitest'

import type { HighlightMoment } from '@/lib/api/types'

import { HIGHLIGHT_SORT_COLUMNS, orderedColumns, type HighlightExtraColumn } from './highlightsTable.logic'

function moment(over: Partial<HighlightMoment> = {}): HighlightMoment {
  return {
    id: 'm',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 1,
    xuid: '1',
    gamertag: 'Alice',
    start_replay_ms: 5000,
    end_replay_ms: 9000,
    start_match_ms: 2000,
    end_match_ms: 6000,
    clip_duration_s: 8,
    ...over,
  }
}

const extra = (id: string, after: HighlightExtraColumn['after']): HighlightExtraColumn => ({
  id,
  after,
  header: id,
  cell: () => id,
})

const ids = (extras?: readonly HighlightExtraColumn[]) =>
  orderedColumns(extras).map((c) => (c.kind === 'base' ? c.id : `+${c.extra.id}`))

describe('orderedColumns', () => {
  it('les cinq colonnes de base, Rejeu en tête', () => {
    expect(ids()).toEqual(['replay', 'moment', 'kind', 'player', 'clip'])
  })

  it('une colonne ajoutée se pose après la colonne demandée, ou en tête', () => {
    expect(ids([extra('case', 'start'), extra('etat', 'kind'), extra('ignorer', 'clip')])).toEqual([
      '+case', 'replay', 'moment', 'kind', '+etat', 'player', 'clip', '+ignorer',
    ])
  })

  it('plusieurs colonnes ajoutées au même endroit gardent l’ordre reçu', () => {
    expect(ids([extra('a', 'replay'), extra('b', 'replay')])).toEqual(['replay', '+a', '+b', 'moment', 'kind', 'player', 'clip'])
  })
})

describe('HIGHLIGHT_SORT_COLUMNS', () => {
  it('« Moment » trie sur le chrono du match, à défaut sur l’instant du rejeu', () => {
    expect(HIGHLIGHT_SORT_COLUMNS.moment.value(moment())).toBe(2000)
    expect(HIGHLIGHT_SORT_COLUMNS.moment.value(moment({ start_match_ms: undefined }))).toBe(5000)
  })

  it('« Joueur » : un joueur sans nom est une valeur absente (rangée en dernier)', () => {
    expect(HIGHLIGHT_SORT_COLUMNS.player.value(moment({ gamertag: undefined }))).toBeNull()
  })

  it('le premier clic : les textes et le chrono en croissant, la durée en décroissant', () => {
    expect(HIGHLIGHT_SORT_COLUMNS.moment.firstDir).toBe('asc')
    expect(HIGHLIGHT_SORT_COLUMNS.kind.firstDir).toBe('asc')
    expect(HIGHLIGHT_SORT_COLUMNS.player.firstDir).toBe('asc')
    expect(HIGHLIGHT_SORT_COLUMNS.clip.firstDir).toBe('desc')
  })
})
