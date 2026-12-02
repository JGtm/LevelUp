/**
 * Tests useReplay3DUpdate — après l'écriture du réglage « Rejeu 3D », le bootstrap est relu.
 *
 * Le serveur ouvre ou ferme la scène 3D pendant le PATCH, et la capacité `can_view_replay_3d` du bootstrap en
 * dépend : sans relecture, le commutateur 2D / 3D, le repère et le filtre des listes restent absents jusqu'au
 * redémarrage de l'application.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement, type ReactNode } from 'react'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { testCapabilities, desktopCapabilities } from '@/test/capabilities'

import { useReplay3DUpdate } from './replay3dQueries'

const patchMock = vi.fn()

vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, patch: (...args: unknown[]) => patchMock(...args) } }
})

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useNavigate: () => vi.fn() }
})

describe('useReplay3DUpdate', () => {
  beforeEach(() => {
    patchMock.mockReset()
    patchMock.mockResolvedValue({})
    useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(desktopCapabilities()) })
  })

  it('relit le bootstrap et l état du réglage une fois le réglage enregistré', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
    const invalidate = vi.spyOn(client, 'invalidateQueries')
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client }, children)
    const { result } = renderHook(() => useReplay3DUpdate(), { wrapper })

    act(() => {
      result.current.mutate({ etat: 'actif' })
    })

    await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.bootstrap }))
    expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.replay3d })
    expect(patchMock).toHaveBeenCalledWith('/settings', { replay_3d: { etat: 'actif' } })
  })
})
