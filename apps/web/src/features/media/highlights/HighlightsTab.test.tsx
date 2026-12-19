/**
 * HighlightsTab — l'onglet « Temps forts » monté pour de vrai (barre, lecture, tableau), le serveur simulé.
 *
 * Ce que ces tests cadenassent : le CORPS de la requête (périmètre, composition en xuids, page, tri), les
 * états (attente, aucun moment sans filtre / avec filtre, matchs encore sans temps forts, périmètre tronqué,
 * coéquipier introuvable), et le tableau (colonnes du moment, compteur, pagination et tri du serveur).
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'

vi.mock('@/lib/highlights/useInstantLabels', async () => (await import('@/test/instantLabelsMock')).instantLabelsMock)

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, params, search, ...rest }: { children?: React.ReactNode; to: string; params?: Record<string, string>; search?: unknown } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) href = href.replace(`$${key}`, value)
      return (
        <a href={href} data-search={search ? JSON.stringify(search) : undefined} {...rest}>
          {children}
        </a>
      )
    },
  }
})

const post = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return {
    ...actual,
    api: { ...actual.api, post: (...args: unknown[]) => post(...args), get: vi.fn().mockRejectedValue(new Error('hors test')) },
  }
})

vi.mock('@/lib/query/useFiltersPreview', () => ({
  useFiltersPreview: () => ({
    data: {
      available_options: { experience_types: [], playlists: [], modes: [{ value: 'Slayer', label: 'Slayer', count: 8 }], maps: [] },
      session_options: {
        all_sessions: [
          { label: 'Session solo (6)', session_id: 's1', match_count: 6, match_count_filtered: 6, is_squad: false, started_at_utc: '2026-12-01T21:00:00Z', ended_at_utc: '2026-12-01T22:00:00Z' },
          { label: 'Session escouade (7)', session_id: 's2', match_count: 7, match_count_filtered: 7, is_squad: true, started_at_utc: '2026-11-29T15:00:00Z', ended_at_utc: '2026-11-29T17:00:00Z' },
        ],
        solo_labels: [],
        squad_labels: [],
      },
      counts: { total_matches_before_filters: 10, total_matches_after_filters: 10 },
      period_presets: [],
    },
    isFetching: false,
  }),
}))

vi.mock('@/lib/seasons/useActiveSeason', () => ({
  useActiveSeason: () => ({ seasons: [], activeSeason: null }),
  seasonToPeriod: () => ({ start_date: null, end_date: null }),
}))

const AMI = { gamertag: 'Ami', xuid: 'xuid(42)', encounter_count: 12 }
const INTRUS = { gamertag: 'Intrus', xuid: 'xuid(43)', encounter_count: 30 }
let composition = { options: [AMI], annuaire: [AMI], joueurXuid: 'xuid(1)', chargees: true, amis: ['Ami'], amisIllisibles: false }
vi.mock('@/features/squad/useCompositionOptions', () => ({
  useCompositionOptions: () => composition,
}))

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { HighlightsTab } from './HighlightsTab'

interface LigneServie {
  matchId: string
  carte: string
  momentId: string
  kind: string
  gamertag: string
  startMatchMs?: number
  clip: number
  instant?: Record<string, unknown>
}

function reponse(lignes: LigneServie[], summary: Partial<Record<string, unknown>> = {}) {
  return {
    summary: {
      total_moments: lignes.length,
      matches_with_moments: new Set(lignes.map((l) => l.matchId)).size,
     
      matches_awaiting_highlights: 0,
      ...summary,
    },
    table: {
      items: lignes.map((l) => ({
        match: {
          match_id: l.matchId,
          start_time: '2026-12-01T21:05:00Z',
          start_time_label: '01/12/26 21:05',
          map_ui: l.carte,
          mode_ui: 'Slayer',
          playlist_label: 'Partie rapide',
          outcome: 'win',
          outcome_code: 2,
          score_label: '50-46',
          is_with_friends: false,
          experience_type_label: 'PvP',
          kills: 22,
          deaths: 14,
          assists: 4,
          kda: 3,
          has_replay: true,
        },
        moment: {
          id: l.momentId,
          kind: 'series',
          kind_label: l.kind,
          xuid: 'xuid(1)',
          gamertag: l.gamertag,
          rank: 1,
          score: 0.8,
          start_replay_ms: 50_000,
          end_replay_ms: 50_000 + l.clip * 1000,
          start_match_ms: l.startMatchMs,
          instant: l.instant,
        },
      })),
      pagination: { page: 1, page_size: 20, total: lignes.length },
    },
    available_sort_fields: ['start_time', 'map_ui', 'mode_ui', 'outcome_code', 'kills', 'deaths', 'assists', 'kda', 'perf_score', 'moment', 'kind', 'player', 'clip_duration', 'score'],
  }
}

const DEUX_LIGNES: LigneServie[] = [
  { matchId: 'm1', carte: 'Live Fire', momentId: 'a', kind: 'Série d’éliminations', gamertag: 'Joueur A', startMatchMs: 42_000, clip: 14 },
  { matchId: 'm1', carte: 'Live Fire', momentId: 'b', kind: 'Élimination multiple', gamertag: 'Ami', startMatchMs: 440_000, clip: 10 },
]

const dernierCorps = () => post.mock.calls[post.mock.calls.length - 1]?.[1] as Record<string, unknown>

beforeEach(() => {
  post.mockReset()
  localStorage.clear()
  composition = { options: [AMI], annuaire: [AMI], joueurXuid: 'xuid(1)', chargees: true, amis: ['Ami'], amisIllisibles: false }
  useAppShellStore.setState({ locale: 'fr', availablePlayers: [], currentTitleSlug: 'halo_infinite' })
})

describe('HighlightsTab : lecture et tableau', () => {
  it('lit le périmètre sur le joueur actif seul quand aucune composition n’est retenue', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    expect(post).toHaveBeenCalledWith('/players/JGtm/pages/highlights/query', expect.anything())
    const corps = dernierCorps()
    expect(corps.teammate_xuids).toEqual([])
    expect(corps.picked_solo_session_labels).toEqual([])
    expect(corps.pagination).toEqual({ page: 1, page_size: 20 })
    expect(corps.sort_field).toBe('start_time')
    expect(corps.sort_dir).toBe('desc')
    expect(corps.filters).toBeDefined()
  })

  it('les coéquipiers déjà choisis à l’Escouade sont cochés, et partent en xuids', async () => {
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Ami']))
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    expect(dernierCorps().teammate_xuids).toEqual(['xuid(42)'])
  })

  it('montre les colonnes du moment, le chrono du match, le compteur et le lien du rejeu à l’instant', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    const tete = within(tableau).getAllByRole('columnheader').map((c) => c.textContent)
    for (const nom of ['Moment', 'Type', 'Joueur', 'Clip']) expect(tete.some((t) => t?.includes(nom))).toBe(true)
    expect(within(tableau).getByText('0:42')).toBeInTheDocument()
    expect(within(tableau).getByText('7:20')).toBeInTheDocument()
    expect(within(tableau).getByText('Série d’éliminations')).toBeInTheDocument()
    expect(within(tableau).getByText('14 s')).toBeInTheDocument()
    expect(screen.getByText('2 temps forts dans 1 match')).toBeInTheDocument()
    const liens = within(tableau).getAllByRole('link', { name: 'Voir dans le rejeu' })
    expect(liens.map((l) => l.getAttribute('data-search'))).toEqual([
      JSON.stringify({ t: '42000', clock: 'match' }),
      JSON.stringify({ t: '440000', clock: 'match' }),
    ])
  })

  it('ajoute les colonnes « à l’instant » après « Clip », celles du match final restent', async () => {
    const instant = {
      score_own: 30, score_opponent: 25, dominance: 'opponent', alive_own: 4, alive_opponent: 3, time_left_s: 523, kills: 7,
      deaths: 2, assists: 4, fda: 6.33, streak: 3,
    }
    post.mockResolvedValue(reponse([{ ...DEUX_LIGNES[0], instant }, DEUX_LIGNES[1]]))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    const tete = within(tableau).getAllByRole('columnheader').map((c) => c.textContent?.replace(/[▲▼]/g, '').trim())
    const debut = tete.findIndex((t) => t?.startsWith('Score à l’instant'))
    expect(tete.slice(debut, debut + 10)).toEqual([
      'Score à l’instant', 'Écart à l’instant', 'Dominance à l’instant', 'En vie à l’instant', 'Temps restant à l’instant',
      'F à l’instant', 'D à l’instant', 'A à l’instant', 'FDA à l’instant', 'Série à l’instant',
    ])
    expect(tete[debut - 1]).toBe('Clip')
    for (const nom of ['F', 'D', 'A', 'FDA']) expect(tete).toContain(nom)
    const lignes = within(tableau).getAllByRole('row')
    const cellules = (i: number) => within(lignes[i]).getAllByRole('cell').map((c) => c.textContent)
    expect(cellules(1).slice(debut - 1)).toContain('30-25')
    expect(cellules(1)).toContain('Adverse')
    expect(cellules(1)).toContain('8:43')
    expect(cellules(1)).toContain('+5')
    expect(cellules(1)).toContain('4 v 3')
    // le tableau de la ligne sans état : « - » à chaque colonne
    expect(cellules(2).filter((c) => c === '-').length).toBeGreaterThanOrEqual(6)
  })

  it('sans chrono du match, aucune fausse heure : « - », et le rejeu s’ouvre sur l’axe du film', async () => {
    post.mockResolvedValue(reponse([{ ...DEUX_LIGNES[0], startMatchMs: undefined }]))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    expect(within(tableau).queryByText('0:42')).toBeNull()
    expect(within(tableau).queryByText('0:50')).toBeNull()
    const lien = within(tableau).getByRole('link', { name: 'Voir dans le rejeu' })
    expect(lien.getAttribute('data-search')).toBe(JSON.stringify({ t: '50000', clock: 'film' }))
  })

  it('« Rang » s’affiche et ne se trie pas ; un tri du serveur est relayé avec retour à la première page', async () => {
    post.mockResolvedValue({ ...reponse(DEUX_LIGNES), summary: { ...reponse(DEUX_LIGNES).summary, total_moments: 45 } })
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    const tete = within(tableau).getAllByRole('columnheader')
    expect(tete.some((c) => c.textContent === 'Rang')).toBe(true)
    expect(within(tableau).queryByRole('button', { name: /Rang/ })).toBeNull()
    fireEvent.click(screen.getByText('Suivant'))
    await waitFor(() => expect((dernierCorps().pagination as { page: number }).page).toBe(2))
    const frags = within(tableau).getAllByRole('button').find((b) => b.getAttribute('aria-label')?.toLowerCase().includes('frag'))
    fireEvent.click(frags as HTMLElement)
    await waitFor(() => expect(dernierCorps().sort_field).toBe('kills'))
    expect((dernierCorps().pagination as { page: number }).page).toBe(1)
  })
})

describe('HighlightsTab : états', () => {
  it('aucun moment et aucun filtre : le bloc pointillé dit quand les moments apparaissent', async () => {
    post.mockResolvedValue(reponse([]))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const bloc = await screen.findByTestId('highlights-empty')
    expect(bloc).toHaveTextContent('Aucun temps fort détecté')
    expect(bloc).toHaveTextContent('une fois le rejeu des matchs généré')
    expect(bloc.querySelector('.border-dashed')).not.toBeNull()
    // Jamais une action impossible : aucun bouton dans le bloc.
    expect(within(bloc).queryByRole('button')).toBeNull()
  })

  it('aucun moment avec un filtre : le bloc le dit autrement', async () => {
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Ami']))
    post.mockResolvedValue(reponse([]))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const bloc = await screen.findByTestId('highlights-empty')
    expect(bloc).toHaveTextContent('Aucun moment avec ces filtres')
  })

  it('des matchs sans temps forts calculés : une ligne discrète le dit, sous le tableau', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES, { matches_awaiting_highlights: 3 }))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const note = await screen.findByTestId('highlights-awaiting')
    expect(note).toHaveTextContent('3 matchs du périmètre n’ont pas encore de temps forts')
  })

  it('la ligne « matchs en attente » reste affichée sous le bloc vide', async () => {
    post.mockResolvedValue(reponse([], { matches_awaiting_highlights: 1 }))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('highlights-empty')
    expect(screen.getByTestId('highlights-awaiting')).toHaveTextContent('1 match du périmètre n’a pas encore de temps forts')
  })

  it('périmètre tronqué : la limite de lecture est dite', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES, { truncated: true }))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(await screen.findByTestId('highlights-truncated')).toHaveTextContent('limite de lecture')
  })

  it('un ami que l’annuaire ne traduit pas arrête la lecture et le dit', async () => {
    composition = { ...composition, amis: ['Ami', 'Fantome'] }
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Fantome']))
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(await screen.findByTestId('highlights-unknown-teammates')).toHaveTextContent('Fantome')
    expect(post).not.toHaveBeenCalled()
  })

  it('tant que l’annuaire n’est pas chargé, la lecture attend (aucun faux état vide)', () => {
    composition = { ...composition, chargees: false }
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Ami']))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(screen.getByText('Chargement…')).toBeInTheDocument()
    expect(screen.queryByTestId('highlights-empty')).toBeNull()
    expect(post).not.toHaveBeenCalled()
  })

  it('une lecture en échec le dit', async () => {
    post.mockRejectedValue(new Error('boum'))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(await screen.findByRole('alert')).toHaveTextContent('n’ont pas pu être lus')
  })
})

describe('HighlightsTab : barre de filtres', () => {
  it('porte la composition, les modes, la période et les sessions solo et escouade de la barre de l’Escouade', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    expect(screen.getByPlaceholderText(/Ajouter un coéquipier/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Modes/ })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Analyser' })).toBeInTheDocument()
    fireEvent.click(screen.getByText('Sessions'))
    expect(screen.getByText(/Session solo/)).toBeInTheDocument()
    expect(screen.getByText(/Session escouade/)).toBeInTheDocument()
  })

  it('une session d’escouade choisie part dans sa propre liste, la solo dans la sienne', async () => {
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    fireEvent.click(screen.getByText('Sessions'))
    fireEvent.click(screen.getByText(/Session escouade/))
    fireEvent.click(screen.getByRole('button', { name: 'Valider' }))
    await waitFor(() => expect(dernierCorps().picked_squad_session_labels).toEqual(['Session escouade (7)']))
    expect(dernierCorps().picked_solo_session_labels).toEqual([])
  })
})

describe('HighlightsTab : le sélecteur ne propose que les amis', () => {
  const avecUnNonAmi = () => {
    composition = { ...composition, options: [INTRUS, AMI], annuaire: [INTRUS, AMI] }
  }

  it('seuls les amis sont proposés, pas les autres coéquipiers', async () => {
    // Un nom absent du tableau (la ligne « Ami » y figure) : la proposition se repère sans ambiguïté.
    const camille = { gamertag: 'Camille', xuid: 'xuid(44)', encounter_count: 5 }
    composition = { ...composition, options: [INTRUS, camille], annuaire: [INTRUS, camille], amis: ['camille'] }
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    fireEvent.focus(screen.getByPlaceholderText(/Ajouter un coéquipier/))
    expect(await screen.findByText('Camille')).toBeInTheDocument()
    expect(screen.queryByText('Intrus')).toBeNull()
  })

  it('un non-ami mémorisé à l’Escouade n’est ni coché ni envoyé', async () => {
    avecUnNonAmi()
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Intrus', 'ami']))
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    await screen.findByTestId('explorer-matches-table')
    expect(dernierCorps().teammate_xuids).toEqual(['xuid(42)'])
    expect(screen.queryByText('Intrus')).toBeNull()
  })

  it('sans ami déclaré : la phrase et le lien vers « Amis et groupes » remplacent le sélecteur', async () => {
    composition = { ...composition, amis: [] }
    localStorage.setItem('squad-teammates-JGtm', JSON.stringify(['Ami']))
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const bloc = await screen.findByTestId('highlights-friends-empty')
    expect(bloc).toHaveTextContent('Aucun ami déclaré')
    expect(within(bloc).getByRole('link', { name: 'Ajouter des amis' })).toHaveAttribute('href', '/groups')
    expect(screen.queryByPlaceholderText(/Ajouter un coéquipier/)).toBeNull()
    // La composition mémorisée n'est pas envoyée : les amis ne sont plus connus.
    await screen.findByTestId('explorer-matches-table')
    expect(dernierCorps().teammate_xuids).toEqual([])
  })

  it('des amis déclarés, mais aucun coéquipier parmi eux : la phrase le dit', async () => {
    composition = { ...composition, options: [INTRUS], annuaire: [INTRUS], amis: ['Zoe'] }
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const bloc = await screen.findByTestId('highlights-friends-empty')
    expect(bloc).toHaveTextContent('Aucun coéquipier n’est ami')
    expect(within(bloc).getByRole('link', { name: 'Ajouter des amis' })).toBeInTheDocument()
  })

  it('une liste d’amis illisible n’est pas présentée comme une liste vide', async () => {
    composition = { ...composition, amis: [], amisIllisibles: true }
    post.mockResolvedValue(reponse(DEUX_LIGNES))
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const bloc = await screen.findByTestId('highlights-friends-empty')
    expect(bloc).toHaveTextContent('La liste d’amis n’a pas pu être lue')
    expect(bloc).not.toHaveTextContent('Aucun ami déclaré')
  })

  it('tant que les lectures n’ont pas répondu, aucun état vide affiché', () => {
    composition = { ...composition, chargees: false, options: [], amis: [] }
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(screen.queryByTestId('highlights-friends-empty')).toBeNull()
  })
})
