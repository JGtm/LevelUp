import { describe, expect, it } from 'vitest'

import type { FilterContextInput, HighlightMoment, HighlightsScopeResponse } from '@/lib/api/types'

import {
  amisSeulement,
  buildHighlightsRequest,
  coequipiersAmis,
  highlightRows,
  highlightsRequestKey,
  highlightsScopeKey,
  HIGHLIGHTS_PAGE_SIZE,
  HIGHLIGHTS_SORTING_DEFAUT,
  momentClockMs,
  momentOf,
  momentReplaySearch,
  repartirSessions,
  sessionsDuSelecteur,
  videDuSelecteur,
} from './highlightsLogic'

const FILTRES: FilterContextInput = {
  filter_mode: 'period',
  period: { start_date: null, end_date: null },
  sessions: { picked_sessions: [], gap_minutes: 120 },
  cascade: { experience_types: [], playlists: [], modes: ['Slayer'], maps: [] },
}

function moment(over: Partial<HighlightMoment> = {}): HighlightMoment {
  return {
    id: 'mo-1',
    kind: 'series',
    kind_label: 'Série d’éliminations',
    xuid: 'xuid(1)',
    gamertag: 'Joueur',
    rank: 1,
    score: 0.8,
    start_replay_ms: 50_000,
    end_replay_ms: 62_000,
    start_match_ms: 42_000,
    ...over,
  }
}

describe('buildHighlightsRequest', () => {
  const scope = { filters: FILTRES, soloSessions: ['b', 'a'], teammateXuids: ['xuid(2)', 'xuid(1)'] }

  it('porte le périmètre, la page de l’Explorer et le tri demandé', () => {
    const req = buildHighlightsRequest(scope, 2, [{ id: 'kills', desc: false }])
    expect(req.filters).toBe(FILTRES)
    expect(req.pagination).toEqual({ page: 2, page_size: HIGHLIGHTS_PAGE_SIZE })
    expect(req.sort_field).toBe('kills')
    expect(req.sort_dir).toBe('asc')
  })

  it('trie les listes : l’ordre de choix ne fabrique pas deux requêtes', () => {
    const req = buildHighlightsRequest(scope, 1, HIGHLIGHTS_SORTING_DEFAUT)
    expect(req.picked_solo_session_labels).toEqual(['a', 'b'])
    expect(req.teammate_xuids).toEqual(['xuid(1)', 'xuid(2)'])
    const inverse = buildHighlightsRequest({ ...scope, soloSessions: ['a', 'b'], teammateXuids: ['xuid(1)', 'xuid(2)'] }, 1, HIGHLIGHTS_SORTING_DEFAUT)
    expect(highlightsRequestKey(inverse)).toBe(highlightsRequestKey(req))
  })

  it('le tri par défaut est la date, la plus récente d’abord', () => {
    const req = buildHighlightsRequest(scope, 1, HIGHLIGHTS_SORTING_DEFAUT)
    expect(req.sort_field).toBe('start_time')
    expect(req.sort_dir).toBe('desc')
  })

  it('sans tri, aucun champ de tri n’est envoyé (le serveur applique le sien)', () => {
    const req = buildHighlightsRequest(scope, 1, [])
    expect(req).not.toHaveProperty('sort_field')
    expect(req).not.toHaveProperty('sort_dir')
  })
})

describe('highlightsScopeKey', () => {
  it('ne dépend ni de la page ni du tri, ni de l’ordre des listes', () => {
    const a = highlightsScopeKey({ filters: FILTRES, soloSessions: ['a', 'b'], teammateXuids: [] })
    const b = highlightsScopeKey({ filters: FILTRES, soloSessions: ['b', 'a'], teammateXuids: [] })
    expect(a).toBe(b)
  })

  it('change avec un coéquipier : retour à la première page', () => {
    const a = highlightsScopeKey({ filters: FILTRES, soloSessions: [], teammateXuids: [] })
    const b = highlightsScopeKey({ filters: FILTRES, soloSessions: [], teammateXuids: ['xuid(1)'] })
    expect(a).not.toBe(b)
  })
})

describe('sessions solo et d’escouade', () => {
  const options = [
    { label: 'Q1', session_id: '1', match_count: 6, match_count_filtered: 6, is_squad: true, started_at_utc: '2026-12-01T21:00:00Z', ended_at_utc: '2026-12-01T22:00:00Z' },
    { label: 'S1', session_id: '2', match_count: 3, match_count_filtered: 2, is_squad: false, started_at_utc: '2026-11-29T15:00:00Z', ended_at_utc: '2026-11-29T17:00:00Z' },
  ]

  it('le sélecteur propose toutes les sessions, dans l’ordre servi', () => {
    expect(sessionsDuSelecteur(options).map((s) => s.label)).toEqual(['Q1', 'S1'])
  })

  it('répartit la sélection : solo d’un côté, escouade de l’autre', () => {
    expect(repartirSessions(['S1', 'Q1'], options)).toEqual({ solo: ['S1'], squad: ['Q1'] })
  })

  it('une étiquette que les options ne connaissent plus est écartée', () => {
    expect(repartirSessions(['inconnue'], options)).toEqual({ solo: [], squad: [] })
  })

  it('la requête porte les sessions d’escouade, triées, et la clé du périmètre les voit', () => {
    const scope = { filters: FILTRES, soloSessions: [], squadSessions: ['b', 'a'], teammateXuids: [] }
    expect(buildHighlightsRequest(scope, 1, []).picked_squad_session_labels).toEqual(['a', 'b'])
    expect(highlightsScopeKey(scope)).not.toBe(highlightsScopeKey({ ...scope, squadSessions: [] }))
  })
})

describe('highlightRows', () => {
  it('une ligne par moment : le match au format Explorer, libellés nuls ramenés à vide, et le moment', () => {
    const items = [
      {
        match: { match_id: 'm1', map_ui: null, mode_ui: 'Slayer', playlist_label: null, start_time: '2026-12-01T21:05:00Z', start_time_label: '', outcome: 'win', outcome_code: 2, score_label: '50-46', is_with_friends: false, experience_type_label: 'PvP', kills: 22, deaths: 14, assists: 4, kda: 3 },
        moment: moment({ id: 'a' }),
      },
      {
        match: { match_id: 'm1', map_ui: null, mode_ui: 'Slayer', playlist_label: null, start_time: '2026-12-01T21:05:00Z', start_time_label: '', outcome: 'win', outcome_code: 2, score_label: '50-46', is_with_friends: false, experience_type_label: 'PvP', kills: 22, deaths: 14, assists: 4, kda: 3 },
        moment: moment({ id: 'b' }),
      },
    ] as unknown as HighlightsScopeResponse['table']['items']
    const rows = highlightRows(items)
    expect(rows.map((r) => r.moment.id)).toEqual(['a', 'b'])
    expect(rows.every((r) => r.match_id === 'm1' && r.map_ui === '' && r.playlist_label === '')).toBe(true)
  })

  it('réponse sans ligne : liste vide', () => {
    expect(highlightRows(null as unknown as HighlightsScopeResponse['table']['items'])).toEqual([])
  })

  it('momentOf rend le moment d’une ligne du tableau, undefined pour une ligne de match nue', () => {
    const [ligne] = highlightRows([
      { match: { match_id: 'm' }, moment: moment({ id: 'z' }) },
    ] as unknown as HighlightsScopeResponse['table']['items'])
    expect(momentOf(ligne)?.id).toBe('z')
    expect(momentOf({ match_id: 'm' } as never)).toBeUndefined()
  })
})

describe('chrono et lien du rejeu', () => {
  it('le chrono est celui du match, jamais l’axe du rejeu', () => {
    expect(momentClockMs(moment())).toBe(42_000)
    expect(momentClockMs(moment({ start_match_ms: undefined }))).toBeNull()
  })

  it('le rejeu s’ouvre au chrono du match quand il est lu', () => {
    expect(momentReplaySearch(moment())).toEqual({ t: '42000', clock: 'match' })
  })

  it('sinon sur l’axe du film', () => {
    expect(momentReplaySearch(moment({ start_match_ms: undefined }))).toEqual({ t: '50000', clock: 'film' })
  })

  it('un chrono à zéro est un vrai chrono (début du match), pas un chrono absent', () => {
    expect(momentClockMs(moment({ start_match_ms: 0 }))).toBe(0)
    expect(momentReplaySearch(moment({ start_match_ms: 0 }))).toEqual({ t: '0', clock: 'match' })
  })
})

describe('les amis seuls dans le sélecteur', () => {
  const AMI = { gamertag: 'Ami', xuid: 'xuid(42)', encounter_count: 12 }
  const INTRUS = { gamertag: 'Intrus', xuid: 'xuid(43)', encounter_count: 30 }

  it('amisSeulement ne garde que les amis, sans tenir compte de la casse', () => {
    expect(amisSeulement([INTRUS, AMI], ['  ami '])).toEqual([AMI])
    expect(amisSeulement([INTRUS, AMI], ['AMI', 'Autre'])).toEqual([AMI])
  })

  it('amisSeulement rend une liste vide sans ami', () => {
    expect(amisSeulement([INTRUS, AMI], [])).toEqual([])
  })

  it('coequipiersAmis écarte les non-amis d’une composition mémorisée, dans l’ordre', () => {
    expect(coequipiersAmis(['Intrus', 'ami', 'Zoe'], ['Ami', 'Zoe'])).toEqual(['ami', 'Zoe'])
    expect(coequipiersAmis(['Intrus'], [])).toEqual([])
  })

  it('videDuSelecteur distingue les trois cas, et se tait quand une proposition existe', () => {
    expect(videDuSelecteur(1, ['Ami'], false)).toBeNull()
    expect(videDuSelecteur(0, [], false)).toBe('aucun-ami')
    expect(videDuSelecteur(0, ['Ami'], false)).toBe('aucun-coequipier-ami')
    expect(videDuSelecteur(0, [], true)).toBe('amis-illisibles')
  })
})
