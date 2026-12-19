/**
 * useReplayMapImage — LA VARIANTE DE L'IMAGE DU FOND : l'adresse du rendu reste nue, celle du plan porte
 * `?variante=plan`, chaque variante a sa clé de cache, et l'image plan qui ne se charge pas retombe sur
 * le rendu sans rien dire.
 */
import type { ReactNode } from 'react'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { createTestQueryClient } from '@/test/render-utils'

import { useReplayMapImage } from './queries'

const getBlob = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, getBlob: (p: string) => getBlob(p) } }
})

const RENDU = '/players/JGtm/matches/m1/replay/background.png'
const PLAN = '/players/JGtm/matches/m1/replay/background.png?variante=plan'
const SATELLITE = '/players/JGtm/matches/m1/replay/background.png?variante=vue3d'

/** Un `Image` qui se « décode » aussitôt, avec l'adresse d'objet qu'on lui a donnée. */
class FausseImage {
  onload: (() => void) | null = null
  onerror: (() => void) | null = null
  private source = ''
  get src() {
    return this.source
  }
  set src(valeur: string) {
    this.source = valeur
    queueMicrotask(() => this.onload?.())
  }
}

let client = createTestQueryClient()
const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={client}>{children}</QueryClientProvider>
)

beforeEach(() => {
  client = createTestQueryClient()
  getBlob.mockReset().mockResolvedValue(new Blob(['x']))
  useAppShellStore.setState({ currentTitleSlug: 'halo_infinite' })
  vi.stubGlobal('Image', FausseImage)
  let n = 0
  vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:image-${++n}`)
  vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined)
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('useReplayMapImage — variante', () => {
  it('sans variante : l’adresse du rendu, nue', async () => {
    const { result } = renderHook(() => useReplayMapImage('JGtm', 'm1', true), { wrapper })
    await waitFor(() => expect(result.current.image).not.toBeNull())
    expect(result.current.variante).toBe('rendu')
    expect(getBlob).toHaveBeenCalledTimes(1)
    expect(getBlob).toHaveBeenCalledWith(RENDU)
  })

  it('variante plan : l’adresse du plan, et le rendu n’est pas demandé', async () => {
    const { result } = renderHook(() => useReplayMapImage('JGtm', 'm1', true, 'plan'), { wrapper })
    await waitFor(() => expect(result.current.image).not.toBeNull())
    expect(result.current.variante).toBe('plan')
    expect(getBlob).toHaveBeenCalledTimes(1)
    expect(getBlob).toHaveBeenCalledWith(PLAN)
  })

  it('une clé de cache par variante : le plan ne sert jamais le rendu, ni l’inverse', async () => {
    const { result, rerender } = renderHook(
      ({ variante }: { variante: 'rendu' | 'plan' }) => useReplayMapImage('JGtm', 'm1', true, variante),
      { wrapper, initialProps: { variante: 'rendu' } },
    )
    await waitFor(() => expect(result.current.image).not.toBeNull())
    const rendu = result.current.image
    rerender({ variante: 'plan' })
    await waitFor(() => expect(getBlob).toHaveBeenCalledWith(PLAN))
    await waitFor(() => expect(result.current.image).not.toBe(rendu))
    expect(result.current.variante).toBe('plan')
    expect(client.getQueryData(queryKeys.matchReplayBackgroundImage('JGtm', 'halo_infinite', 'm1', 'rendu'))).toBe(rendu)
    expect(client.getQueryData(queryKeys.matchReplayBackgroundImage('JGtm', 'halo_infinite', 'm1', 'plan'))).toBe(
      result.current.image,
    )
    expect(queryKeys.matchReplayBackgroundImage('JGtm', 'halo_infinite', 'm1', 'plan')).not.toEqual(
      queryKeys.matchReplayBackgroundImage('JGtm', 'halo_infinite', 'm1', 'rendu'),
    )
  })

  it('l’image plan qui ne se charge pas : le rendu est servi, et la variante dite est le rendu', async () => {
    getBlob.mockImplementation((path: string) =>
      path === PLAN ? Promise.reject(new Error('404')) : Promise.resolve(new Blob(['x'])),
    )
    const { result } = renderHook(() => useReplayMapImage('JGtm', 'm1', true, 'plan'), { wrapper })
    await waitFor(() => expect(result.current.image).not.toBeNull())
    expect(result.current.variante).toBe('rendu')
    expect(getBlob).toHaveBeenCalledWith(RENDU)
  })

  it('variante satellite : l’adresse vue3d, ni le rendu ni le plan ne sont demandés', async () => {
    const { result } = renderHook(() => useReplayMapImage('JGtm', 'm1', true, 'vue3d'), { wrapper })
    await waitFor(() => expect(result.current.image).not.toBeNull())
    expect(result.current.variante).toBe('vue3d')
    expect(getBlob.mock.calls.map((c) => c[0])).toEqual([SATELLITE])
  })

  it('l’image satellite qui ne se charge pas : le rendu est servi (jamais le plan), la variante dite est le rendu', async () => {
    getBlob.mockImplementation((path: string) =>
      path === SATELLITE ? Promise.reject(new Error('404')) : Promise.resolve(new Blob(['x'])),
    )
    const { result } = renderHook(() => useReplayMapImage('JGtm', 'm1', true, 'vue3d'), { wrapper })
    await waitFor(() => expect(result.current.image).not.toBeNull())
    expect(result.current.variante).toBe('rendu')
    expect(getBlob).toHaveBeenCalledWith(RENDU)
    expect(getBlob).not.toHaveBeenCalledWith(PLAN)
  })

  it('désactivé (pas de calage) : aucune image demandée, quelle que soit la variante', () => {
    renderHook(() => useReplayMapImage('JGtm', 'm1', false, 'plan'), { wrapper })
    expect(getBlob).not.toHaveBeenCalled()
  })

  it('le plan du masque des zones et le fond affiché partagent leurs clés : une seule demande par variante', async () => {
    // Fond affiché = plan : le masque (plan) ne redemande rien.
    const plan = renderHook(
      () => ({ fond: useReplayMapImage('JGtm', 'm1', true, 'plan'), masque: useReplayMapImage('JGtm', 'm1', true, 'plan') }),
      { wrapper },
    )
    await waitFor(() => expect(plan.result.current.masque.image).not.toBeNull())
    expect(plan.result.current.masque.image).toBe(plan.result.current.fond.image)
    expect(getBlob.mock.calls.map((c) => c[0])).toEqual([PLAN])
  })

  it('fond affiché = rendu : le plan du masque est la seule demande en plus', async () => {
    const { result } = renderHook(
      () => ({ fond: useReplayMapImage('JGtm', 'm1', true, 'rendu'), masque: useReplayMapImage('JGtm', 'm1', true, 'plan') }),
      { wrapper },
    )
    await waitFor(() => expect(result.current.masque.image).not.toBeNull())
    await waitFor(() => expect(result.current.fond.image).not.toBeNull())
    expect(result.current.masque.variante).toBe('plan')
    expect(getBlob.mock.calls.map((c) => c[0] as string).sort()).toEqual([PLAN, RENDU].sort())
  })
})
