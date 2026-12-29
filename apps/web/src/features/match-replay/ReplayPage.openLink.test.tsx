/**
 * Tests — L'OUVERTURE DU REJEU PAR LE LIEN D'UN TEMPS FORT (`?t=&clock=moment&follow=&view=3d`) ne boucle pas.
 *
 * Constat : un clic sur « Rejeu » d'un moment a figé l'application plus d'une minute. Ces tests montent la vraie page avec
 * les paramètres du lien, dans chacun des états où elle peut se trouver (vue 2D ou 3D, scène prête ou pas, joueur suivi
 * au roster ou non, rejeu 3D non offert), puis comptent les rendus de l'arbre sur une fenêtre de temps une fois la page
 * posée : un arbre qui se rend sans cesse (effet qui écrit un état neuf à chaque passage) les ferait croître sans borne.
 * La boucle d'animation est arrêtée par le banc : aucun rendu ne vient de la lecture, seulement de ce que la page
 * s'écrit à elle-même. La scène 3D est simulée : on compte aussi ses mises à jour.
 */
import { Profiler } from 'react'
import { act, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { testCapabilities } from '@/test/capabilities'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'

import { setDimensionOpening } from './settings/dimensionOpening'
import { MATCH_CONTEXT, REPLAY_API, serveDoc, serveHighlights, smallDoc, stubReplayPage, unstubReplayPage } from './test/replayPageHarness'
import { ROUTE } from './test/replayPageRouter'
import { ReplayPage } from './ReplayPage'

vi.mock('@tanstack/react-router', async (importOriginal) =>
  (await import('./test/replayPageRouter')).routerMock(await importOriginal<typeof import('@tanstack/react-router')>()),
)

const sceneUpdate = vi.fn()
const sceneUnmount = vi.fn()
const mountScene = vi.fn((...args: unknown[]) => ({ args, update: sceneUpdate, unmount: sceneUnmount, exportSource: () => null }))
const releaseSceneSession = vi.fn()
vi.mock('@jgtm/infinite-theater-3d-scene', () => ({ mountScene: (...a: unknown[]) => mountScene(...a), releaseSceneSession: () => releaseSceneSession() }))
vi.mock('./scene3d/scene3dLayer.css', () => ({}))

const DOC = smallDoc()
const ROSTER = DOC.roster ?? []
const XUID = ROSTER[0].xuid
const PAS_MS = DOC.frameIntervalMs ?? 100

function moment(xuid: string) {
  return {
    id: 'm1', rank: 1, kind: 'series', kind_label: 'Série', score: 3, xuid, gamertag: 'Joueur',
    start_replay_ms: 100 * PAS_MS, end_replay_ms: 180 * PAS_MS, start_match_ms: 100 * PAS_MS,
  }
}

const quality = (state: string) => ({ state, position: 0, progress: state === 'ready' ? 1 : 0, waiting_for_game: false, waiting_for_download: false, retryable: false, message: '' })

/** Sert l'état de préparation 3D du match (les deux qualités) et son document. */
function serve3d(standard: string): void {
  server.use(
    http.get(`${REPLAY_API}/3d/state`, () => HttpResponse.json({ standard: quality(standard), high: quality('absent') })),
    http.get(`${REPLAY_API}/3d/document`, () => HttpResponse.json({ frameIntervalMs: PAS_MS, shots: [] })),
    http.post(`${REPLAY_API}/3d/prepare`, () => HttpResponse.json({ standard: quality('queued'), high: quality('absent') })),
  )
}

const pause = (ms: number) => act(async () => { await new Promise((r) => setTimeout(r, ms)) })

/** Monte la page dans un profileur et rend le compteur de rendus de l'arbre. */
async function mountCounting() {
  const commits = { n: 0 }
  serveDoc(DOC)
  server.use(http.get(`${REPLAY_API}/context`, () => HttpResponse.json(MATCH_CONTEXT)))
  const view = renderWithProviders(
    <Profiler id="page" onRender={() => { commits.n += 1 }}>
      <ReplayPage />
    </Profiler>,
  )
  await waitFor(() => expect(view.container.querySelector('canvas')).not.toBeNull())
  return { view, commits }
}

/** Laisse la page se poser, puis vérifie qu'elle ne se rend plus d'elle-même : aucun rendu neuf sur la fenêtre. */
async function expectSettles(commits: { n: number }, scene = false): Promise<void> {
  await pause(300)
  await pause(300)
  const before = commits.n
  const updates = sceneUpdate.mock.calls.length
  for (let i = 0; i < 10; i += 1) await pause(30)
  expect(commits.n - before, `rendus pendant 300 ms de repos (${before} avant)`).toBeLessThanOrEqual(2)
  if (scene) expect(sceneUpdate.mock.calls.length - updates, 'mises à jour de la scène pendant le repos').toBe(0)
}

beforeEach(() => {
  stubReplayPage()
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(
    () => ({ width: 1000, height: 600, top: 0, left: 0, right: 1000, bottom: 600, x: 0, y: 0, toJSON: () => ({}) }),
  )
  mountScene.mockClear()
  sceneUpdate.mockClear()
  sceneUnmount.mockClear()
  releaseSceneSession.mockClear()
  window.localStorage.clear()
  serveHighlights([moment(XUID)])
  act(() => useAppShellStore.setState({ capabilities: testCapabilities({ can_generate_replays: false, can_view_replay_3d: true }) }))
})

afterEach(() => {
  act(() => setDimensionOpening(null))
  unstubReplayPage()
})

function link(over: Record<string, string> = {}): void {
  ROUTE.search = { t: String(100 * PAS_MS), clock: 'moment', follow: XUID, view: '3d', ...over }
}

describe('ReplayPage : le lien d’un temps fort ne boucle pas', () => {
  it('3D, scène prête, joueur suivi au roster : la scène se monte une fois et la page se pose', async () => {
    serve3d('ready')
    link()
    const { commits } = await mountCounting()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    await expectSettles(commits, true)
    expect(mountScene).toHaveBeenCalledTimes(1)
    expect(sceneUnmount).not.toHaveBeenCalled()
  })

  it('3D, scène prête : quitter la page démonte la scène et garde sa session (la libération attend le délai du gardien)', async () => {
    serve3d('ready')
    link()
    const { view } = await mountCounting()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    expect(releaseSceneSession).not.toHaveBeenCalled()
    view.unmount()
    expect(sceneUnmount).toHaveBeenCalledTimes(1)
    expect(releaseSceneSession).not.toHaveBeenCalled()
  })

  it('3D demandée, rejeu 3D du match pas prêt (absent) : le bandeau s’affiche, la page se pose', async () => {
    serve3d('absent')
    link()
    const { commits } = await mountCounting()
    await expectSettles(commits)
    expect(mountScene).not.toHaveBeenCalled()
  })

  it('3D demandée, préparation en file : relecture espacée, la page se pose', async () => {
    serve3d('queued')
    link()
    const { commits } = await mountCounting()
    await expectSettles(commits)
    expect(mountScene).not.toHaveBeenCalled()
  })

  it('3D demandée, scène construite dans un ancien format : une seule demande de génération, la page se pose', async () => {
    serve3d('outdated')
    let prepares = 0
    server.use(http.post(`${REPLAY_API}/3d/prepare`, () => {
      prepares += 1
      return HttpResponse.json({ standard: quality('outdated'), high: quality('absent') })
    }))
    link()
    const { commits } = await mountCounting()
    await expectSettles(commits)
    expect(prepares).toBeLessThanOrEqual(1)
  })

  it('3D demandée, joueur du moment absent du roster : il n’est pas suivi, la page se pose', async () => {
    serve3d('ready')
    link({ follow: 'xuid(inconnu)' })
    const { commits } = await mountCounting()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    await expectSettles(commits, true)
  })

  it('3D demandée, joueur suivi d’une autre équipe que le joueur de la page : la page se pose', async () => {
    serve3d('ready')
    const other = ROSTER[ROSTER.length - 1].xuid
    link({ follow: other })
    const { commits } = await mountCounting()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    await expectSettles(commits, true)
  })

  it('3D demandée mais non offerte par le serveur : le lien ouvre la 2D, la page se pose', async () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities({ can_generate_replays: false, can_view_replay_3d: false }) }))
    link()
    const { commits } = await mountCounting()
    await expectSettles(commits)
    expect(mountScene).not.toHaveBeenCalled()
  })

  it('vue 2D (`view=2d`) avec le lien du moment : la page se pose', async () => {
    serve3d('ready')
    link({ view: '2d' })
    const { commits } = await mountCounting()
    await expectSettles(commits)
    expect(mountScene).not.toHaveBeenCalled()
  })

  it('sans `view` : la page se pose', async () => {
    ROUTE.search = { t: String(100 * PAS_MS), clock: 'moment', follow: XUID }
    const { commits } = await mountCounting()
    await expectSettles(commits)
  })
})

describe('ReplayPage : le lien d’un temps fort, en lecture', () => {
  /** Une boucle d'animation réelle (60 Hz) : la lecture publie son image toutes les 150 ms, comme à l'écran. */
  function runAnimationLoop(): void {
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => setTimeout(() => cb(performance.now()), 16) as unknown as number)
    vi.stubGlobal('cancelAnimationFrame', (id: number) => clearTimeout(id))
  }

  it('3D, scène prête : la lecture ne rend la page que de loin en loin et la scène ne reçoit aucun hôte neuf', async () => {
    serve3d('ready')
    link()
    runAnimationLoop()
    const { view, commits } = await mountCounting()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    await pause(300)
    const playButton = view.container.ownerDocument.querySelector('button[aria-label="Lecture"]') as HTMLButtonElement | null
    expect(playButton, 'le bouton « Lecture » de la barre').not.toBeNull()
    const before = commits.n
    const updates = sceneUpdate.mock.calls.length
    act(() => playButton?.click())
    for (let i = 0; i < 30; i += 1) await pause(50) // 1,5 s de lecture
    // 1,5 s à une publication toutes les 150 ms : une dizaine de rendus, jamais un par image (90 à 60 Hz).
    expect(commits.n - before, 'rendus pendant 1,5 s de lecture').toBeGreaterThan(2) // la lecture tourne
    expect(commits.n - before, 'rendus pendant 1,5 s de lecture').toBeLessThanOrEqual(30)
    expect(sceneUpdate.mock.calls.length - updates, 'hôtes neufs remis à la scène pendant la lecture').toBeLessThanOrEqual(2)
    expect(mountScene).toHaveBeenCalledTimes(1)
  })
})
