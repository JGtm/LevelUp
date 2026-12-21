/**
 * Escouade — réponse 200 dont `data_issues` signale un état : base occupée (`db_busy` : message
 * « Données en cours de mise à jour », page gardée), panne (une phrase en tête), coéquipiers sans
 * note (ligne discrète), ou rien.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { server } from '@/test/setup'
import type { DataIssue } from '@/lib/api/types'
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

let issues: DataIssue[]
let qc: QueryClient | null = null

beforeEach(() => {
  localStorage.clear()
  useSquadFilterStore.getState().resetFilters()
  useSquadFilterStore.setState({ lastKnownLatestSessionId: null, isAutoSnappingToLatest: false })
  useAppShellStore.setState({ locale: 'fr', isAdmin: false })
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
      HttpResponse.json({ header: {}, match_history: [], teammates: [], data_issues: issues }),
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

describe('Escouade — data_issues d\'une réponse 200', () => {
  it('db_busy : message de mise à jour avec nouvel essai, la page reste affichée', async () => {
    issues = [{ code: 'db_busy' }]
    monter()
    const message = await screen.findByTestId('squad-data-updating')
    expect(message).toHaveTextContent('Données en cours de mise à jour')
    expect(message).toHaveTextContent('Nouvel essai automatique')
    expect(screen.queryByTestId('squad-load-failure')).toBeNull()
    expect(await screen.findByTestId('contenu-onglet')).toBeInTheDocument()
  })

  it('autre code : une seule phrase d\'avertissement, sans code ni détail', async () => {
    issues = [{ code: 'map_stats' }, { code: 'teammate_matches', detail: 'Alpha' }]
    monter()
    const phrase = await screen.findByTestId('squad-load-failure')
    expect(phrase).toHaveTextContent("Une partie de la page n'a pas pu se charger. Recharge la page.")
    expect(phrase).not.toHaveTextContent('map_stats')
    expect(phrase).not.toHaveTextContent('Alpha')
    expect(screen.queryByTestId('squad-data-updating')).toBeNull()
  })

  it('coéquipier sans profil : la ligne discrète, ni message de mise à jour ni panne', async () => {
    issues = [{ code: 'teammate_not_tracked', detail: 'Alpha' }]
    monter()
    expect(await screen.findByTestId('squad-untracked')).toHaveTextContent('Note et rang de Alpha')
    expect(screen.queryByTestId('squad-data-updating')).toBeNull()
    expect(screen.queryByTestId('squad-load-failure')).toBeNull()
  })

  it('aucune dégradation : rien de tout cela', async () => {
    issues = []
    monter()
    await screen.findByTestId('contenu-onglet')
    expect(screen.queryByTestId('squad-data-updating')).toBeNull()
    expect(screen.queryByTestId('squad-load-failure')).toBeNull()
    expect(screen.queryByTestId('squad-untracked')).toBeNull()
  })
})
