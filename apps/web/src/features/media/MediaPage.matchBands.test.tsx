/**
 * La galerie regroupée par match, et le symbole des clips générés : l'option « Par match » du menu de regroupement, la mosaïque en
 * bandes (un match par bande, les médias sans match à part), le regroupement qui ne part pas au serveur, et la pellicule sur la
 * vignette d'un clip généré depuis le rejeu 3D.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useNavigate: () => vi.fn(), useParams: () => ({ playerSlug: 'test-player' }) }
})

import { MEDIA_PREFS_DEFAULTS, useMediaPrefsStore } from '@/stores/mediaPrefsStore'
import { useAppShellStore } from '@/stores/appShellStore'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { MediaPage } from './MediaPage'

function item(file: string, matchId: string | null, extra: Record<string, unknown> = {}) {
  return {
    basename: file,
    file_path: `/media/${file}`,
    kind: 'screenshot',
    thumbnail_path: `/media/${file}.jpg`,
    capture_end_utc: null,
    match_id: matchId,
    match_start_time: '2026-12-01T10:00:00Z',
    section: 'mine',
    owner_gamertag: null,
    map_name: 'Recharge',
    mode_name: 'Slayer',
    liked: false,
    like_count: 0,
    ...extra,
  }
}

const ITEMS = [
  item('a1.png', 'm1'),
  item('b1.png', 'm2'),
  item('a2.png', 'm1'),
  item('libre.png', null),
  item('clip-genere.mp4', 'm2', { kind: 'clip', origin: 'replay_3d_clip', thumbnail_path: null, map_name: 'Streets' }),
  item('clip-jeu.mp4', 'm2', { kind: 'clip', thumbnail_path: null }),
]

const BODIES: unknown[] = []

function serve(items: ReturnType<typeof item>[] = ITEMS) {
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/media', async ({ request }) => {
      BODIES.push(await request.json())
      return HttpResponse.json({
        items: {
          items,
          pagination: { total: items.length, page: 1, page_size: 24, has_next: false, has_prev: false },
          freshness: null,
        },
        total_mine: items.length,
        total_teammates: 0,
        total_unassigned: 1,
        available_filters: { maps: [], modes: [] },
      })
    }),
  )
}

afterEach(() => {
  BODIES.length = 0
  act(() => {
    useAppShellStore.setState({ locale: 'fr' })
    useMediaPrefsStore.setState({ ...MEDIA_PREFS_DEFAULTS })
  })
})

describe('MediaPage — Par match', () => {
  it('propose « Par match » dans le menu de regroupement', async () => {
    serve()
    renderWithProviders(<MediaPage />)
    const menu = await screen.findByLabelText('Groupement de la galerie')
    expect(within(menu).getByRole('option', { name: 'Par match' })).toBeInTheDocument()
  })

  it('range la mosaïque en bandes, un match par bande, les médias sans match à la fin, sans libellé de groupe', async () => {
    act(() => useMediaPrefsStore.setState({ groupBy: 'match', authorSlugs: [] }))
    serve()
    renderWithProviders(<MediaPage />)
    const bandes = await screen.findByTestId('media-match-bands')
    const cellules = within(bandes).getAllByRole('listitem')
    expect(cellules.map((c) => c.getAttribute('data-band-group'))).toEqual([
      'match:m1',
      'match:m1',
      'match:m2',
      'match:m2',
      'match:m2',
      'match:__none__',
    ])
    expect(screen.queryByRole('heading', { level: 3 })).toBeNull()
  })

  it('le diaporama suit l’ordre affiché : depuis un média, « suivant » ouvre le média suivant de la mosaïque, pas celui du serveur', async () => {
    act(() => useMediaPrefsStore.setState({ groupBy: 'match', authorSlugs: [] }))
    // Ordre du serveur : A (match 1), X (sans match), B (match 1). Mosaïque par match : A, B, puis X.
    serve([
      item('a.png', 'm1', { map_name: 'Recharge' }),
      item('x.png', null, { map_name: 'Aquarius' }),
      item('b.png', 'm1', { map_name: 'Streets' }),
    ])
    renderWithProviders(<MediaPage />)
    await screen.findByTestId('media-match-bands')
    fireEvent.click(screen.getByAltText('a.png'))
    expect(await screen.findByText(/^1\/3 · Recharge/)).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'ArrowRight' })
    expect(screen.getByText(/^2\/3 · Streets/)).toBeInTheDocument()
    // Le visualiseur ignore une flèche pendant l'animation du recentrage : on la renvoie jusqu'à l'arrivée.
    await waitFor(() => {
      fireEvent.keyDown(window, { key: 'ArrowRight' })
      expect(screen.getByText(/^3\/3 · Aquarius/)).toBeInTheDocument()
    })
  })

  it('ne transmet pas au serveur un regroupement qu’il ne connaît pas', async () => {
    act(() => useMediaPrefsStore.setState({ groupBy: 'match', authorSlugs: [] }))
    serve()
    renderWithProviders(<MediaPage />)
    await screen.findByTestId('media-match-bands')
    expect(BODIES.length).toBeGreaterThan(0)
    expect((BODIES[0] as { group_by: unknown }).group_by).toBeNull()
  })

  it('les autres regroupements gardent leurs sections à titre, sans bande', async () => {
    act(() => useMediaPrefsStore.setState({ groupBy: 'map', authorSlugs: [] }))
    serve()
    renderWithProviders(<MediaPage />)
    expect(await screen.findByRole('heading', { level: 3, name: 'Recharge' })).toBeInTheDocument()
    expect(screen.queryByTestId('media-match-bands')).toBeNull()
    await waitFor(() => expect(BODIES.some((b) => (b as { group_by: unknown }).group_by === 'map')).toBe(true))
  })
})

describe('MediaPage — clips générés', () => {
  it('pose une pellicule sur la vignette d’un clip généré depuis le rejeu 3D, et sur celle-là seulement', async () => {
    act(() => useMediaPrefsStore.setState({ authorSlugs: [] }))
    serve()
    renderWithProviders(<MediaPage />)
    const badges = await screen.findAllByTestId('generated-clip-badge')
    expect(badges).toHaveLength(1)
    expect(badges[0]).toHaveAccessibleName('Clip généré depuis le rejeu 3D')
    expect(badges[0].closest('article')?.textContent).toContain('Streets')
    expect(badges[0].querySelector('rect')).not.toBeNull()
  })
})
