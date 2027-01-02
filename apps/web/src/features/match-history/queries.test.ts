/**
 * queries.test.ts — mutation d'exclusion d'un match.
 *
 * Un match exclu sort de toutes les statistiques du joueur : la mutation périme chaque page rangée sous son
 * slug, sans toucher aux données de film (rejeu) ni aux pages d'un autre joueur.
 */
import { describe, expect, it, vi, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider, type QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { createElement } from 'react'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useSetMatchExclusion } from './queries'

const refresh = vi.hoisted(() => vi.fn())
vi.mock('@/lib/query/scoreRecompute', () => ({ refreshAfterScoreRecompute: refresh }))

function makeClient() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 }, mutations: { retry: false } },
  })
}

function wrapperFor(client: QueryClient) {
  return ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client, children })
}

afterEach(() => {
  vi.restoreAllMocks()
  refresh.mockReset()
})

describe('useSetMatchExclusion', () => {
  it('envoie PATCH avec le drapeau excluded', async () => {
    const patch = vi.spyOn(api, 'patch').mockResolvedValue(undefined)
    const { result } = renderHook(() => useSetMatchExclusion('JGtm'), {
      wrapper: wrapperFor(makeClient()),
    })
    result.current.mutate({ matchId: 'm1', excluded: true })

    await waitFor(() => expect(result.current.isSuccess).toBe(true), { timeout: 2000 })
    expect(patch).toHaveBeenCalledWith('/players/JGtm/matches/m1/exclusion', { excluded: true })
    expect(refresh).toHaveBeenCalledExactlyOnceWith(expect.any(QueryClient), 'JGtm')
  })

  it('périme toutes les pages de statistiques du joueur, et elles seules', async () => {
    vi.spyOn(api, 'patch').mockResolvedValue(undefined)
    const client = makeClient()
    const T = 'halo_infinite'
    const pagesDuJoueur = (p: string): Record<string, QueryKey> => ({
      historique: [...queryKeys.matchHistoryAll(p), T],
      carrière: [...queryKeys.careerAll(p), T],
      accueil: [...queryKeys.homeAll(p), T],
      synthèse: queryKeys.synthesis(p, T, 'h', 'fr'),
      séries: queryKeys.timeseries(p, T, 'h', 'fr'),
      engagement: queryKeys.engagementTimeseries(p, T, 'h', 50, 'fr'),
      tactique: queryKeys.tacticalMaps(p, T, 'h', 'fr'),
      profil: queryKeys.ascensionProfile(p, T, '90d', 'all', 'fr'),
      coach: [...queryKeys.coachAll(p), T],
    })
    const conservées: Record<string, QueryKey> = {
      rejeu: queryKeys.matchReplay('JGtm', T, 'm1'),
      positions: queryKeys.matchPositions('JGtm', T, 'm1'),
      'synthèse d un autre joueur': queryKeys.synthesis('Ami', T, 'h', 'fr'),
    }
    const périmées = pagesDuJoueur('JGtm')
    for (const key of [...Object.values(périmées), ...Object.values(conservées)]) {
      client.setQueryDefaults(key, { gcTime: Infinity })
      client.setQueryData(key, {})
    }

    const { result } = renderHook(() => useSetMatchExclusion('JGtm'), {
      wrapper: wrapperFor(client),
    })
    result.current.mutate({ matchId: 'm1', excluded: true })

    await waitFor(() => expect(result.current.isSuccess).toBe(true), { timeout: 2000 })
    for (const [nom, key] of Object.entries(périmées)) {
      expect(client.getQueryState(key)?.isInvalidated, nom).toBe(true)
    }
    for (const [nom, key] of Object.entries(conservées)) {
      expect(client.getQueryState(key)?.isInvalidated, nom).toBe(false)
    }
  })

  it("n'invalide rien quand le serveur refuse l'exclusion", async () => {
    vi.spyOn(api, 'patch').mockRejectedValue({ status: 422, code: 'ranked_not_excludable' })
    const client = makeClient()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    const { result } = renderHook(() => useSetMatchExclusion('JGtm'), {
      wrapper: wrapperFor(client),
    })
    result.current.mutate({ matchId: 'm1', excluded: true })

    await waitFor(() => expect(result.current.isError).toBe(true), { timeout: 2000 })
    expect(invalidate).not.toHaveBeenCalled()
    expect(refresh).not.toHaveBeenCalled()
  })

  it.each([
    ['erreur du serveur', { status: 500, code: 'internal' }],
    ['connexion coupée', new TypeError('Failed to fetch')],
  ])('relit les pages quand la réponse est perdue, l état ayant pu être enregistré : %s', async (_nom, error) => {
    vi.spyOn(api, 'patch').mockRejectedValue(error)
    const client = makeClient()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    const { result } = renderHook(() => useSetMatchExclusion('JGtm'), {
      wrapper: wrapperFor(client),
    })
    result.current.mutate({ matchId: 'm1', excluded: true })

    await waitFor(() => expect(result.current.isError).toBe(true), { timeout: 2000 })
    expect(invalidate).toHaveBeenCalledOnce()
  })
})
