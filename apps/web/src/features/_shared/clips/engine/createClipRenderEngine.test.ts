/**
 * Le moteur de rendu de bout en bout, sans navigateur : une horloge, un serveur et une surface inventés, avancés pas à
 * pas. Ce que ces tests cadenassent : le déroulé d'un rendu réussi (tâche, avancement, fichier, relecture des listes), un
 * seul rendu à la fois, aucune tâche prise pendant un export, la prise perdue qui abandonne, l'échec de la page déclaré au
 * serveur avec la surface fermée, et le moteur arrêté qui ne répond plus à rien.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { task } from '../clips.testutil'
import type { ClipEngineApi } from './clipEngineApi'
import { createClipRenderEngine } from './createClipRenderEngine'
import { PROGRESS_EVERY_MS, TICK_MS, type SurfaceSnapshot } from './clipRenderMachine'
import type { ClipRenderSurface } from './clipRenderSurface'

const T = task()

interface Rig {
  clock: { now: number }
  api: { [K in keyof ClipEngineApi]: ReturnType<typeof vi.fn> }
  surface: { open: ReturnType<typeof vi.fn>; snapshot: ReturnType<typeof vi.fn>; close: ReturnType<typeof vi.fn> }
  exportActive: { value: boolean }
  refresh: ReturnType<typeof vi.fn>
  engine: ReturnType<typeof createClipRenderEngine>
  /** Avance l'horloge d'un pas et fait un tour de boucle, puis laisse les réponses simulées arriver. */
  step: (ms?: number) => Promise<void>
  show: (snapshot: SurfaceSnapshot) => void
}

function rig(): Rig {
  const clock = { now: 1_000 }
  const api = {
    next: vi.fn().mockResolvedValue({ task: T, message: '', retry_after_s: 0 }),
    progress: vi.fn().mockResolvedValue({ abort: false }),
    upload: vi.fn().mockResolvedValue(undefined),
    fail: vi.fn().mockResolvedValue(undefined),
  }
  let shown: SurfaceSnapshot = { kind: 'loading' }
  const surface = { open: vi.fn(), snapshot: vi.fn(() => shown), close: vi.fn() } satisfies ClipRenderSurface
  const exportActive = { value: false }
  const refresh = vi.fn()
  const engine = createClipRenderEngine({ api, surface, now: () => clock.now, exportActive: () => exportActive.value, refresh })
  const step = async (ms = TICK_MS) => {
    clock.now += ms
    engine.tick()
    // Les réponses du serveur inventé sont des promesses déjà résolues : un tour de micro-tâches suffit.
    for (let i = 0; i < 4; i++) await Promise.resolve()
  }
  return { clock, api, surface, exportActive, refresh, engine, step, show: (s) => (shown = s) }
}

beforeEach(() => {
  vi.spyOn(console, 'warn').mockImplementation(() => {})
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
afterEach(() => vi.restoreAllMocks())

describe('un rendu réussi', () => {
  it('prend la tâche, ouvre la page, relaie l’avancement, envoie le fichier, ferme et relit les listes', async () => {
    const r = rig()
    await r.step()
    expect(r.api.next).toHaveBeenCalledTimes(1)
    expect(r.surface.open).toHaveBeenCalledWith(T)
    expect(r.engine.state().phase).toBe('rendering')

    r.show({ kind: 'rendering', done: 450, total: 900 })
    await r.step(PROGRESS_EVERY_MS)
    expect(r.api.progress).toHaveBeenCalledWith(T, 0.5)

    const blob = new Blob(['mp4'])
    r.show({ kind: 'done', blob })
    await r.step()
    expect(r.api.upload).toHaveBeenCalledWith(T, blob)
    // La surface se ferme à la fin de l'envoi, les listes se relisent, et le moteur redemande une tâche.
    expect(r.surface.close).toHaveBeenCalledTimes(1)
    expect(r.refresh).toHaveBeenCalledWith(T.player_slug)
    expect(r.engine.state().phase).toBe('idle')
    await r.step()
    expect(r.api.next).toHaveBeenCalledTimes(2)
  })

  it('ne prend qu’un rendu à la fois : aucune autre demande tant que la page travaille', async () => {
    const r = rig()
    await r.step()
    for (let i = 0; i < 5; i++) await r.step()
    expect(r.api.next).toHaveBeenCalledTimes(1)
    expect(r.surface.open).toHaveBeenCalledTimes(1)
  })
})

describe('quand il n’y a rien à rendre', () => {
  it('redemande au rythme conseillé par le serveur', async () => {
    const r = rig()
    r.api.next.mockResolvedValue({ wait: 'idle', message: '', retry_after_s: 10 })
    await r.step()
    expect(r.api.next).toHaveBeenCalledTimes(1)
    await r.step(9_000)
    expect(r.api.next).toHaveBeenCalledTimes(1)
    await r.step(1_500)
    expect(r.api.next).toHaveBeenCalledTimes(2)
    expect(r.surface.open).not.toHaveBeenCalled()
  })

  it('attend plus longtemps après une erreur du serveur, sans rien ouvrir', async () => {
    const r = rig()
    r.api.next.mockRejectedValue({ status: 503, code: 'clips_unavailable', message: 'x' })
    await r.step()
    await r.step(5_000)
    expect(r.api.next).toHaveBeenCalledTimes(1)
    expect(console.warn).toHaveBeenCalled()
    await r.step(11_000)
    expect(r.api.next).toHaveBeenCalledTimes(2)
  })
})

describe('un export de la page', () => {
  it('retient la prise d’une tâche tant qu’il travaille, puis la prend', async () => {
    const r = rig()
    r.exportActive.value = true
    await r.step()
    await r.step(3_000)
    expect(r.api.next).not.toHaveBeenCalled()
    r.exportActive.value = false
    await r.step(3_000)
    expect(r.api.next).toHaveBeenCalledTimes(1)
  })
})

describe('un rendu qui ne va pas au bout', () => {
  async function renderingRig(): Promise<Rig> {
    const r = rig()
    await r.step()
    return r
  }

  it('abandonne sans échec déclaré quand le serveur dit que la prise est perdue', async () => {
    const r = await renderingRig()
    r.api.progress.mockResolvedValue({ abort: true })
    await r.step(PROGRESS_EVERY_MS)
    expect(r.surface.close).toHaveBeenCalledTimes(1)
    expect(r.api.fail).not.toHaveBeenCalled()
    expect(r.engine.state().phase).toBe('idle')
  })

  it('abandonne de même sur un 409 de l’avancement', async () => {
    const r = await renderingRig()
    r.api.progress.mockRejectedValue({ status: 409, code: 'clip_claim_lost', message: 'x' })
    await r.step(PROGRESS_EVERY_MS)
    expect(r.surface.close).toHaveBeenCalledTimes(1)
    expect(r.api.fail).not.toHaveBeenCalled()
    expect(r.engine.state().phase).toBe('idle')
  })

  it('garde le rendu quand l’avancement ne part pas (réseau), en le disant', async () => {
    const r = await renderingRig()
    r.api.progress.mockRejectedValue(new Error('réseau'))
    await r.step(PROGRESS_EVERY_MS)
    expect(console.warn).toHaveBeenCalledWith('[clip-render] avancement non transmis', expect.any(Error))
    expect(r.engine.state().phase).toBe('rendering')
  })

  it('déclare l’échec de la page au serveur et ferme la surface', async () => {
    const r = await renderingRig()
    r.show({ kind: 'error', reason: 'scene-timeout' })
    await r.step()
    expect(r.surface.close).toHaveBeenCalledTimes(1)
    expect(r.api.fail).toHaveBeenCalledWith(T, 'page de rendu : scene-timeout')
    expect(r.refresh).toHaveBeenCalledWith(T.player_slug)
    expect(r.engine.state().phase).toBe('idle')
  })

  it('déclare l’échec quand la page ne peut pas s’ouvrir', async () => {
    const r = rig()
    r.surface.open.mockImplementation(() => {
      throw new Error('pas de document')
    })
    await r.step()
    expect(r.api.fail).toHaveBeenCalledWith(T, 'page de rendu : surface-open')
    expect(console.error).toHaveBeenCalled()
  })

  it('déclare l’échec d’un envoi refusé, mais pas celui d’une prise perdue', async () => {
    const r = await renderingRig()
    r.api.upload.mockRejectedValue({ status: 413, code: 'clip_too_large', message: 'trop gros' })
    r.show({ kind: 'done', blob: new Blob(['mp4']) })
    await r.step()
    expect(r.api.fail).toHaveBeenCalledWith(T, 'envoi du fichier : trop gros')

    const r2 = await renderingRig()
    r2.api.upload.mockRejectedValue({ status: 409, code: 'clip_claim_lost', message: 'x' })
    r2.show({ kind: 'done', blob: new Blob(['mp4']) })
    await r2.step()
    expect(r2.api.fail).not.toHaveBeenCalled()
    expect(r2.engine.state().phase).toBe('idle')
  })

  it('continue même quand l’échec ne peut pas être transmis', async () => {
    const r = await renderingRig()
    r.api.fail.mockRejectedValue(new Error('réseau'))
    r.show({ kind: 'error', reason: 'render-failed' })
    await r.step()
    expect(console.error).toHaveBeenCalledWith('[clip-render] échec non transmis', expect.any(Error))
    expect(r.engine.state().phase).toBe('idle')
  })
})

describe('l’arrêt', () => {
  it('ferme la surface et ignore ce qui arrive ensuite', async () => {
    const r = rig()
    await r.step()
    r.engine.stop()
    expect(r.surface.close).toHaveBeenCalledTimes(1)
    r.show({ kind: 'done', blob: new Blob(['mp4']) })
    await r.step()
    expect(r.api.upload).not.toHaveBeenCalled()
    r.engine.stop()
    expect(r.surface.close).toHaveBeenCalledTimes(1)
  })
})
