/**
 * Le calage du fond d'une carte vient du sidecar du fond (`/tactical/{map}/background`) :
 * une seule requête, `null` quand la carte n'a pas de fond figé.
 */
import { describe, expect, it, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useTacticalMapBackgroundFrame } from './queries'

const get = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (path: string) => get(path) } }
})

const CALAGE = { metersPerPixel: 0.5, originX: -10, originY: 30, widthPx: 80, heightPx: 40, convention: 'c' }

function monter<T>(hook: () => T) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  return renderHook(hook, { wrapper })
}

describe('useTacticalMapBackgroundFrame', () => {
  it('rend le calage du sidecar du fond, en une seule requête', async () => {
    get.mockReset().mockResolvedValue({ calibration: CALAGE })
    const { result } = monter(() => useTacticalMapBackgroundFrame('JGtm', 'streets'))
    await waitFor(() => expect(result.current).not.toBeNull())
    expect(result.current?.widthM).toBeGreaterThan(0)
    expect(get).toHaveBeenCalledTimes(1)
    expect(get.mock.calls[0][0]).toContain('/tactical/streets/background')
  })

  it('carte sans fond figé : null', async () => {
    get.mockReset().mockResolvedValue({})
    const { result } = monter(() => useTacticalMapBackgroundFrame('JGtm', 'streets'))
    await waitFor(() => expect(get).toHaveBeenCalled())
    expect(result.current).toBeNull()
  })
})
