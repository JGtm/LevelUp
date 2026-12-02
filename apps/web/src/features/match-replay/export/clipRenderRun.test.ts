/**
 * clipRenderRun.test.ts — le déroulé d'une page de rendu : attendre la scène, prendre la fenêtre, rendre, publier.
 * La boucle de rendu (`renderClip`), le navigateur et la scène sont des inventions.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ClipRenderError, type ClipRenderResult } from './clip3dRender'
import type { ClipEnv, ClipRenderOutcome, ClipRequest, ClipStatus } from './clipRenderContract'
import type { ClipRenderSource } from './clipRenderBridge'
import { runClipRender, type ClipRunDeps } from './clipRenderRun'

const POV = '1000000000000001'
const ENV: ClipEnv = { canExportVideo: true, canExportAudio: true, h264: true, aac: true, userAgent: 'test' }

/** Un document de 100 ms par image et 120 s, sans élimination. */
const DOC = { frameIntervalMs: 100, frameCount: 1200, eliminations: [] }

function request(extra: Partial<ClipRequest> = {}): ClipRequest {
  return { startMs: 30_000, endMs: 45_000, fps: 60, pov: POV, rules: 'exact', size: { width: 1920, height: 1080 }, actsMs: [], ...extra }
}

/** Une toile montée : une scène prête (ou non), un son, une pause. */
function source(overrides: Partial<ClipRenderSource> = {}, ready = true): ClipRenderSource {
  const scene = { exportTags: () => [] }
  return {
    doc: DOC as unknown as ClipRenderSource['doc'],
    locale: 'fr',
    scene3d: { source: () => (ready ? (scene as never) : null), camera: 'fp', pov: 'pov-de-la-page' },
    soundTrack: () => ({}) as never,
    soundVolume: 0.7,
    pause: vi.fn(),
    ...overrides,
  }
}

const RESULT: ClipRenderResult = {
  blob: new Blob(['mp4']),
  metrics: { frames: 900, fps: 60, width: 1920, height: 1080, clipMs: 15000, prepareMs: 10, renderMs: 30000, totalMs: 30010, framesPerSecond: 30, realtimeRatio: 2, bytes: 3, redraws: 0, loadTimeouts: 0, audio: 'mixed' },
}

interface Harness {
  statuses: string[]
  outcomes: { outcome: ClipRenderOutcome; blob?: Blob }[]
  deps: ClipRunDeps
  render: ReturnType<typeof vi.fn>
}

/** Les dépendances : horloge qui avance de 1 s à chaque attente, rendu inventé. */
function harness(over: Partial<ClipRunDeps> = {}): Harness {
  let t = 0
  const render = vi.fn(async () => RESULT)
  const deps: ClipRunDeps = {
    render: render as unknown as ClipRunDeps['render'],
    probeEnv: async () => ENV,
    sceneState: () => 'ready',
    sleep: async (ms) => {
      t += ms
    },
    now: () => t,
    objectUrl: () => 'blob:clip',
    compose: () => undefined,
    ...over,
  }
  return { statuses: [], outcomes: [], deps, render }
}

function io(h: Harness) {
  return {
    status: (s: ClipStatus) => h.statuses.push(s.kind === 'error' ? `error:${s.reason}` : s.kind),
    outcome: (outcome: ClipRenderOutcome, blob?: Blob) => h.outcomes.push({ outcome, blob }),
  }
}

afterEach(() => vi.restoreAllMocks())

describe('runClipRender — le rendu qui réussit', () => {
  it('publie loading, puis le résultat, puis done', async () => {
    const h = harness()
    const src = source()
    await runClipRender({ request: request(), getSource: () => src, signal: new AbortController().signal }, io(h), h.deps)
    expect(h.statuses).toEqual(['loading', 'done'])
    expect(h.outcomes).toHaveLength(1)
    const { outcome, blob } = h.outcomes[0]
    expect(outcome.ok).toBe(true)
    expect(outcome.url).toBe('blob:clip')
    expect(outcome.bytes).toBe(3)
    expect(outcome.env).toEqual(ENV)
    expect(outcome.metrics).toBe(RESULT.metrics)
    expect(outcome.window).toMatchObject({ startMs: 30_000, endMs: 45_000, durationMs: 15_000 })
    expect(blob).toBe(RESULT.blob)
  })

  it('met la page en pause avant de rendre, et rend la fenêtre demandée à la cadence demandée', async () => {
    const h = harness()
    const src = source()
    await runClipRender({ request: request({ fps: 30 }), getSource: () => src, signal: new AbortController().signal }, io(h), h.deps)
    expect(src.pause).toHaveBeenCalledTimes(1)
    const [req] = h.render.mock.calls[0] as [Record<string, unknown>]
    expect(req).toMatchObject({ startMs: 30_000, endMs: 45_000, fps: 30, camera: 'fp', pov: POV, size: { width: 1920, height: 1080 } })
    expect((req.sound as { name: string; volume: number }).name).toBe('Mixage complet')
    expect((req.sound as { volume: number }).volume).toBe(0.7)
  })

  it('garde l’affichage de la scène dans le clip : son radar et son HUD, à chaque rendu', async () => {
    const h = harness()
    const src = source()
    await runClipRender({ request: request(), getSource: () => src, signal: new AbortController().signal }, io(h), h.deps)
    expect(h.render.mock.calls[0][0]).toMatchObject({ overlays: { minimap: true, hud: true } })
  })

  it('prend le joueur de la page quand la demande n’en nomme pas', async () => {
    const h = harness()
    const src = source()
    await runClipRender({ request: request({ pov: null }), getSource: () => src, signal: new AbortController().signal }, io(h), h.deps)
    expect(h.render.mock.calls[0][0]).toMatchObject({ pov: 'pov-de-la-page' })
    expect(h.outcomes[0].outcome.pov).toBe('pov-de-la-page')
  })

  it('attend la scène qui se charge, puis rend', async () => {
    const h = harness()
    let polls = 0
    const src = source()
    const getSource = () => (++polls < 4 ? source({}, false) : src)
    await runClipRender({ request: request(), getSource, signal: new AbortController().signal }, io(h), h.deps)
    expect(polls).toBeGreaterThanOrEqual(4)
    expect(h.statuses).toEqual(['loading', 'done'])
  })

  it('une fenêtre `exact` est bornée par le document', async () => {
    const h = harness()
    await runClipRender(
      { request: request({ startMs: 118_000, endMs: 130_000 }), getSource: () => source(), signal: new AbortController().signal },
      io(h),
      h.deps,
    )
    expect(h.render.mock.calls[0][0]).toMatchObject({ startMs: 118_000, endMs: 119_900 })
  })
})

describe('runClipRender — les règles du moment', () => {
  it('un moment de 3 s est allongé à 8 s', async () => {
    const h = harness()
    await runClipRender(
      { request: request({ rules: 'moment', startMs: 50_000, endMs: 53_000, actsMs: [51_000] }), getSource: () => source(), signal: new AbortController().signal },
      io(h),
      h.deps,
    )
    expect(h.render.mock.calls[0][0]).toMatchObject({ startMs: 47_500, endMs: 55_500 })
    expect(h.outcomes[0].outcome.window).toMatchObject({ durationMs: 8000, extended: true })
  })

  it('la mort du joueur suivi arrête le clip 1,5 s plus tard', async () => {
    const h = harness()
    const src = source()
    ;(src.doc as unknown as { eliminations: unknown[] }).eliminations = [{ t: 580, victim: POV }]
    await runClipRender(
      { request: request({ rules: 'moment', startMs: 50_000, endMs: 60_000, actsMs: [54_000, 55_000] }), getSource: () => src, signal: new AbortController().signal },
      io(h),
      h.deps,
    )
    expect(h.render.mock.calls[0][0]).toMatchObject({ startMs: 50_000, endMs: 59_500 })
  })
})

describe('runClipRender — les pannes se publient, sans exception', () => {
  it('une scène qui ne vient pas : scene-timeout, avec ce que le navigateur sait faire', async () => {
    const h = harness()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await runClipRender(
      { request: request(), getSource: () => source({}, false), signal: new AbortController().signal, sceneTimeoutMs: 5000 },
      io(h),
      h.deps,
    )
    expect(h.statuses).toEqual(['loading', 'error:scene-timeout'])
    expect(h.outcomes[0].outcome).toMatchObject({ ok: false, env: ENV, error: { code: 'scene-timeout' } })
    expect(h.render).not.toHaveBeenCalled()
  })

  it('une scène en erreur : scene-error tout de suite', async () => {
    const h = harness({ sceneState: () => 'error:stalled:download' })
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await runClipRender({ request: request(), getSource: () => source({}, false), signal: new AbortController().signal }, io(h), h.deps)
    expect(h.statuses).toEqual(['loading', 'error:scene-error'])
    expect(h.outcomes[0].outcome.error?.message).toContain('stalled:download')
  })

  it('l’erreur typée du rendu donne son code', async () => {
    const h = harness()
    h.render.mockRejectedValueOnce(new ClipRenderError('video-unsupported', 'H.264 refusé'))
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await runClipRender({ request: request(), getSource: () => source(), signal: new AbortController().signal }, io(h), h.deps)
    expect(h.statuses.at(-1)).toBe('error:video-unsupported')
    expect(h.outcomes[0].outcome.error).toEqual({ code: 'video-unsupported', message: 'H.264 refusé' })
  })

  it('toute autre erreur est journalisée et publiée sous render-failed', async () => {
    const h = harness()
    h.render.mockRejectedValueOnce(new Error('contexte WebGL perdu'))
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    await runClipRender({ request: request(), getSource: () => source(), signal: new AbortController().signal }, io(h), h.deps)
    expect(h.statuses.at(-1)).toBe('error:render-failed')
    expect(h.outcomes[0].outcome.error?.message).toBe('contexte WebGL perdu')
    expect(log).toHaveBeenCalled()
  })

  it('une annulation (la page quitte) ne publie rien', async () => {
    const h = harness()
    const controller = new AbortController()
    h.render.mockImplementationOnce(async () => {
      controller.abort()
      throw new ClipRenderError('aborted')
    })
    await runClipRender({ request: request(), getSource: () => source(), signal: controller.signal }, io(h), h.deps)
    expect(h.statuses).toEqual(['loading'])
    expect(h.outcomes).toHaveLength(0)
  })
})
