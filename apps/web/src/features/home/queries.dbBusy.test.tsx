/**
 * Base occupée sur l'accueil : la page, ses favoris et ses pages de tuiles réessaient toutes les 5 s
 * tant que leur dernière erreur est un 503 de base occupée (`db_busy` ou un des deux codes propres à
 * l'accueil), même quand elles posent leur propre rythme de rechargement.
 */
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider, type Query } from '@tanstack/react-query'

const hoisted = vi.hoisted(() => ({ error: null as unknown }))

vi.mock('@/lib/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/client')>()),
  api: {
    get: vi.fn(async () => {
      throw hoisted.error
    }),
  },
}))

import { DB_BUSY_RETRY_MS } from '@/lib/api/dbBusy'
import { useHomeFavorites, useHomePage, useHomeTiles } from './queries'

type Opts = { refetchInterval: (q: Query) => number | false }

const busy = (code: string) => ({ status: 503, code, message: 'occupée', retryable: true })

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  return { client, wrapper }
}

const intervalOfFirstQuery = (client: QueryClient) => {
  const q = client.getQueryCache().getAll()[0] as Query
  return (q.options as unknown as Opts).refetchInterval(q)
}

describe.each(['db_busy', 'home_page_db_busy', 'home_page_db_recovering'])('accueil, 503 %s', (code) => {
  it('la page réessaie après 5 s', async () => {
    hoisted.error = busy(code)
    const { client, wrapper } = setup()
    const { result } = renderHook(() => useHomePage('chief'), { wrapper })
    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(intervalOfFirstQuery(client)).toBe(DB_BUSY_RETRY_MS)
  })

  it('les favoris réessaient après 5 s', async () => {
    hoisted.error = busy(code)
    const { client, wrapper } = setup()
    const { result } = renderHook(() => useHomeFavorites('chief'), { wrapper })
    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(intervalOfFirstQuery(client)).toBe(DB_BUSY_RETRY_MS)
  })

  it('une page de tuiles réessaie après 5 s', async () => {
    hoisted.error = busy(code)
    const { client, wrapper } = setup()
    const head = { recent_matches: [], recent_matches_has_more: true, recent_matches_next_before: 'c0' }
    const { result } = renderHook(() => useHomeTiles('chief', head), { wrapper })
    result.current.fetchMore()
    await waitFor(() => expect(client.getQueryCache().getAll()[0]?.state.status).toBe('error'))
    expect(intervalOfFirstQuery(client)).toBe(DB_BUSY_RETRY_MS)
  })
})

describe('accueil, autre erreur', () => {
  it('un 500 ne déclenche pas le sondage de 5 s', async () => {
    hoisted.error = { status: 500, code: 'internal_error', message: 'boom', retryable: true }
    const { client, wrapper } = setup()
    const { result } = renderHook(() => useHomeFavorites('chief'), { wrapper })
    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(intervalOfFirstQuery(client)).toBe(false)
  })
})
