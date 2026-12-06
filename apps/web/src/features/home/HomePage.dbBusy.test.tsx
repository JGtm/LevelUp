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
      expect(screen.queryByText('home.empty.error_title')).not.toBeInTheDocument()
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
