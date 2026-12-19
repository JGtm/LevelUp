/**
 * useVue3dBackground.test.tsx — la production de l'image « Vue 3D » sur un faux serveur et une fausse scène : elle part
 * une fois par carte, au calage du fond posé, avec la coupe des sols du relief ; jamais hors du bureau, scène pas prête,
 * page pas au repos, relief en vol, ni quand le fond annonce déjà l'image ; un échec ne boucle pas ; après l'envoi, le
 * calage du fond est invalidé (relu par la page).
 */
import { Blob as NodeBlob } from 'node:buffer'

import { QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { SceneHandle, TopDownImageRequest } from '@jgtm/infinite-theater-3d-scene'

import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { createTestQueryClient } from '@/test/render-utils'
import { server } from '@/test/setup'

import { useVue3dBackground, type Vue3dBackgroundInput } from './useVue3dBackground'

const API = '/api/v1'
const SLUG = 'jg'
const CAL = { metersPerPixel: 0.027, originX: -29.283, originY: 21.81000305175781, widthPx: 2169, heightPx: 1582 }

let seq = 0
/** Une carte par test (un calage à elle) : la règle « une fois par carte » est tenue pour la session du module. */
function freshMap() {
  seq += 1
  return { match: `m${seq}`, calibration: { ...CAL, originX: CAL.originX + seq } }
}

interface Fake {
  puts: { url: URL; type: string; text: string }[]
  putStatus: number
}

function serve(match: string, over: Partial<Fake> = {}) {
  const fake: Fake = { puts: [], putStatus: 204, ...over }
  server.use(
    http.put(`${API}/players/${SLUG}/matches/${match}/replay/background.vue3d`, async ({ request }) => {
      const text = await request.text()
      fake.puts.push({ url: new URL(request.url), type: request.headers.get('content-type') ?? '', text })
      if (fake.putStatus === 204) return new HttpResponse(null, { status: 204 })
      return HttpResponse.json({ code: 'map_vue3d_stale_calibration', message: 'x' }, { status: fake.putStatus })
    }),
  )
  return fake
}

function Provider({ children }: { children: ReactNode }) {
  const client = clientRef.current
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>
}
const clientRef = { current: createTestQueryClient() }

function sceneWith(render: SceneHandle['renderTopDownImage'], ready = true) {
  const handle = { renderTopDownImage: render } as unknown as SceneHandle
  return { ready, handle: () => handle }
}

// Le `Blob` de jsdom n'est pas celui que le `fetch` de Node sait envoyer (il partirait en texte) : le test fabrique celui de Node.
const IMAGE: (req: TopDownImageRequest) => Promise<Blob> = () => Promise.resolve(new NodeBlob(['webp-bytes'], { type: 'image/webp' }) as unknown as Blob)

/** Le relief que `useReplayRelief` rend : les bornes des sols de sa commande d'étage, et s'il est réglé. */
function reliefOf(floors: { min: number; max: number } | null, settled: boolean): Vue3dBackgroundInput['relief'] {
  return { settled, floor: { state: floors ? { state: 'ready', ...floors } : { state: 'none' } } }
}

function props(match: string, calibration: typeof CAL, over: Partial<Vue3dBackgroundInput> = {}): Vue3dBackgroundInput {
  return {
    playerSlug: SLUG, matchId: match, scene: sceneWith(IMAGE), idle: true,
    background: { calibration, vue3dAvailable: false }, relief: reliefOf(null, true), ...over,
  }
}

function mount(input: Vue3dBackgroundInput) {
  return renderHook((p: Vue3dBackgroundInput) => useVue3dBackground(p), { wrapper: Provider, initialProps: input })
}

function offer(on: boolean) {
  act(() =>
    useAppShellStore.setState({
      capabilities: Object.assign(testCapabilities(desktopCapabilities()), { can_use_game_install: on }),
    }),
  )
}

const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

beforeEach(() => {
  clientRef.current = createTestQueryClient()
  offer(true)
})
afterEach(() => act(() => useAppShellStore.setState({ capabilities: null })))

describe('useVue3dBackground', () => {
  it('rend l’image au calage du fond, avec la coupe des sols, l’envoie avec ce calage, puis invalide le calage du fond', async () => {
    const { match, calibration } = freshMap()
    const fake = serve(match)
    const render = vi.fn(IMAGE)
    const invalidate = vi.spyOn(clientRef.current, 'invalidateQueries')
    mount(props(match, calibration, { scene: sceneWith(render), relief: reliefOf({ min: 0.4, max: 4.72 }, true) }))

    await waitFor(() => expect(fake.puts).toHaveLength(1))
    const req = render.mock.calls[0][0]
    expect(req).toMatchObject({ widthPx: 2169, heightPx: 1582, format: 'webp', zRange: { min: 0.4, max: 4.72 } })
    expect(req.worldBounds.minX).toBe(calibration.originX)
    expect(req.worldBounds.maxY).toBe(calibration.originY)
    const sent = fake.puts[0]
    expect(sent.type).toBe('image/webp')
    expect(sent.text).toBe('webp-bytes')
    expect(Object.fromEntries(sent.url.searchParams)).toEqual({
      meters_per_pixel: '0.027', origin_x: String(calibration.originX), origin_y: '21.81000305175781', width_px: '2169', height_px: '1582',
    })
    await waitFor(() =>
      expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.matchReplayBackgrounds(SLUG, useAppShellStore.getState().currentTitleSlug) }),
    )
  })

  it('l’image produite périme aussi les fonds de la Tactique : calage invalidé, images et éléments satellite retirés', async () => {
    const { match, calibration } = freshMap()
    const fake = serve(match)
    const titleSlug = useAppShellStore.getState().currentTitleSlug
    const client = clientRef.current
    // Le client de test jette tout ce qu'aucune vue n'observe : ces entrées doivent survivre jusqu'à l'envoi.
    client.setQueryDefaults(queryKeys.tacticalMapBackgrounds(titleSlug), { gcTime: Infinity })
    client.setQueryDefaults(queryKeys.tacticalMapBackgroundElements(titleSlug), { gcTime: Infinity })
    client.setQueryData(queryKeys.tacticalMapBackground(titleSlug, 'streets', 'vue3d'), 'ancienne-url')
    client.setQueryData(queryKeys.tacticalMapBackground(titleSlug, 'streets', 'plan'), 'url-plan')
    client.setQueryData(queryKeys.tacticalMapBackgroundElement(titleSlug, 'streets', 'vue3d'), 'ancien-element')
    const invalidate = vi.spyOn(client, 'invalidateQueries')
    mount(props(match, calibration, { scene: sceneWith(vi.fn(IMAGE)), relief: reliefOf({ min: 0.4, max: 4.72 }, true) }))

    await waitFor(() => expect(fake.puts).toHaveLength(1))
    await waitFor(() =>
      expect(invalidate).toHaveBeenCalledWith({ queryKey: queryKeys.tacticalMapBackgroundFrames(titleSlug) }),
    )
    expect(client.getQueryData(queryKeys.tacticalMapBackground(titleSlug, 'streets', 'vue3d'))).toBeUndefined()
    expect(client.getQueryData(queryKeys.tacticalMapBackgroundElement(titleSlug, 'streets', 'vue3d'))).toBeUndefined()
    expect(client.getQueryData(queryKeys.tacticalMapBackground(titleSlug, 'streets', 'plan'))).toBe('url-plan')
  })

  it('une seule fois par carte : un second montage sur la même carte ne rend rien', async () => {
    const { match, calibration } = freshMap()
    const fake = serve(match)
    const render = vi.fn(IMAGE)
    const first = mount(props(match, calibration, { scene: sceneWith(render) }))
    await waitFor(() => expect(fake.puts).toHaveLength(1))
    first.unmount()

    // Le fond ne dit toujours pas l'image : seule la règle « une fois » retient la production.
    mount(props(match, calibration, { scene: sceneWith(render) }))
    await pause(600)
    expect(render).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['hors du bureau', { capable: false, ready: true, idle: true, settled: true }],
    ['scène pas prête', { capable: true, ready: false, idle: true, settled: true }],
    ['page pas au repos', { capable: true, ready: true, idle: false, settled: true }],
    ['relief du fond encore en vol', { capable: true, ready: true, idle: true, settled: false }],
  ])('ne rend rien : %s', async (_nom, c) => {
    const { match, calibration } = freshMap()
    offer(c.capable)
    const fake = serve(match)
    const render = vi.fn(IMAGE)
    mount(props(match, calibration, { scene: sceneWith(render, c.ready), idle: c.idle, relief: reliefOf(null, c.settled) }))
    await pause(600)
    expect(render).not.toHaveBeenCalled()
    expect(fake.puts).toHaveLength(0)
  })

  it('rend une fois la page revenue au repos', async () => {
    const { match, calibration } = freshMap()
    const fake = serve(match)
    const render = vi.fn(IMAGE)
    const view = mount(props(match, calibration, { scene: sceneWith(render), idle: false }))
    await pause(400)
    expect(render).not.toHaveBeenCalled()
    view.rerender(props(match, calibration, { scene: sceneWith(render), idle: true }))
    await waitFor(() => expect(fake.puts).toHaveLength(1))
  })

  it('ne rend rien quand le fond annonce déjà l’image', async () => {
    const { match, calibration } = freshMap()
    const render = vi.fn(IMAGE)
    mount(props(match, calibration, { scene: sceneWith(render), background: { calibration, vue3dAvailable: true } }))
    await pause(600)
    expect(render).not.toHaveBeenCalled()
  })

  it('un nouveau rendu de la page ne recommence pas l’attente', async () => {
    const { match, calibration } = freshMap()
    const fake = serve(match)
    const render = vi.fn(IMAGE)
    const view = mount(props(match, calibration, { scene: sceneWith(render) }))
    view.rerender(props(match, calibration, { scene: sceneWith(render) }))
    view.rerender(props(match, calibration, { scene: sceneWith(render) }))
    await waitFor(() => expect(fake.puts).toHaveLength(1))
    expect(render).toHaveBeenCalledTimes(1)
  })

  it('un envoi refusé (calage périmé) se journalise et ne rejoue pas', async () => {
    const { match, calibration } = freshMap()
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const fake = serve(match, { putStatus: 409 })
    const render = vi.fn(IMAGE)
    const view = mount(props(match, calibration, { scene: sceneWith(render) }))
    await waitFor(() => expect(warn).toHaveBeenCalled())
    view.rerender(props(match, calibration, { scene: sceneWith(render) }))
    await pause(600)
    expect(render).toHaveBeenCalledTimes(1)
    expect(fake.puts).toHaveLength(1)
    warn.mockRestore()
  })

  it('un rendu de la scène qui échoue se journalise et n’envoie rien', async () => {
    const { match, calibration } = freshMap()
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const fake = serve(match)
    mount(props(match, calibration, { scene: sceneWith(() => Promise.reject(new Error('boom'))) }))
    await waitFor(() => expect(warn).toHaveBeenCalled())
    expect(fake.puts).toHaveLength(0)
    warn.mockRestore()
  })
})
