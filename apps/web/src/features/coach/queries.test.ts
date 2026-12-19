/**
 * queries.test.ts — accepter ou écarter une suggestion du coach relit tout ce qu'elle touche.
 */
import { describe, expect, it, vi, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement, type ReactNode } from 'react'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { useAcceptCoachProposal, useDismissCoachProposal } from './queries'

const P = 'jg'
const T = 'halo_infinite'

afterEach(() => vi.restoreAllMocks())

function setup() {
  useAppShellStore.setState({ currentTitleSlug: T })
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client, children })
  const keys = [
    queryKeys.challenge.list(P, T, 'fr'),
    queryKeys.arc.list(P, T, 'fr'),
    queryKeys.prestige.me(P, T),
    queryKeys.ascensionProgress(P, T, 'fr'),
    queryKeys.ascensionJourney(P, T, 'fr', '', 50),
  ]
  for (const key of keys) client.setQueryData(key, { ok: true })
  vi.spyOn(api, 'post').mockResolvedValue({})
  return { client, wrapper, keys }
}

describe('coach : invalidations', () => {
  it('accepter une suggestion relit objectifs, arcs, prestige et Ascension', async () => {
    const { client, wrapper, keys } = setup()
    const { result } = renderHook(() => useAcceptCoachProposal(P), { wrapper })
    result.current.mutate('p1')
    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    for (const key of keys) expect(client.getQueryState(key)?.isInvalidated, JSON.stringify(key)).toBe(true)
  })

  it('écarter une suggestion relit aussi la section Ascension', async () => {
    const { client, wrapper, keys } = setup()
    const { result } = renderHook(() => useDismissCoachProposal(P), { wrapper })
    result.current.mutate('p1')
    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    for (const key of keys) expect(client.getQueryState(key)?.isInvalidated, JSON.stringify(key)).toBe(true)
  })
})
