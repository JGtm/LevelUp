/**
 * replay3dQueries : le document complet de la scène (plusieurs centaines de Mio une fois préparé par la scène) ne
 * survit pas à la page du rejeu. Il reste en cache tant que la page l'observe (bascules 2D / 3D comprises) et quitte le
 * cache dès que la page est démontée.
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, render, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

const get = vi.hoisted(() => vi.fn(async () => ({ matchId: 'm1' })))
vi.mock('@/lib/api/client', async (original) => ({
  ...(await original<typeof import('@/lib/api/client')>()),
  api: { get, post: vi.fn() },
}))

import { useReplay3dDocument } from './replay3dQueries'

afterEach(() => {
  cleanup()
  get.mockClear()
})

function Doc({ enabled }: { enabled: boolean }) {
  useReplay3dDocument('jgtm', 'm1', enabled)
  return null
}

describe('useReplay3dDocument', () => {
  it('garde le document tant que la page l’observe, même désactivé, et le retire dès qu’elle se démonte', async () => {
    // Le client de l'application : la rétention par défaut de 10 min (`app/queryClient.ts`), pas celle des tests.
    const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 10 * 60 * 1000 } } })
    const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
    const key = queryKeys.matchReplay3dDocument('jgtm', useAppShellStore.getState().currentTitleSlug, 'm1')
    const view = render(<Doc enabled />, { wrapper })
    await waitFor(() => expect(client.getQueryData(key)).toEqual({ matchId: 'm1' }))
    // Bascule en 2D : la requête n'est plus active, la page l'observe encore.
    view.rerender(<Doc enabled={false} />)
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 10)) })
    expect(client.getQueryData(key)).toEqual({ matchId: 'm1' })
    view.unmount()
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 10)) })
    expect(client.getQueryCache().find({ queryKey: key })).toBeUndefined()
  })
})
