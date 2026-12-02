/**
 * La section « Temps forts » de la page du match avec les clips : la case en tête de ligne, la colonne « État » avant
 * « Joueur », la barre « Générer les clips » restreinte à ce match, la phrase hors application de bureau, la lecture
 * seule d'un invité, et le nombre de moments cochés dans le titre replié.
 */
import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, params, ...rest }: { children?: React.ReactNode; to: string; params?: Record<string, string> } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) href = href.replace(`$${key}`, value)
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      )
    },
  }
})

const toast = vi.hoisted(() => ({ success: vi.fn(), warning: vi.fn(), error: vi.fn() }))
vi.mock('sonner', () => ({ toast }))

import { useClipSelectionStore } from '@/features/_shared/clips/clipSelectionStore'
import { job, queue, TEST_TITLE } from '@/features/_shared/clips/clips.testutil'
import { API_BASE_URL } from '@/lib/api/client'
import type { HighlightMoment } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { MatchHighlightsSection } from './MatchHighlightsSection'

const baseCaps = useAppShellStore.getState().capabilities

function moment(over: Partial<HighlightMoment>): HighlightMoment {
  return {
    id: 'a',
    rank: 1,
    kind: 'series',
    kind_label: 'Série',
    score: 3,
    xuid: '2533274800000001',
    gamertag: 'Alice',
    start_replay_ms: 40_000,
    end_replay_ms: 48_000,
    start_match_ms: 32_000,
    end_match_ms: 40_000,
    clip_duration_s: 8,
    ...over,
  }
}

const MOMENTS = [
  moment({ id: 'a' }),
  moment({ id: 'b', kind_label: 'Précision', start_replay_ms: 130_000, start_match_ms: 122_000, clip_duration_s: 12 }),
  moment({ id: 'c', kind_label: 'Objectif', start_replay_ms: 230_000, start_match_ms: 222_000, clip_duration_s: 20 }),
]

const POSTS: unknown[] = []

function serve(jobs: ReturnType<typeof job>[] = []) {
  server.use(
    http.get(`${API_BASE_URL}/players/jgtm/matches/m1/highlights`, () =>
      HttpResponse.json({ match_id: 'm1', clock_known: true, frame_interval_ms: 100, moments: MOMENTS }),
    ),
    http.get(`${API_BASE_URL}/desktop/clips`, () => HttpResponse.json(queue(jobs))),
    http.post(`${API_BASE_URL}/players/jgtm/clips`, async ({ request }) => {
      const body = (await request.json()) as { items: { match_id: string; moment_id: string }[] }
      POSTS.push(body)
      return HttpResponse.json({ items: body.items.map((i) => ({ ...i, created: true })) })
    }),
  )
}

function setInstance(opts: { clips: boolean; admin: boolean }) {
  act(() => {
    useAppShellStore.setState({
      currentTitleSlug: TEST_TITLE,
      locale: 'fr',
      availableTitles: [{ slug: TEST_TITLE, capabilities: ['highlights'] }] as never,
      capabilities: { ...(baseCaps ?? {}), can_render_clips: opts.clips } as never,
      isAdmin: opts.admin,
    })
  })
}

async function ouvrir() {
  renderWithProviders(<MatchHighlightsSection playerSlug="jgtm" matchId="m1" replayAvailable replay3d={false} locale="fr" />)
  const bouton = await screen.findByRole('button', { name: /Temps forts/ })
  fireEvent.click(bouton)
  return screen.findByTestId('match-highlights-body')
}

beforeEach(() => {
  POSTS.length = 0
  toast.success.mockReset()
  useClipSelectionStore.getState().clear()
  serve()
})

afterEach(() => {
  cleanup()
  act(() => useAppShellStore.setState({ capabilities: baseCaps, isAdmin: false }))
})

describe('hors application de bureau', () => {
  it('liste les temps forts sans case, sans état ni barre, et dit que la génération demande le poste', async () => {
    setInstance({ clips: false, admin: true })
    const corps = await ouvrir()
    await within(corps).findByRole('table')
    expect(within(corps).queryAllByRole('checkbox')).toHaveLength(0)
    expect(within(corps).queryByRole('columnheader', { name: 'État' })).toBeNull()
    expect(within(corps).getByTestId('clip-notice-desktop-only')).toBeInTheDocument()
    expect(within(corps).queryByRole('region', { name: 'Génération des clips' })).toBeNull()
  })
})

describe('administrateur du bureau', () => {
  it('pose la case en tête de ligne et l’état avant « Joueur »', async () => {
    setInstance({ clips: true, admin: true })
    const corps = await ouvrir()
    const table = await within(corps).findByRole('table')
    const tetes = within(table).getAllByRole('columnheader').map((c) => c.textContent?.trim() ?? '')
    expect(within(within(table).getAllByRole('columnheader')[0]).getByRole('checkbox', { name: 'Cocher les moments de la page' })).toBeInTheDocument()
    expect(tetes.indexOf('État')).toBe(tetes.findIndex((t) => t.startsWith('Joueur')) - 1)
    expect(within(table).getAllByRole('checkbox', { name: /Retenir pour un clip/ })).toHaveLength(3)
  })

  it('montre l’état de chaque moment, une case seulement pour ceux qui se génèrent encore', async () => {
    setInstance({ clips: true, admin: true })
    serve([
      job({ id: 'ja', match_id: 'm1', moment_id: 'a', state: 'ready' }),
      job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'cancelled' }),
    ])
    const corps = await ouvrir()
    const table = await within(corps).findByRole('table')
    await waitFor(() => expect(within(table).getByRole('img', { name: 'Le clip est prêt.' })).toBeInTheDocument())
    expect(within(table).getByRole('img', { name: 'Annulé' })).toBeInTheDocument()
    // Prêt : pas de case ; annulé : la case permet de relancer.
    expect(within(table).queryByRole('checkbox', { name: /Série/ })).toBeNull()
    expect(within(table).getByRole('checkbox', { name: /Précision/ })).toBeInTheDocument()
  })

  it('une case cochée teinte la ligne et se compte dans la barre et dans le titre replié', async () => {
    setInstance({ clips: true, admin: true })
    const corps = await ouvrir()
    const table = await within(corps).findByRole('table')
    const case1 = await within(table).findByRole('checkbox', { name: /Précision/ })
    fireEvent.click(case1)
    expect(case1.closest('tr')?.className).toContain('bg-primary/20!')
    expect(await within(corps).findByText(/moment coché/)).toHaveTextContent('1 moment coché · environ 12 s de vidéo')
    expect(screen.getByRole('button', { name: /Temps forts · 3 · 1 coché/ })).toBeInTheDocument()
  })

  it('génère les clips cochés de ce match seulement, et vide la sélection', async () => {
    setInstance({ clips: true, admin: true })
    useClipSelectionStore.getState().setMany([{ key: 'autre:z', matchId: 'autre', momentId: 'z', durationS: 30 }], true)
    const corps = await ouvrir()
    const table = await within(corps).findByRole('table')
    fireEvent.click(await within(table).findByRole('checkbox', { name: 'Cocher les moments de la page' }))
    expect(await within(corps).findByText(/moments cochés/)).toHaveTextContent('3 moments cochés · environ 40 s de vidéo')
    fireEvent.click(within(corps).getByRole('button', { name: 'Générer les clips' }))
    await waitFor(() => expect(POSTS).toHaveLength(1))
    expect(POSTS[0]).toEqual({
      items: [
        { match_id: 'm1', moment_id: 'a' },
        { match_id: 'm1', moment_id: 'b' },
        { match_id: 'm1', moment_id: 'c' },
      ],
    })
    await waitFor(() => expect(toast.success).toHaveBeenCalledWith('3 clips mis en file.'))
    // Le moment coché ailleurs reste coché.
    expect(Object.keys(useClipSelectionStore.getState().picked)).toEqual(['autre:z'])
  })
})

describe('invité du bureau', () => {
  it('voit l’état des clips, sans case ni génération', async () => {
    setInstance({ clips: true, admin: false })
    serve([job({ id: 'jb', match_id: 'm1', moment_id: 'b', state: 'running', progress: 0.2 })])
    const corps = await ouvrir()
    const table = await within(corps).findByRole('table')
    expect(await within(table).findByRole('img', { name: 'Génération du clip : 20 %' })).toBeInTheDocument()
    expect(within(table).queryAllByRole('checkbox')).toHaveLength(0)
    expect(within(corps).queryByRole('button', { name: 'Générer les clips' })).toBeNull()
    expect(await within(corps).findByText('Lecture seule')).toBeInTheDocument()
  })
})
