/**
 * clip3dRender.test.ts — la boucle de rendu d'un clip depuis la scène 3D, sur une scène et un encodeur inventés.
 * Rien ici n'ouvre de WebGL ni de WebCodecs : ce qui est éprouvé, c'est l'ordre des gestes, le compte d'images,
 * la reprise d'une image qui attendait des chargements, et `endExport` sur tous les chemins.
 */
import { describe, expect, it, vi } from 'vitest'

import type { ClipSoundTrack } from './clipAudio'
import {
  ClipRenderError,
  CLIP_DEFAULT_SIZE,
  clipFilmFrame,
  clipFrameCount,
  renderClip,
  type ClipRenderDeps,
  type ClipRenderRequest,
  type ClipScene,
} from './clip3dRender'

const POV = '1000000000000001'

/** La scène inventée : retient l'ordre des appels ; `pending` donne, par appel d'`exportPendingLoads`, la réponse. */
function fakeScene(pending: (call: number) => Promise<boolean> | null = () => null) {
  const calls: string[] = []
  let pendingCalls = 0
  const canvas = { tag: 'canvas' } as unknown as HTMLCanvasElement
  const scene = {
    beginExport: vi.fn((setup: { frame: number }) => {
      calls.push(`begin:${setup.frame}`)
    }),
    exportFrame: vi.fn((frame: number) => {
      calls.push(`frame:${frame}`)
      return canvas
    }),
    exportPendingLoads: vi.fn(() => pending(pendingCalls++)),
    endExport: vi.fn(() => {
      calls.push('end')
    }),
  } satisfies ClipScene
  return { scene, calls, canvas }
}

/** L'encodeur inventé. */
function fakeSink(overrides: Partial<{ audioEnabled: boolean; addFrame: (canvas: HTMLCanvasElement, index: number) => Promise<void> }> = {}) {
  const blob = new Blob(['x'.repeat(1234)], { type: 'video/mp4' })
  return {
    addFrame: vi.fn<(canvas: HTMLCanvasElement, index: number) => Promise<void>>(overrides.addFrame ?? (async () => {})),
    addAudioTracks: vi.fn(async () => {}),
    finish: vi.fn(async () => blob),
    abort: vi.fn(),
    audioEnabled: overrides.audioEnabled ?? true,
  }
}

/** Les dépendances : un encodeur donné, aucune attente de boucle d'événements, une horloge qui avance de 10 ms à chaque lecture. */
function deps(sink: ReturnType<typeof fakeSink> | null, extra: Partial<ClipRenderDeps> = {}): ClipRenderDeps {
  let t = 0
  return {
    openEncoder: vi.fn(async () => sink),
    mixAudio: vi.fn(async () => null),
    yieldToEvents: async () => {},
    now: () => (t += 10),
    ...extra,
  } as unknown as ClipRenderDeps
}

/** Un document de 100 ms par image ; un clip de `seconds` secondes à partir de 10 s. */
function request(scene: ClipScene, seconds: number, extra: Partial<ClipRenderRequest> = {}): ClipRenderRequest {
  return {
    scene,
    doc: { frameIntervalMs: 100 },
    startMs: 10_000,
    endMs: 10_000 + seconds * 1000,
    fps: 30,
    pov: POV,
    ...extra,
  }
}

describe('le compte d’images', () => {
  it('vaut la durée multipliée par la cadence', () => {
    expect(clipFrameCount(15_000, 60)).toBe(900)
    expect(clipFrameCount(15_000, 30)).toBe(450)
    expect(clipFrameCount(8_000, 30)).toBe(240)
  })

  it('arrondit à l’image la plus proche et garde au moins une image', () => {
    expect(clipFrameCount(8_010, 30)).toBe(240)
    expect(clipFrameCount(1, 30)).toBe(1)
  })

  it('pose chaque image du fichier sur l’image du film de son instant, pilotée par le numéro d’image', () => {
    // 10 s = image 100 ; une image du fichier à 30 i/s = 33,33 ms = 0,3333 image du film.
    const doc = { frameIntervalMs: 100 }
    expect(clipFilmFrame(10_000, 0, 30, doc)).toBeCloseTo(100)
    expect(clipFilmFrame(10_000, 30, 30, doc)).toBeCloseTo(110)
    expect(clipFilmFrame(10_000, 3, 60, doc)).toBeCloseTo(100.5)
  })
})

describe('renderClip — l’ordre des gestes', () => {
  it('prend la scène, rend chaque image dans l’ordre, la rend à la fin', async () => {
    const { scene, calls } = fakeScene()
    const sink = fakeSink()
    const out = await renderClip(request(scene, 1, { fps: 30 }), deps(sink))

    expect(calls[0]).toBe('begin:100')
    expect(calls.at(-1)).toBe('end')
    const frames = calls.filter((c) => c.startsWith('frame:')).map((c) => Number(c.slice(6)))
    expect(frames).toHaveLength(30)
    expect(frames[0]).toBeCloseTo(100)
    expect(frames[29]).toBeCloseTo(100 + (29 * 1000) / 30 / 100)
    expect([...frames].sort((a, b) => a - b)).toEqual(frames)
    expect(scene.beginExport).toHaveBeenCalledTimes(1)
    expect(scene.endExport).toHaveBeenCalledTimes(1)
    expect(sink.addFrame).toHaveBeenCalledTimes(30)
    expect(sink.addFrame.mock.calls.map((c) => c[1])).toEqual(Array.from({ length: 30 }, (_, i) => i))
    expect(sink.finish).toHaveBeenCalledTimes(1)
    expect(out.blob.size).toBe(1234)
  })

  it('règle la scène : taille du fichier, vue subjective, joueur suivi, image de départ, pas du film', async () => {
    const { scene } = fakeScene()
    await renderClip(request(scene, 1), deps(fakeSink()))
    expect(scene.beginExport).toHaveBeenCalledWith({
      width: CLIP_DEFAULT_SIZE.width,
      height: CLIP_DEFAULT_SIZE.height,
      camera: 'fp',
      pov: POV,
      frame: 100,
      frameMs: 100,
      supersample: 1,
    })
  })

  it('donne à la scène les calques qu’elle compose elle-même, quand la requête les demande', async () => {
    const { scene } = fakeScene()
    await renderClip(request(scene, 1, { overlays: { minimap: true, hud: true } }), deps(fakeSink()))
    expect(scene.beginExport).toHaveBeenCalledWith(expect.objectContaining({ overlays: { minimap: true, hud: true } }))
  })

  it('ne pose aucun calque de la scène quand la requête n’en demande pas', async () => {
    const { scene } = fakeScene()
    await renderClip(request(scene, 1), deps(fakeSink()))
    const setup = scene.beginExport.mock.calls[0][0] as Record<string, unknown>
    expect('overlays' in setup).toBe(false)
  })

  it('ouvre l’encodeur à la taille et à la cadence demandées', async () => {
    const { scene } = fakeScene()
    const d = deps(fakeSink())
    await renderClip(request(scene, 1, { fps: 60, size: { width: 1280, height: 720 } }), d)
    expect(d.openEncoder).toHaveBeenCalledWith({ width: 1280, height: 720, fps: 60, audioTracks: undefined })
  })

  it('passe l’image rendue par l’étape de décoration, si elle est donnée', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink()
    const decorated = { tag: 'decorated' } as unknown as HTMLCanvasElement
    const decorate = vi.fn(() => decorated)
    await renderClip(request(scene, 1, { decorate }), deps(sink))
    expect(decorate).toHaveBeenCalledTimes(30)
    expect(sink.addFrame.mock.calls[0][0]).toBe(decorated)
  })
})

describe('renderClip — les chargements en vol', () => {
  it('rend l’image de nouveau quand la scène attendait un chargement', async () => {
    const { scene, calls } = fakeScene((call) => (call === 2 ? Promise.resolve(false) : null))
    const out = await renderClip(request(scene, 1), deps(fakeSink()))
    const frames = calls.filter((c) => c.startsWith('frame:'))
    // 30 images, plus une reprise : l'image qui attendait est rendue deux fois, la même.
    expect(frames).toHaveLength(31)
    expect(frames[2]).toBe(frames[3])
    expect(out.metrics.redraws).toBe(1)
    expect(out.metrics.loadTimeouts).toBe(0)
  })

  it('compte une attente abandonnée par la scène, et garde l’image', async () => {
    const { scene } = fakeScene((call) => (call === 0 ? Promise.resolve(true) : null))
    const out = await renderClip(request(scene, 1), deps(fakeSink()))
    expect(out.metrics.redraws).toBe(1)
    expect(out.metrics.loadTimeouts).toBe(1)
  })

  it('borne les reprises d’une image qui relance toujours un chargement', async () => {
    const { scene, calls } = fakeScene(() => Promise.resolve(false))
    await renderClip(request(scene, 1, { endMs: 10_010, fps: 30 }), deps(fakeSink()))
    // Une image : le rendu, puis quatre reprises au plus.
    expect(calls.filter((c) => c.startsWith('frame:'))).toHaveLength(5)
  })
})

describe('renderClip — endExport sur tous les chemins', () => {
  it('rend la scène quand le rendu d’une image échoue, et abandonne l’encodeur', async () => {
    const { scene } = fakeScene()
    scene.exportFrame.mockImplementationOnce(() => {
      throw new Error('contexte perdu')
    })
    const sink = fakeSink()
    await expect(renderClip(request(scene, 1), deps(sink))).rejects.toThrow('contexte perdu')
    expect(scene.endExport).toHaveBeenCalledTimes(1)
    expect(sink.abort).toHaveBeenCalledTimes(1)
    expect(sink.finish).not.toHaveBeenCalled()
  })

  it('rend la scène quand `beginExport` lève', async () => {
    const { scene } = fakeScene()
    scene.beginExport.mockImplementationOnce(() => {
      throw new Error('scène pas prête')
    })
    await expect(renderClip(request(scene, 1), deps(fakeSink()))).rejects.toThrow('scène pas prête')
    expect(scene.endExport).toHaveBeenCalledTimes(1)
  })

  it('rend la scène quand l’encodage d’une image échoue', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink({
      addFrame: async () => {
        throw new Error('encodeur en erreur')
      },
    })
    await expect(renderClip(request(scene, 1), deps(sink))).rejects.toThrow('encodeur en erreur')
    expect(scene.endExport).toHaveBeenCalledTimes(1)
    expect(sink.abort).toHaveBeenCalledTimes(1)
  })

  it('rend la scène quand la fin du fichier échoue', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink()
    sink.finish.mockRejectedValueOnce(new Error('muxeur'))
    await expect(renderClip(request(scene, 1), deps(sink))).rejects.toThrow('muxeur')
    expect(scene.endExport).toHaveBeenCalledTimes(1)
  })

  it('une annulation en cours de route rend la scène, abandonne l’encodeur, ne rend aucun fichier', async () => {
    const { scene } = fakeScene()
    const controller = new AbortController()
    let n = 0
    const sink = fakeSink({
      addFrame: async () => {
        if (++n === 5) controller.abort()
      },
    })
    const err = await renderClip(request(scene, 1, { signal: controller.signal }), deps(sink)).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ClipRenderError)
    expect((err as ClipRenderError).code).toBe('aborted')
    expect(scene.endExport).toHaveBeenCalledTimes(1)
    expect(sink.abort).toHaveBeenCalledTimes(1)
    expect(sink.finish).not.toHaveBeenCalled()
    expect(scene.exportFrame.mock.calls.length).toBeLessThan(30)
  })

  it('une annulation déjà posée ne touche pas la scène', async () => {
    const { scene } = fakeScene()
    const controller = new AbortController()
    controller.abort()
    const err = await renderClip(request(scene, 1, { signal: controller.signal }), deps(fakeSink())).catch((e: unknown) => e)
    expect((err as ClipRenderError).code).toBe('aborted')
    expect(scene.beginExport).not.toHaveBeenCalled()
  })
})

describe('renderClip — ce que le navigateur refuse', () => {
  it('dit quand il ne sait pas encoder cette image, sans toucher à la scène', async () => {
    const { scene } = fakeScene()
    const err = await renderClip(request(scene, 1), deps(null)).catch((e: unknown) => e)
    expect((err as ClipRenderError).code).toBe('video-unsupported')
    expect(scene.beginExport).not.toHaveBeenCalled()
  })

  it('refuse une plage vide ou renversée', async () => {
    const { scene } = fakeScene()
    const err = await renderClip(request(scene, 1, { endMs: 10_000 }), deps(fakeSink())).catch((e: unknown) => e)
    expect((err as ClipRenderError).code).toBe('empty-window')
  })
})

describe('renderClip — le son', () => {
  const buffer = { tag: 'mix' } as unknown as AudioBuffer
  const track = {} as unknown as ClipSoundTrack
  const sound = { track: () => track, volume: 1, name: 'Mixage' }

  it('mixe sur la fenêtre du clip, déclare une piste et l’écrit', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink()
    const d = deps(sink, { mixAudio: vi.fn(async () => buffer) })
    const out = await renderClip(request(scene, 1, { sound }), d)
    expect(d.mixAudio).toHaveBeenCalledWith(track, { startMs: 10_000, durationMs: 1000 }, 1)
    expect(d.openEncoder).toHaveBeenCalledWith(expect.objectContaining({ audioTracks: ['Mixage'] }))
    expect(sink.addAudioTracks).toHaveBeenCalledWith([{ name: 'Mixage', buffer }])
    expect(out.metrics.audio).toBe('mixed')
  })

  it('un clip sans son à mixer sort muet, sans piste déclarée', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink()
    const d = deps(sink)
    const out = await renderClip(request(scene, 1, { sound }), d)
    expect(d.openEncoder).toHaveBeenCalledWith(expect.objectContaining({ audioTracks: undefined }))
    expect(sink.addAudioTracks).not.toHaveBeenCalled()
    expect(out.metrics.audio).toBe('empty')
  })

  it('dit quand le navigateur refuse la piste AAC : le clip sort muet', async () => {
    const { scene } = fakeScene()
    const sink = fakeSink({ audioEnabled: false })
    const out = await renderClip(request(scene, 1, { sound }), deps(sink, { mixAudio: vi.fn(async () => buffer) }))
    expect(sink.addAudioTracks).not.toHaveBeenCalled()
    expect(out.metrics.audio).toBe('refused')
  })

  it('sans son demandé, ne mixe rien', async () => {
    const { scene } = fakeScene()
    const d = deps(fakeSink())
    const out = await renderClip(request(scene, 1), d)
    expect(d.mixAudio).not.toHaveBeenCalled()
    expect(out.metrics.audio).toBe('none')
  })
})

describe('renderClip — la progression et les mesures', () => {
  it('publie l’avancement image par image, puis le total', async () => {
    const { scene } = fakeScene()
    const seen: [number, number][] = []
    await renderClip(request(scene, 1, { onProgress: (done, total) => seen.push([done, total]) }), deps(fakeSink()))
    expect(seen[0]).toEqual([0, 30])
    expect(seen.at(-1)).toEqual([30, 30])
    expect(seen).toHaveLength(31)
  })

  it('mesure : images, cadence, durée du clip, taille, rapport au temps réel', async () => {
    const { scene } = fakeScene()
    const out = await renderClip(request(scene, 1, { fps: 30 }), deps(fakeSink()))
    const m = out.metrics
    expect(m.frames).toBe(30)
    expect(m.fps).toBe(30)
    expect(m.clipMs).toBe(1000)
    expect(m.bytes).toBe(1234)
    expect(m.width).toBe(1920)
    expect(m.renderMs).toBeGreaterThan(0)
    expect(m.framesPerSecond).toBeCloseTo((30 / m.renderMs) * 1000, 5)
    expect(m.realtimeRatio).toBeCloseTo(m.renderMs / 1000, 5)
    expect(m.totalMs).toBeGreaterThanOrEqual(m.renderMs)
  })
})
