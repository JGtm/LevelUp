/**
 * useTacticalMapBackgroundImage — le fond précédent reste posé pendant que le nouveau se télécharge : demander le rendu quand seul le plan est
 * en cache garde le plan (jamais un cadre vide) et dit que l'image demandée n'est pas encore là (`pending`).
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { MapBackgroundImageVariant } from '@/lib/replay/mapBackgroundVariant'

import { useTacticalMapBackgroundImage } from './queries'

const getBlob = vi.hoisted(() => vi.fn())
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, getBlob: (path: string) => getBlob(path) } }
})

/** Une réponse qu'un test résout quand il veut. */
function differee() {
  let resoudre: (b: Blob) => void = () => {}
  const promesse = new Promise<Blob>((ok) => {
    resoudre = ok
  })
  return { promesse, resoudre }
}

function monter(variante: MapBackgroundImageVariant) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
  return renderHook(({ v }) => useTacticalMapBackgroundImage('JGtm', 'streets', true, v), { wrapper, initialProps: { v: variante } })
}

let compte = 0
beforeEach(() => {
  compte = 0
  vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:image-${++compte}`)
})
afterEach(() => {
  vi.restoreAllMocks()
  getBlob.mockReset()
})

describe('le fond précédent reste posé', () => {
  it('le rendu demandé alors que seul le plan est chargé : le plan reste, dit « plan », et l’attente est annoncée', async () => {
    const rendu = differee()
    getBlob.mockImplementation((chemin: string) => (chemin.includes('variante=plan') ? Promise.resolve(new Blob()) : rendu.promesse))
    const { result, rerender } = monter('plan')
    await waitFor(() => expect(result.current.url).toBe('blob:image-1'))
    expect(result.current).toMatchObject({ variante: 'plan', pending: false })

    rerender({ v: 'rendu' })
    // Le rendu se télécharge : le plan reste posé, jamais un cadre vide.
    expect(result.current.url).toBe('blob:image-1')
    expect(result.current.variante).toBe('plan')
    expect(result.current.pending).toBe(true)

    await act(async () => rendu.resoudre(new Blob()))
    await waitFor(() => expect(result.current.variante).toBe('rendu'))
    expect(result.current.url).toBe('blob:image-2')
    expect(result.current.pending).toBe(false)
  })

  it('revenir à un fond déjà en cache ne demande rien et n’attend rien', async () => {
    getBlob.mockResolvedValue(new Blob())
    const { result, rerender } = monter('plan')
    await waitFor(() => expect(result.current.pending).toBe(false))
    rerender({ v: 'rendu' })
    await waitFor(() => expect(result.current.variante).toBe('rendu'))
    const appels = getBlob.mock.calls.length
    rerender({ v: 'plan' })
    expect(result.current).toMatchObject({ variante: 'plan', pending: false })
    expect(getBlob).toHaveBeenCalledTimes(appels)
  })

  it('le tout premier fond : rien à garder, l’attente est annoncée', () => {
    getBlob.mockReturnValue(new Promise(() => {}))
    const { result } = monter('rendu')
    expect(result.current).toMatchObject({ url: null, pending: true })
  })

  it('un plan qui échoue demande le rendu : c’est lui qu’on attend, puis plus rien', async () => {
    const rendu = differee()
    getBlob.mockImplementation((chemin: string) => (chemin.includes('variante=plan') ? Promise.reject(new Error('404')) : rendu.promesse))
    const { result } = monter('plan')
    await waitFor(() => expect(getBlob.mock.calls.some(([c]) => !String(c).includes('variante'))).toBe(true))
    expect(result.current.pending).toBe(true)
    await act(async () => rendu.resoudre(new Blob()))
    await waitFor(() => expect(result.current.pending).toBe(false))
    expect(result.current.variante).toBe('rendu')
  })

  it('une image qui échoue sans repli n’est pas attendue pour toujours', async () => {
    getBlob.mockRejectedValue(new Error('404'))
    const { result } = monter('rendu')
    await waitFor(() => expect(result.current.pending).toBe(false))
    expect(result.current.url).toBeNull()
  })
})
