/**
 * highlightsLogic — ce que la page du match et le rejeu lisent d'une réponse de temps forts : l'état à
 * afficher (caché, en chargement, vide, en erreur, prêt), l'instant à écrire, la recherche du lien de rejeu.
 */
import { describe, expect, it } from 'vitest'

import type { HighlightMoment, MatchHighlightsPage } from '@/lib/api/types'

import {
  highlightsAvailability,
  momentClockMs,
  momentReplayLinkSearch,
  sortedMoments,
} from './highlightsLogic'

function moment(over: Partial<HighlightMoment> = {}): HighlightMoment {
  return {
    id: 'm1',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: '2533274800000001',
    gamertag: 'Alice',
    start_replay_ms: 3300,
    end_replay_ms: 4290,
    start_match_ms: 1200,
    end_match_ms: 2190,
    ...over,
  }
}

function page(moments: HighlightMoment[] | null): MatchHighlightsPage {
  return { match_id: 'x', clock_known: true, frame_interval_ms: 33, moments }
}

describe('highlightsAvailability', () => {
  const ok = { capability: true, isPending: false, error: null }

  it('titre sans la capacité : rien, et aucune requête attendue', () => {
    expect(highlightsAvailability({ ...ok, capability: false, data: undefined })).toEqual({ kind: 'hidden' })
  })

  it('en chargement', () => {
    expect(highlightsAvailability({ ...ok, isPending: true, data: undefined })).toEqual({ kind: 'loading' })
  })

  it('404 highlights_not_available : pas encore calculés, jamais « aucun moment »', () => {
    const error = { code: 'highlights_not_available', status: 404, message: '' }
    expect(highlightsAvailability({ ...ok, error, data: undefined })).toEqual({ kind: 'pending' })
  })

  it('503 capability_not_supported : rien du tout', () => {
    const error = { code: 'capability_not_supported', status: 503, message: '' }
    expect(highlightsAvailability({ ...ok, error, data: undefined })).toEqual({ kind: 'hidden' })
  })

  it('une autre erreur : état en erreur, jamais un état vide trompeur', () => {
    const error = { code: 'internal', status: 500, message: '' }
    expect(highlightsAvailability({ ...ok, error, data: undefined })).toEqual({ kind: 'error' })
  })

  it('réponse sans moment (null ou liste vide) : état vide', () => {
    expect(highlightsAvailability({ ...ok, data: page(null) })).toEqual({ kind: 'empty' })
    expect(highlightsAvailability({ ...ok, data: page([]) })).toEqual({ kind: 'empty' })
  })

  it('réponse avec des moments : prêt, dans l’ordre du rejeu', () => {
    const tard = moment({ id: 'tard', start_replay_ms: 9000 })
    const tot = moment({ id: 'tot', start_replay_ms: 1000 })
    const state = highlightsAvailability({ ...ok, data: page([tard, tot]) })
    expect(state.kind).toBe('ready')
    if (state.kind === 'ready') {
      expect(state.moments.map((m) => m.id)).toEqual(['tot', 'tard'])
      expect(state.clockKnown).toBe(true)
    }
  })
})

describe('sortedMoments', () => {
  it('ordonne par début de rejeu sans modifier la liste reçue', () => {
    const a = moment({ id: 'a', start_replay_ms: 20 })
    const b = moment({ id: 'b', start_replay_ms: 10 })
    const recu = [a, b]
    expect(sortedMoments(recu).map((m) => m.id)).toEqual(['b', 'a'])
    expect(recu.map((m) => m.id)).toEqual(['a', 'b'])
  })
})

describe('momentClockMs', () => {
  it('le chrono du match quand il est lu', () => {
    expect(momentClockMs(moment())).toBe(1200)
  })

  it('à défaut, l’instant du rejeu', () => {
    expect(momentClockMs(moment({ start_match_ms: undefined }))).toBe(3300)
  })

  it('un chrono du match à zéro est le coup d’envoi, pas une absence', () => {
    expect(momentClockMs(moment({ start_match_ms: 0 }))).toBe(0)
  })
})

describe('momentReplayLinkSearch', () => {
  it('ouvre le rejeu au début exact du moment, sur l’axe du film, avec son joueur suivi', () => {
    expect(momentReplayLinkSearch(moment())).toEqual({
      t: '3300',
      clock: 'moment',
      follow: '2533274800000001',
    })
  })
})
