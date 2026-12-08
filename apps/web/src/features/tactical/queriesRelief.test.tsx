/**
 * Tests — queriesRelief : où se lit le relief du fond d'une carte de l'onglet Tactique, sous quelles clés, et ce
 * que le sidecar du fond en annonce.
 */
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createTestQueryClient } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { tacticalReliefSource, useTacticalBackgroundElement, useTacticalMapOffers } from './queriesRelief'

const get = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (path: string) => get(path) } }
})

function wrapper({ children }: { children: ReactNode }) {
  return <QueryClientProvider client={createTestQueryClient()}>{children}</QueryClientProvider>
}

beforeEach(() => {
  get.mockReset()
  useAppShellStore.setState({ currentTitleSlug: 'halo_infinite' })
})

describe('tacticalReliefSource', () => {
  const source = tacticalReliefSource('halo_infinite', 'JGtm', 'map/rtx 1')

  it('lit les données et l’image sur les routes de la carte, la carte encodée', () => {
    expect(source.dataPath).toBe('/players/JGtm/tactical/map%2Frtx%201/background.relief.json')
    expect(source.imagePath).toBe('/players/JGtm/tactical/map%2Frtx%201/background.png?variante=relief')
  })

  it('range les deux fichiers sous des clés de la CARTE : ni joueur, ni langue', () => {
    expect(source.dataKey).toEqual(['tactical-map-relief-data', 'halo_infinite', 'map/rtx 1'])
    expect(source.imageKey).toEqual(['tactical-map-relief-image', 'halo_infinite', 'map/rtx 1'])
    expect(JSON.stringify([source.dataKey, source.imageKey])).not.toContain('JGtm')
  })
})

describe('useTacticalMapOffers', () => {
  it('annonce le plan et le relief que le sidecar porte', async () => {
    get.mockResolvedValue({ calibration: {}, planImage: 'plan.webp', reliefImage: 'r.webp', reliefData: 'r.json' })
    const { result } = renderHook(() => useTacticalMapOffers('JGtm', 'streets'), { wrapper })
    await waitFor(() => expect(result.current.reliefOffered).toBe(true))
    expect(result.current.planImage).toBe('plan.webp')
  })

  it('un relief sans ses deux fichiers n’est pas offert', async () => {
    get.mockResolvedValue({ calibration: {}, reliefImage: 'r.webp' })
    const { result } = renderHook(() => useTacticalMapOffers('JGtm', 'streets'), { wrapper })
    await waitFor(() => expect(get).toHaveBeenCalled())
    expect(result.current.reliefOffered).toBe(false)
  })

  it('une carte sans fond figé (404) n’offre rien', async () => {
    get.mockRejectedValue(new Error('404'))
    const { result } = renderHook(() => useTacticalMapOffers('JGtm', 'streets'), { wrapper })
    await waitFor(() => expect(get).toHaveBeenCalled())
    expect(result.current).toEqual({ planImage: undefined, reliefOffered: false, vue3dOffered: false })
  })
})

describe('useTacticalBackgroundElement', () => {
  /** Une `Image` qui se charge, ou échoue, dès qu'on lui donne une adresse. */
  function imageQui(issue: 'ok' | 'echec') {
    class FausseImage {
      onload: (() => void) | null = null
      onerror: (() => void) | null = null
      set src(_url: string) {
        queueMicrotask(() => (issue === 'ok' ? this.onload?.() : this.onerror?.()))
      }
    }
    vi.stubGlobal('Image', FausseImage)
  }

  afterEach(() => vi.unstubAllGlobals())

  it('décodé : l’élément, sans échec', async () => {
    imageQui('ok')
    const { result } = renderHook(() => useTacticalBackgroundElement('streets', 'plan', 'blob:fond', true), { wrapper })
    await waitFor(() => expect(result.current.element).not.toBeNull())
    expect(result.current.failed).toBe(false)
  })

  it('le décodage échoue : « échec » est dit (le plan cesse d’attendre) et journalisé UNE fois, jamais avalé', async () => {
    imageQui('echec')
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const { result, rerender } = renderHook(() => useTacticalBackgroundElement('streets', 'plan', 'blob:fond', true), { wrapper })
    await waitFor(() => expect(result.current.failed).toBe(true))
    expect(result.current.element).toBeNull()
    rerender()
    rerender()
    expect(warn.mock.calls.filter(([m]) => String(m).includes('[relief-view] décodage du fond de base impossible'))).toHaveLength(1)
    warn.mockRestore()
  })

  it('non demandé (aucune coupe à moduler) : ni élément ni échec', () => {
    imageQui('echec')
    const { result } = renderHook(() => useTacticalBackgroundElement('streets', 'plan', 'blob:fond', false), { wrapper })
    expect(result.current).toEqual({ element: null, failed: false })
  })
})
