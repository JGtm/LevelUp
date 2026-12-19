/**
 * jobs.ts — la route et le corps de chaque commande des tâches, la désignation d'une ligne, et la réponse du serveur
 * rangée dans l'état d'ensemble.
 */
import { act, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement, type ReactNode } from 'react'
import { describe, expect, it } from 'vitest'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { serveReplay3D } from '@/test/replay3d'

import { jobRefOf, jobRequestOf, useReplay3DJobCommand, type Replay3DJobRef } from './jobs'

const ref: Replay3DJobRef = { title_slug: 'halo_infinite', match_id: 'm1', quality: 'high' }

describe('jobRequestOf', () => {
  it('passer devant et annuler envoient la désignation de la demande', () => {
    expect(jobRequestOf({ kind: 'promote', job: ref })).toEqual({ path: '/desktop/replay-3d/jobs/promote', body: ref })
    expect(jobRequestOf({ kind: 'cancel', job: ref })).toEqual({ path: '/desktop/replay-3d/jobs/cancel', body: ref })
  })

  it('réessayer une demande l’envoie, sans demande relance tous les échecs', () => {
    expect(jobRequestOf({ kind: 'retry', job: ref })).toEqual({ path: '/desktop/replay-3d/jobs/retry', body: { job: ref } })
    expect(jobRequestOf({ kind: 'retry' })).toEqual({ path: '/desktop/replay-3d/jobs/retry', body: {} })
  })

  it('effacer la liste des échecs n’envoie aucun corps', () => {
    expect(jobRequestOf({ kind: 'clear' })).toEqual({ path: '/desktop/replay-3d/jobs/clear-failures', body: undefined })
  })
})

describe('jobRefOf', () => {
  it('désigne la demande par son titre, son match et sa qualité', () => {
    const match = { title_slug: 'halo_infinite', match_id: 'm1', xuid: '1', map_name: '', mode_name: '' }
    expect(jobRefOf(match, 'high')).toEqual(ref)
  })
})

describe('useReplay3DJobCommand', () => {
  it('range l’état d’ensemble rendu par le serveur dans la requête de l’état d’ensemble', async () => {
    const fake = serveReplay3D({ desktop: { queue_length: 4 } })
    useAppShellStore.setState({ locale: 'fr' })
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: qc }, children)
    const { result } = renderHook(() => useReplay3DJobCommand(), { wrapper })

    act(() => result.current.mutate({ kind: 'promote', job: ref }))

    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(fake.jobCommands).toEqual([{ route: 'promote', body: ref }])
    expect(qc.getQueryData<{ queue_length: number }>(queryKeys.replay3dDesktop('fr'))?.queue_length).toBe(4)
  })
})
