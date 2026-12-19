/**
 * Tests useSetAccountLocale — la langue d'un compte se range par POST /session/context ; l'écran la
 * prend au succès, et un échec n'arrête pas l'assistant.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement, type ReactNode } from 'react'

import { api } from '@/lib/api/client'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetAccountLocale } from './queries'

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const invalidate = vi.spyOn(client, 'invalidateQueries')
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client }, children)
  return { invalidate, wrapper }
}

describe('useSetAccountLocale', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    useAppShellStore.setState({ locale: 'fr' })
  })

  it('poste la langue sur le contexte de session, puis la prend à l’écran et relit les réponses localisées', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ locale: 'en' })
    const { invalidate, wrapper } = setup()
    const { result } = renderHook(() => useSetAccountLocale(), { wrapper })

    act(() => result.current.mutate('en'))

    await waitFor(() => expect(useAppShellStore.getState().locale).toBe('en'))
    expect(post).toHaveBeenCalledWith('/session/context', { locale: 'en' })
    expect(invalidate).toHaveBeenCalled()
  })

  it('garde la langue de l’écran et journalise quand le serveur refuse', async () => {
    vi.spyOn(api, 'post').mockRejectedValue(new Error('boom'))
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const { invalidate, wrapper } = setup()
    const { result } = renderHook(() => useSetAccountLocale(), { wrapper })

    act(() => result.current.mutate('en'))

    await waitFor(() => expect(warn).toHaveBeenCalled())
    expect(useAppShellStore.getState().locale).toBe('fr')
    expect(invalidate).not.toHaveBeenCalled()
  })
})
