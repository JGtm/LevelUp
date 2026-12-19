/**
 * Escouade — la requête de la page échoue : une base occupée (503 db_busy) affiche « Données en
 * cours de mise à jour » (la requête se relance seule, défaut du queryClient), toute autre erreur
 * garde le message d'erreur rouge de la page.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { server } from '@/test/setup'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import { useAppShellStore } from '@/stores/appShellStore'
import { SquadLayout } from './SquadLayout'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'p' }),
    useSearch: () => ({}),
    useMatchRoute: () => () => null,
    useNavigate: () => vi.fn(),
    useRouterState: ({ select }: { select: (s: unknown) => unknown }) =>
      select({ location: { pathname: '/t/halo_infinite/players/p/squad/synergies' } }),
    Outlet: () => <div data-testid="contenu-onglet" />,
    Link: ({ children }: { children?: ReactNode }) => <a>{children}</a>,
  }
})

const RESOLVE = {
  effective: {
    filter_mode: 'period',
    period: { start_date: null, end_date: null },
    sessions: { picked_sessions: [], gap_minutes: 120 },
    cascade: { experience_types: [], playlists: [], modes: [], maps: [] },
  },
  available_options: { experience_types: [], playlists: [], modes: [], maps: [] },
  period_presets: [{ preset_id: 'all', count: 3 }],
}

let corpsErreur: { status: number; body: Record<string, unknown> }
let qc: QueryClient | null = null

beforeEach(() => {
  localStorage.clear()
  useSquadFilterStore.getState().resetFilters()
  useSquadFilterStore.setState({ lastKnownLatestSessionId: null, isAutoSnappingToLatest: false })
  useAppShellStore.setState({ locale: 'fr' })
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
      HttpResponse.json(corpsErreur.body, { status: corpsErreur.status }),
    ),
    http.get('/api/v1/players/:playerSlug/pages/teammates/sessions', () =>
      HttpResponse.json({ composition_sessions: [], latest_composition_session: '' }),
    ),
    http.post('/api/v1/players/:playerSlug/filters/resolve', () => HttpResponse.json(RESOLVE)),
  )
})

afterEach(() => {
  qc?.clear()
  qc = null
})

function monter() {
  qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={qc}>
      <SquadLayout />
    </QueryClientProvider>,
  )
}

describe('Escouade — lecture de la page en échec', () => {
  it('base occupée (503 db_busy) : message de mise à jour, pas le message d\'erreur rouge', async () => {
    corpsErreur = { status: 503, body: { code: 'db_busy', message: 'database is currently busy', retryable: true } }
    monter()
    const message = await screen.findByTestId('squad-data-updating')
    expect(message).toHaveTextContent('Données en cours de mise à jour')
    expect(message).toHaveTextContent('Nouvel essai automatique')
    expect(screen.queryByText(/^Erreur :/)).toBeNull()
  })

  it.each([
    { status: 500, body: { code: 'internal_error', message: 'boom', retryable: true } },
    { status: 503, body: { code: 'capability_not_supported', message: 'non supporté', retryable: false } },
  ])('autre erreur %#: message d\'erreur inchangé, pas de message de mise à jour', async (reponse) => {
    corpsErreur = reponse
    monter()
    await waitFor(() => expect(screen.getByText(/^Erreur :/)).toBeInTheDocument())
    expect(screen.queryByTestId('squad-data-updating')).toBeNull()
  })

  it('page déjà chargée puis rechargement sur base occupée : le contenu reste, avec le message de mise à jour', async () => {
    let occupee = false
    server.use(
      http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
        occupee
          ? HttpResponse.json({ code: 'db_busy', message: 'database is currently busy', retryable: true }, { status: 503 })
          : HttpResponse.json({ header: {}, match_history: [] }),
      ),
    )
    monter()
    await screen.findByTestId('contenu-onglet')
    occupee = true
    await qc?.refetchQueries()
    expect(await screen.findByTestId('squad-data-updating')).toBeInTheDocument()
    expect(screen.getByTestId('contenu-onglet')).toBeInTheDocument()
  })
})
