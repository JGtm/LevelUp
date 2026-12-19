/**
 * L'onglet « Temps forts » avec les clips : la case à cocher avant « Rejeu », la colonne « État » avant « Joueur », la ligne
 * cochée teintée, la barre d'action, et les trois vues (instance sans la capacité, invité, administrateur).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'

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
const get = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, post: (...a: unknown[]) => post(...a), get: (...a: unknown[]) => get(...a) } }
})

const toast = vi.hoisted(() => ({ success: vi.fn(), warning: vi.fn(), error: vi.fn() }))
vi.mock('sonner', () => ({ toast }))

vi.mock('@/lib/query/useFiltersPreview', () => ({
  useFiltersPreview: () => ({
    data: {
      available_options: { experience_types: [], playlists: [], modes: [], maps: [] },
      session_options: { all_sessions: [], solo_labels: [], squad_labels: [] },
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

vi.mock('@/features/squad/useCompositionOptions', () => ({
  useCompositionOptions: () => ({ options: [], annuaire: [], joueurXuid: 'xuid(1)', chargees: true, amis: [], amisIllisibles: false }),
}))

import { useClipSelectionStore } from '@/features/_shared/clips/clipSelectionStore'
import { job, queue, TEST_TITLE } from '@/features/_shared/clips/clips.testutil'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { HighlightsTab } from './HighlightsTab'

const baseCaps = useAppShellStore.getState().capabilities

function ligne(momentId: string, kind: string, clock: number, clip: number) {
  return {
    match: {
      match_id: 'm1',
      start_time: '2026-12-01T21:05:00Z',
      start_time_label: '01/12/26 21:05',
      map_ui: 'Live Fire',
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
      id: momentId,
      kind: 'series',
      kind_label: kind,
      xuid: 'xuid(1)',
      gamertag: 'Joueur A',
      rank: 1,
      score: 0.8,
      start_replay_ms: 50_000,
      end_replay_ms: 50_000 + clip * 1000,
      start_match_ms: clock,
    },
  }
}

const REPONSE = {
  summary: { total_moments: 3, matches_with_moments: 1, matches_awaiting_highlights: 0 },
  table: {
    items: [ligne('a', 'Série', 42_000, 14), ligne('b', 'Multiple', 440_000, 10), ligne('c', 'Objectif', 600_000, 18)],
    pagination: { page: 1, page_size: 20, total: 3 },
  },
  available_sort_fields: ['start_time'],
}

function setInstance(opts: { clips: boolean; admin: boolean }) {
  act(() => {
    useAppShellStore.setState({
      capabilities: { ...(baseCaps ?? {}), can_render_clips: opts.clips } as never,
      isAdmin: opts.admin,
      currentTitleSlug: TEST_TITLE,
      locale: 'fr',
      availablePlayers: [],
    })
  })
}

function serveQueue(jobs = [] as ReturnType<typeof job>[], block = { reason: '', message: '' }) {
  get.mockImplementation((path: string) =>
    path === '/desktop/clips' ? Promise.resolve(queue(jobs, block as never)) : Promise.reject(new Error('hors test')),
  )
}

beforeEach(() => {
  post.mockReset()
  get.mockReset()
  toast.success.mockReset()
  localStorage.clear()
  useClipSelectionStore.getState().clear()
  post.mockResolvedValue(REPONSE)
  serveQueue()
})

afterEach(() => {
  cleanup()
  act(() => useAppShellStore.setState({ capabilities: baseCaps, isAdmin: false }))
})

const entetes = (tableau: HTMLElement) => within(tableau).getAllByRole('columnheader').map((c) => c.textContent?.trim() ?? '')

describe('sans la capacité de rendu des clips', () => {
  it('liste les temps forts sans case, sans état, sans barre, et dit que la génération demande le bureau', async () => {
    setInstance({ clips: false, admin: true })
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    expect(within(tableau).queryAllByRole('checkbox')).toHaveLength(0)
    expect(entetes(tableau)).not.toContain('État')
    expect(screen.queryByRole('region', { name: 'Génération des clips' })).toBeNull()
    expect(screen.getByTestId('clip-notice-desktop-only')).toBeInTheDocument()
    // La file des clips n'est pas lue : la route n'existe pas hors du bureau.
    expect(get.mock.calls.some((c) => c[0] === '/desktop/clips')).toBe(false)
  })
})

describe('administrateur du bureau', () => {
  it('pose la case avant « Rejeu » et l’état avant « Joueur »', async () => {
    setInstance({ clips: true, admin: true })
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    await waitFor(() => expect(get).toHaveBeenCalled())
    const tete = entetes(tableau)
    const iRejeu = tete.findIndex((t) => t.includes('Rejeu'))
    const iEtat = tete.indexOf('État')
    const iJoueur = tete.findIndex((t) => t.startsWith('Joueur'))
    expect(iEtat).toBeGreaterThan(tete.findIndex((t) => t.startsWith('Type')))
    expect(iEtat).toBe(iJoueur - 1)
    // La case « tout cocher » tient la première cellule d'en-tête, avant « Rejeu ».
    const premier = within(tableau).getAllByRole('columnheader')[0]
    expect(within(premier).getByRole('checkbox', { name: 'Cocher les moments de la page' })).toBeInTheDocument()
    expect(iRejeu).toBeGreaterThan(0)
    expect(within(tableau).getAllByRole('checkbox', { name: /Retenir pour un clip/ })).toHaveLength(3)
  })

  it('montre un symbole par état de clip : une case seulement quand le moment se génère encore', async () => {
    setInstance({ clips: true, admin: true })
    serveQueue([
      job({ id: 'ja', match_id: 'm1', moment_id: 'a', state: 'ready' }),
      job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'running', progress: 0.5 }),
      job({ id: 'jc', match_id: 'm1', moment_id: 'c', state: 'failed' }),
    ])
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    await waitFor(() => expect(within(tableau).getByRole('img', { name: 'Le clip est prêt.' })).toBeInTheDocument())
    expect(within(tableau).getByRole('img', { name: 'Génération du clip : 50 %' })).toBeInTheDocument()
    expect(within(tableau).getByRole('img', { name: 'La génération du clip a échoué.' })).toBeInTheDocument()
    // Prêt et en cours : pas de case ; l'échec se recoche pour relancer.
    const cases = within(tableau).getAllByRole('checkbox', { name: /Retenir pour un clip/ })
    expect(cases).toHaveLength(1)
    expect(cases[0]).toHaveAccessibleName('Retenir pour un clip : Objectif 10:00')
  })

  it('montre la miniature d’un clip prêt : figée au repos, animée au survol et au focus, rien pour les autres états', async () => {
    setInstance({ clips: true, admin: true })
    const url = '/api/v1/players/joueur/media/files/joueur/thumbs/a.webp'
    serveQueue([
      job({ id: 'ja', match_id: 'm1', moment_id: 'a', state: 'ready', thumbnail_url: url }),
      job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'ready' }),
      job({ id: 'jc', match_id: 'm1', moment_id: 'c', state: 'running', progress: 0.5 }),
    ])
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    const vignette = await within(tableau).findByRole('img', { name: 'Aperçu du clip' })
    // Une seule vignette : le clip prêt sans miniature et le clip en cours n'en montrent pas.
    expect(within(tableau).getAllByRole('img', { name: 'Aperçu du clip' })).toHaveLength(1)
    const images = () => vignette.querySelectorAll('img')
    expect(images()).toHaveLength(1)
    expect(images()[0]).toHaveAttribute('src', url)
    fireEvent.mouseEnter(vignette)
    expect(images()).toHaveLength(2)
    expect(images()[1].getAttribute('src')).toMatch(/^.+#h=\d+$/)
    fireEvent.mouseLeave(vignette)
    expect(images()).toHaveLength(1)
    fireEvent.focus(vignette)
    expect(images()).toHaveLength(2)
    fireEvent.blur(vignette)
    expect(images()).toHaveLength(1)
    // Rien d'impossible à cliquer : la vignette n'est ni un bouton ni un lien.
    expect(vignette.closest('a,button')).toBeNull()
  })

  it('une case cochée teinte la ligne, compte le moment et sa durée dans la barre', async () => {
    setInstance({ clips: true, admin: true })
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    const premiere = await within(tableau).findByRole('checkbox', { name: 'Retenir pour un clip : Série 0:42' })
    premiere.focus()
    fireEvent.click(premiere)
    // La colonne ne se reconstruit pas à chaque case : le focus reste sur la case cochée au clavier.
    expect(premiere.isConnected).toBe(true)
    expect(document.activeElement).toBe(premiere)
    expect(premiere.closest('tr')?.className).toContain('bg-primary/20!')
    expect(await screen.findByText(/moment coché/)).toHaveTextContent('1 moment coché · environ 14 s de vidéo')
    fireEvent.click(within(tableau).getByRole('checkbox', { name: 'Cocher les moments de la page' }))
    expect(screen.getByText(/moments cochés/)).toHaveTextContent('3 moments cochés · environ 42 s de vidéo')
    expect(screen.getByRole('link', { name: 'Voir la file' })).toHaveAttribute('href', '/admin/tasks')
  })

  it('« Générer les clips » envoie les moments cochés, puis vide la sélection', async () => {
    setInstance({ clips: true, admin: true })
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    fireEvent.click(await within(tableau).findByRole('checkbox', { name: 'Retenir pour un clip : Multiple 7:20' }))
    post.mockImplementation((path: string) =>
      path === '/players/JGtm/clips'
        ? Promise.resolve({ items: [{ match_id: 'm1', moment_id: 'b', created: true }] })
        : Promise.resolve(REPONSE),
    )
    fireEvent.click(await screen.findByRole('button', { name: 'Générer les clips' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/players/JGtm/clips', { items: [{ match_id: 'm1', moment_id: 'b' }] }))
    await waitFor(() => expect(toast.success).toHaveBeenCalledWith('1 clip mis en file.'))
    expect(useClipSelectionStore.getState().picked).toEqual({})
  })

  it('dit l’état de la file dans la barre : rendu en cours, attente, motif de pause', async () => {
    setInstance({ clips: true, admin: true })
    serveQueue(
      [
        job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'running', progress: 0.38 }),
        job({ id: 'jc', match_id: 'm1', moment_id: 'c', state: 'paused', message: 'Partie en cours.' }),
      ],
      { reason: 'game', message: 'Partie en cours.' },
    )
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    expect(await screen.findByTestId('clip-queue-line')).toHaveTextContent('Rendu en cours : 38 % · 1 en attente · Partie en cours.')
  })
})

describe('invité du bureau', () => {
  it('voit l’état des clips et la file en lecture seule, sans case ni génération', async () => {
    setInstance({ clips: true, admin: false })
    serveQueue([job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'running', progress: 0.1 })])
    renderWithProviders(<HighlightsTab playerSlug="JGtm" />)
    const tableau = await screen.findByTestId('explorer-matches-table')
    expect(await within(tableau).findByRole('img', { name: 'Génération du clip : 10 %' })).toBeInTheDocument()
    expect(entetes(tableau)).toContain('État')
    expect(within(tableau).queryAllByRole('checkbox')).toHaveLength(0)
    expect(screen.getByTestId('clip-notice-read-only')).toBeInTheDocument()
    expect(await screen.findByText('Lecture seule')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Générer les clips' })).toBeNull()
    expect(screen.queryByRole('link', { name: 'Voir la file' })).toBeNull()
  })
})
