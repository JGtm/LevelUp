/**
 * HomePage — base occupée : sans donnée, le message « Données en cours de mise à jour » remplace la
 * page (pas l'erreur générique) ; une page déjà chargée garde ses données quand un rechargement
 * tombe sur une base occupée, avec le même message en bandeau.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import type { ReactNode } from 'react'
import { server } from '@/test/setup'
import { HomePage } from './HomePage'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => vi.fn(),
    useParams: () => ({ playerSlug: 'test-player' }),
    Link: ({ children }: { children?: ReactNode }) => <a>{children}</a>,
  }
})

const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } })
const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={client}>{children}</QueryClientProvider>
)

const busyHome = (code: string) =>
  http.get('/api/v1/players/:playerSlug/pages/home', () =>
    HttpResponse.json({ code, message: 'base occupée', retryable: true }, { status: 503 }),
  )

afterEach(() => client.clear())

describe('HomePage — base occupée', () => {
  it.each(['home_page_db_busy', 'home_page_db_recovering'])(
    'sans donnée (503 %s) : message de mise à jour, pas l\'erreur générique',
    async (code) => {
      server.use(busyHome(code))
      render(<HomePage />, { wrapper })
      expect(await screen.findByTestId('home-data-updating')).toHaveTextContent('Données en cours de mise à jour')
      expect(screen.queryByText('Accueil indisponible')).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: /réessayer/i })).not.toBeInTheDocument()
    },
  )

  it('page chargée puis rechargement sur base occupée : les données restent, avec le bandeau', async () => {
    render(<HomePage />, { wrapper })
    await waitFor(() => expect(screen.getByText('Taux de victoire')).toBeInTheDocument())
    expect(screen.queryByTestId('home-data-updating')).not.toBeInTheDocument()

    server.use(busyHome('home_page_db_busy'))
    await client.refetchQueries()
    expect(await screen.findByTestId('home-data-updating')).toBeInTheDocument()
    expect(screen.getByText('Taux de victoire')).toBeInTheDocument()
  })
})

const homeFails = (status: number, code: string) =>
  http.get('/api/v1/players/:playerSlug/pages/home', () =>
    HttpResponse.json({ code, message: 'échec', retryable: status >= 500 }, { status }),
  )

describe('HomePage — rechargement raté sur une page déjà chargée', () => {
  async function chargerPuis(echec: ReturnType<typeof http.get>) {
    render(<HomePage />, { wrapper })
    await waitFor(() => expect(screen.getByText('Taux de victoire')).toBeInTheDocument())
    server.use(echec)
    await client.refetchQueries()
  }

  it.each([
    ['erreur serveur 500', homeFails(500, 'internal_error')],
    ['erreur serveur 503 sans base occupée', homeFails(503, 'service_unavailable')],
    ['réseau coupé', http.get('/api/v1/players/:playerSlug/pages/home', () => HttpResponse.error())],
  ])('%s : les données restent, avec le bandeau', async (_nom, echec) => {
    await chargerPuis(echec)
    expect(await screen.findByTestId('home-data-updating')).toHaveTextContent('Nouvel essai automatique')
    expect(screen.getByText('Taux de victoire')).toBeInTheDocument()
    expect(screen.queryByText('Accueil indisponible')).not.toBeInTheDocument()
  })

  it.each([
    [404, 'player_not_found'],
    [403, 'player_forbidden'],
  ])('%i : la page est remplacée par l\'erreur, sans bandeau', async (status, code) => {
    await chargerPuis(homeFails(status, code))
    expect(await screen.findByText('Accueil indisponible')).toBeInTheDocument()
    expect(screen.queryByTestId('home-data-updating')).not.toBeInTheDocument()
    expect(screen.queryByText('Taux de victoire')).not.toBeInTheDocument()
  })
})
