/**
 * useMatchHighlights — une seule porte de titre (la capacité `highlights`), une clé qui porte la langue,
 * et les trois issues de la route lues sans rejeu ni requête inutile.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'

import { api } from '@/lib/api/client'
import type { MatchHighlightsPage } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { useMatchHighlights } from './useMatchHighlights'

vi.mock('@/lib/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/client')>()),
  api: { get: vi.fn(), post: vi.fn() },
  setApiTitleSlug: vi.fn(),
  setApiLocale: vi.fn(),
}))

const apiGet = vi.mocked(api.get)

const PAGE: MatchHighlightsPage = {
  match_id: 'm1',
  clock_known: true,
  frame_interval_ms: 33,
  moments: [
    {
      id: 'a',
      rank: 1,
      kind: 'series',
      kind_label: 'Série',
      score: 2,
      xuid: '1',
      start_replay_ms: 1000,
      end_replay_ms: 2000,
      clip_duration_s: 8,
    },
  ],
}

function wrapperOf(client: QueryClient) {
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
}

function poserTitre(capabilities: string[], locale: 'fr' | 'en' = 'fr') {
  useAppShellStore.setState({
    currentTitleSlug: 'halo_infinite',
    locale,
    availableTitles: [{ slug: 'halo_infinite', capabilities }] as never,
  })
}

beforeEach(() => {
  apiGet.mockReset()
})

describe('useMatchHighlights', () => {
  it('titre avec la capacité : lit la route une fois et rend les moments', async () => {
    poserTitre(['highlights'])
    apiGet.mockResolvedValue(PAGE)
    const client = new QueryClient()
    const { result } = renderHook(() => useMatchHighlights('joueur', 'm1'), { wrapper: wrapperOf(client) })

    await waitFor(() => expect(result.current.kind).toBe('ready'))
    expect(apiGet).toHaveBeenCalledTimes(1)
    expect(apiGet).toHaveBeenCalledWith('/players/joueur/matches/m1/highlights')
  })

  it('titre sans la capacité : caché, et aucune requête ne part', () => {
    poserTitre(['media'])
    const client = new QueryClient()
    const { result } = renderHook(() => useMatchHighlights('joueur', 'm1'), { wrapper: wrapperOf(client) })

    expect(result.current).toEqual({ kind: 'hidden' })
    expect(apiGet).not.toHaveBeenCalled()
  })

  it('404 highlights_not_available : état vide, sans nouvel essai', async () => {
    poserTitre(['highlights'])
    apiGet.mockRejectedValue({ code: 'highlights_not_available', status: 404, message: 'x' })
    const client = new QueryClient()
    const { result } = renderHook(() => useMatchHighlights('joueur', 'm1'), { wrapper: wrapperOf(client) })

    await waitFor(() => expect(result.current).toEqual({ kind: 'empty' }))
    expect(apiGet).toHaveBeenCalledTimes(1)
  })

  it('503 capability_not_supported : caché', async () => {
    poserTitre(['highlights'])
    apiGet.mockRejectedValue({ code: 'capability_not_supported', status: 503, message: 'x' })
    const client = new QueryClient()
    const { result } = renderHook(() => useMatchHighlights('joueur', 'm1'), { wrapper: wrapperOf(client) })

    await waitFor(() => expect(apiGet).toHaveBeenCalled())
    await waitFor(() => expect(result.current).toEqual({ kind: 'hidden' }))
  })

  it('la langue est dans la clé : changer de langue relit la route', async () => {
    poserTitre(['highlights'], 'fr')
    apiGet.mockResolvedValue(PAGE)
    const client = new QueryClient()
    const { result, rerender } = renderHook(() => useMatchHighlights('joueur', 'm1'), {
      wrapper: wrapperOf(client),
    })
    await waitFor(() => expect(result.current.kind).toBe('ready'))

    poserTitre(['highlights'], 'en')
    rerender()

    await waitFor(() => expect(apiGet).toHaveBeenCalledTimes(2))
  })
})
