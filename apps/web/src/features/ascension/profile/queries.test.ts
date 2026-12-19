/**
 * queries.test.ts — changement de cap : un seul appel de démarrage, le serveur abandonne l'ancien cap.
 */
import { describe, expect, it, vi, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement, type ReactNode } from 'react'
import { api } from '@/lib/api/client'
import { useChangeFocus } from './queries'

function wrapper({ children }: { children: ReactNode }) {
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } })
  return createElement(QueryClientProvider, { client, children })
}

afterEach(() => vi.restoreAllMocks())

const BODY = { axis: 'shooting', playlist_group: 'all' }

describe('useChangeFocus', () => {
  it('démarre le nouveau cap en un seul appel, sans abandon séparé', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue(undefined)
    const { result } = renderHook(() => useChangeFocus('JGtm'), { wrapper })
    result.current.mutate(BODY)
    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(post.mock.calls.map((c) => c[0])).toEqual(['/players/JGtm/campaigns'])
    expect(post.mock.calls[0][1]).toEqual(BODY)
  })

  it('si le démarrage échoue, l erreur remonte et rien d autre n est appelé', async () => {
    const post = vi.spyOn(api, 'post').mockRejectedValue(new Error('refus'))
    const { result } = renderHook(() => useChangeFocus('JGtm'), { wrapper })
    result.current.mutate(BODY)
    await waitFor(() => expect(result.current.isError).toBe(true))
    expect(post).toHaveBeenCalledTimes(1)
  })
})
