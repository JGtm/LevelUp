/**
 * useReplay3dPreparation.test.tsx — la préparation 3D d'un match, sur un faux serveur : rien ne part tant que la 3D
 * n'est pas voulue ; l'état se relit pendant l'attente ; la scène attend son document ; générer, annuler et « Libérer
 * l'espace » parlent aux bonnes routes ; un ancien format se refait une fois.
 */
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query'
import { renderHook, waitFor, act } from '@testing-library/react'
import { delay, http, HttpResponse } from 'msw'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'

import { createTestQueryClient } from '@/test/render-utils'
import { server } from '@/test/setup'

import type { Replay3DMatchState, Replay3DQualityState } from './replay3dQueries'
import { useReplay3dPreparation } from './useReplay3dPreparation'

const API = '/api/v1'
const MATCH = '11111111-2222-4333-8444-555555555555'
const PATH = `${API}/players/jg/matches/${MATCH}/replay/3d`

const q = (over: Partial<Replay3DQualityState> = {}): Replay3DQualityState => ({
  state: 'absent', position: 0, progress: 0, waiting_for_game: false, waiting_for_download: false, retryable: false, message: '', ...over,
})
const state = (standard: Partial<Replay3DQualityState>, high: Partial<Replay3DQualityState> = {}): Replay3DMatchState => ({
  standard: q(standard), high: q(high),
})

function Provider({ children }: { children: ReactNode }) {
  return <QueryClientProvider client={createTestQueryClient()}>{children}</QueryClientProvider>
}

/** Un faux serveur de la préparation 3D : l'état courant, les commandes reçues, un document minimal. */
function serve(initial: Replay3DMatchState) {
  const fake = { state: initial, requests: [] as string[], bodies: [] as unknown[], purges: 0, purgeSatisfied: true }
  server.use(
    http.get(`${PATH}/state`, () => {
      fake.requests.push('state')
      return HttpResponse.json(fake.state)
    }),
    http.post(`${PATH}/prepare`, async ({ request }) => {
      const body = (await request.json()) as { quality: 'standard' | 'high' }
      fake.requests.push('prepare')
      fake.bodies.push(body)
      fake.state = { ...fake.state, [body.quality]: q({ state: 'queued', position: 1 }) }
      return HttpResponse.json(fake.state)
    }),
    http.post(`${PATH}/cancel`, async ({ request }) => {
      const body = (await request.json()) as { quality: 'standard' | 'high' }
      fake.requests.push('cancel')
      fake.state = { ...fake.state, [body.quality]: q() }
      return HttpResponse.json(fake.state)
    }),
    http.get(`${PATH}/document`, () => {
      fake.requests.push('document')
      return HttpResponse.json({ matchId: MATCH, tracks: [], roster: [] })
    }),
    http.post(`${API}/desktop/replay-3d/purge`, () => {
      fake.purges += 1
      return HttpResponse.json({ freed_bytes: 1, removed_maps: 1, satisfied: fake.purgeSatisfied, message: 'Rien de plus à libérer.' })
    }),
  )
  return fake
}

const mount = (want3d: boolean) => renderHook(() => useReplay3dPreparation('jg', MATCH, want3d), { wrapper: Provider })

describe('useReplay3dPreparation', () => {
  it('3D non voulue : aucune requête, la vue attend', async () => {
    const fake = serve(state({ state: 'ready' }))
    const { result } = mount(false)
    await new Promise((r) => setTimeout(r, 50))
    expect(fake.requests).toEqual([])
    expect(result.current.view).toEqual({ kind: 'band', band: { kind: 'loading' } })
  })

  it('jamais généré : le bandeau « absent » ; générer demande le standard et prend l’état rendu', async () => {
    const fake = serve(state({ state: 'absent' }))
    const { result } = mount(true)
    await waitFor(() => expect(result.current.view).toEqual({ kind: 'band', band: { kind: 'absent' } }))
    act(() => result.current.commands.prepare('standard'))
    await waitFor(() => expect(result.current.view).toEqual({ kind: 'band', band: { kind: 'queued', waiting: false, position: 1 } }))
    expect(fake.bodies).toEqual([{ quality: 'standard' }])
  })

  it('prêt : le document se charge, puis la scène et la barre de la haute définition', async () => {
    const fake = serve(state({ state: 'ready' }))
    const { result } = mount(true)
    await waitFor(() => expect(result.current.document).toBeDefined())
    expect(result.current.view.kind).toBe('scene')
    expect(result.current.documentPending).toBe(false)
    expect(result.current.high).toEqual({ kind: 'offer' })
    expect(fake.requests).toContain('document')
  })

  it('annuler la haute définition retire sa demande', async () => {
    serve(state({ state: 'ready' }, { state: 'queued', position: 2 }))
    const { result } = mount(true)
    await waitFor(() => expect(result.current.high).toEqual({ kind: 'queued', position: 2 }))
    act(() => result.current.commands.cancel('high'))
    await waitFor(() => expect(result.current.high).toEqual({ kind: 'offer' }))
  })

  it('un ancien format se refait une seule fois à l’ouverture', async () => {
    const fake = serve(state({ state: 'outdated' }))
    const { result } = mount(true)
    await waitFor(() => expect(fake.bodies).toEqual([{ quality: 'standard' }]))
    await waitFor(() => expect(result.current.view.kind).toBe('band'))
    expect(fake.bodies).toHaveLength(1)
  })

  it('« Libérer l’espace » purge puis redemande la génération standard', async () => {
    const fake = serve(state({ state: 'no_space', message: 'Il manque 5 octets.' }))
    const { result } = mount(true)
    await waitFor(() => expect(result.current.view).toMatchObject({ band: { kind: 'no_space' } }))
    act(() => result.current.commands.freeSpace())
    await waitFor(() => expect(fake.purges).toBe(1))
    await waitFor(() => expect(fake.bodies).toEqual([{ quality: 'standard' }]))
  })

  it('« Libérer l’espace » qui ne rend pas la place : le texte du serveur est remis, rien n’est redemandé', async () => {
    const fake = serve(state({ state: 'no_space', message: 'Il manque 5 octets.' }))
    fake.purgeSatisfied = false
    const { result } = mount(true)
    await waitFor(() => expect(result.current.view).toMatchObject({ band: { kind: 'no_space' } }))
    const onResult = vi.fn()
    act(() => result.current.commands.freeSpace(onResult))
    await waitFor(() => expect(onResult).toHaveBeenCalledWith(expect.objectContaining({ satisfied: false, message: 'Rien de plus à libérer.' })))
    expect(fake.purges).toBe(1)
    expect(fake.bodies).toEqual([])
  })

  it('un état illisible (scène fermée) : « indisponible », pas un chargement sans fin', async () => {
    server.use(http.get(`${PATH}/state`, () => HttpResponse.json({ code: 'replay_3d_unavailable_scene', message: 'x' }, { status: 503 })))
    const { result } = mount(true)
    await waitFor(() => expect(result.current.view).toEqual({ kind: 'band', band: { kind: 'unavailable' } }))
  })

  describe('la scène n’attend pas le document', () => {
    const OTHER = '99999999-2222-4333-8444-555555555555'
    const OTHER_PATH = `${API}/players/jg/matches/${OTHER}/replay/3d`

    it('état prêt, document encore en route : la vue est la scène, le document manque et se dit en attente', async () => {
      serve(state({ state: 'ready' }))
      server.use(http.get(`${PATH}/document`, async () => {
        await delay('infinite')
        return HttpResponse.json({})
      }))
      const { result } = mount(true)
      await waitFor(() => expect(result.current.view).toEqual({ kind: 'scene', quality: 'standard' }))
      expect(result.current.document).toBeUndefined()
      expect(result.current.documentPending).toBe(true)
    })

    it('document illisible : le bandeau d’erreur du document', async () => {
      serve(state({ state: 'ready' }))
      server.use(http.get(`${PATH}/document`, () => new HttpResponse(null, { status: 500 })))
      const { result } = mount(true)
      await waitFor(() => expect(result.current.view).toEqual({ kind: 'band', band: { kind: 'documentError' } }), { timeout: 5000 })
      expect(result.current.documentPending).toBe(false)
    })

    it('changement de match : le document du premier n’est jamais rendu pour le second', async () => {
      serve(state({ state: 'ready' }))
      server.use(
        http.get(`${OTHER_PATH}/state`, () => HttpResponse.json(state({ state: 'ready' }))),
        http.get(`${OTHER_PATH}/document`, async () => {
          await delay('infinite')
          return HttpResponse.json({})
        }),
      )
      const client: QueryClient = createTestQueryClient()
      const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
      const { result, rerender } = renderHook(({ id }: { id: string }) => useReplay3dPreparation('jg', id, true), { wrapper, initialProps: { id: MATCH } })
      await waitFor(() => expect(result.current.document).toBeDefined())
      rerender({ id: OTHER })
      expect(result.current.document).toBeUndefined()
      await waitFor(() => expect(result.current.view.kind).toBe('scene'))
      expect(result.current.document).toBeUndefined()
      expect(result.current.documentPending).toBe(true)
    })
  })
})
