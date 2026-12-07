/**
 * clipRenderRun.ts — LE DÉROULÉ D'UNE PAGE DE RENDU, hors React : attendre que la scène soit chargée, calculer la
 * fenêtre du clip, rendre par `renderClip`, publier l'état et le résultat pour le harnais.
 *
 * `runClipRender` NE LÈVE JAMAIS : une panne devient `error:<code>` dans le document et un résultat `ok: false`
 * (avec ce que le navigateur sait encoder), après un `console.error` (règle 3 du dépôt : jamais d'erreur avalée). Une
 * annulation, elle, ne publie rien : la page qui la demande est déjà partie.
 *
 * LA SCÈNE EST CELLE DE LA TOILE MONTÉE (`clipRenderBridge`) : la page de rendu monte la page de rejeu hors cadre,
 * donc la même scène, avec la même action, les mêmes encres et le même son que l'écran. Elle n'est prête que lorsque
 * `exportSource()` rend autre chose que `null` ; l'attente est bornée (`sceneTimeoutMs`), et un état d'erreur de la
 * scène (`data-it3d-scene-load`, posé par la scène sur la racine du document) arrête l'attente tout de suite.
 */
import type { Replay3DExportSource } from '@jgtm/infinite-theater-3d-scene'

import { frameToMs, msToFrames } from '../../../lib/replay/replayLogic'
import { REPLAY_TEXT } from '../i18n/i18n'
import { paintTags } from '../layers/exportTagsPaint'
import type { ClipRenderSource } from './clipRenderBridge'
import {
  ClipRenderError,
  renderClip,
  type ClipFps,
  type ClipRenderRequest,
} from './clip3dRender'
import type { ClipEnv, ClipRenderOutcome, ClipRequest, ClipStatus } from './clipRenderContract'
import { clipWindow, type ClipWindow } from './clipWindow'
import { readTagPaint } from './export3dFrames'
import { audioTrackUsable, canExportAudio, canExportVideo, videoEncoderConfig } from './replayVideoEncoder'

/** L'attribut que la scène pose sur la racine du document : `loading:<phase>`, `ready`, `error`, `error:stalled:<phase>`. */
const SCENE_STATE_ATTRIBUTE = 'data-it3d-scene-load'

/**
 * Ce que la scène compose elle-même dans chaque image du clip : son radar et son affichage (bouclier, arme, munitions,
 * chrono, score, fil des éliminations). Un clip ressemble au jeu ; LevelUp, lui, n'ajoute aucun calque.
 */
export const CLIP_SCENE_OVERLAYS = { minimap: true, hud: true } as const

/** Le délai de l'attente de la scène : le chargement d'une carte lourde à froid peut prendre plusieurs minutes. */
const SCENE_TIMEOUT_MS = 180_000
const SCENE_POLL_MS = 250

export interface ClipRunOptions {
  request: ClipRequest
  /** La toile montée, lue à chaque tour de l'attente (hors rendu React). */
  getSource: () => ClipRenderSource | null
  signal: AbortSignal
  sceneTimeoutMs?: number
}

/** Où le déroulé publie : l'état, puis le résultat (avant `done`, pour que le harnais le trouve). */
export interface ClipRunIo {
  status: (status: ClipStatus) => void
  outcome: (outcome: ClipRenderOutcome, blob?: Blob) => void
}

export interface ClipRunDeps {
  render: typeof renderClip
  probeEnv: (fps: ClipFps, size: { width: number; height: number }) => Promise<ClipEnv>
  sceneState: () => string
  sleep: (ms: number) => Promise<void>
  now: () => number
  objectUrl: (blob: Blob) => string
  /** Pose les étiquettes des joueurs sur l'image rendue ; `undefined` : l'image de la scène telle quelle. */
  compose: (scene: Replay3DExportSource, size: { width: number; height: number }) => ClipRenderRequest['decorate']
}

/** Ce que le navigateur sait encoder, relevé avant le rendu : H.264 pour cette image, AAC pour le mixage. */
async function probeEnv(fps: ClipFps, size: { width: number; height: number }): Promise<ClipEnv> {
  const video = canExportVideo()
  let h264 = false
  if (video) {
    try {
      h264 = (await VideoEncoder.isConfigSupported(videoEncoderConfig(size.width, size.height, fps))).supported === true
    } catch (err) {
      console.warn('[clip-render] configuration H.264 refusée', err)
    }
  }
  return {
    canExportVideo: video,
    canExportAudio: canExportAudio(),
    h264,
    aac: await audioTrackUsable({ sampleRate: 48_000, numberOfChannels: 2 }),
    userAgent: navigator.userAgent,
  }
}

/** Les étiquettes des joueurs sur l'image rendue, comme l'export 3D de la page (`open3dExport`). */
function composeTags(scene: Replay3DExportSource, size: { width: number; height: number }): ClipRenderRequest['decorate'] {
  const canvas = document.createElement('canvas')
  canvas.width = size.width
  canvas.height = size.height
  const paint = readTagPaint()
  return (rendered) => {
    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('rendu du clip : contexte 2D indisponible')
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(rendered, 0, 0, canvas.width, canvas.height)
    paintTags(ctx, scene, paint, canvas.height)
    return canvas
  }
}

const defaultDeps: ClipRunDeps = {
  render: renderClip,
  probeEnv,
  sceneState: () => document.documentElement.getAttribute(SCENE_STATE_ATTRIBUTE) ?? '',
  sleep: (ms) => new Promise((resolve) => setTimeout(resolve, ms)),
  now: () => performance.now(),
  objectUrl: (blob) => URL.createObjectURL(blob),
  compose: composeTags,
}

/** Attend que la toile publie une scène chargée. */
async function waitForScene(
  o: ClipRunOptions,
  deps: ClipRunDeps,
): Promise<{ source: ClipRenderSource; scene: Replay3DExportSource }> {
  const deadline = deps.now() + (o.sceneTimeoutMs ?? SCENE_TIMEOUT_MS)
  for (;;) {
    if (o.signal.aborted) throw new ClipRenderError('aborted')
    const state = deps.sceneState()
    if (state === 'error' || state.startsWith('error:')) throw new ClipRenderError('scene-error', `scène en erreur : ${state}`)
    const source = o.getSource()
    const scene = source?.scene3d?.source() ?? null
    if (source && scene) return { source, scene }
    if (deps.now() >= deadline) throw new ClipRenderError('scene-timeout', `scène non chargée après ${Math.round((o.sceneTimeoutMs ?? SCENE_TIMEOUT_MS) / 1000)} s`)
    await deps.sleep(SCENE_POLL_MS)
  }
}

/** La fenêtre de film du clip : les règles du moment, ou les bornes demandées, bornées par le document. */
function windowOf(request: ClipRequest, source: ClipRenderSource, pov: string | null): Pick<ClipWindow, 'startMs' | 'endMs' | 'durationMs'> & Partial<ClipWindow> {
  const { doc } = source
  if (request.rules === 'moment') {
    return clipWindow(
      {
        startFrame: msToFrames(request.startMs, doc),
        endFrame: msToFrames(request.endMs, doc),
        kind: request.kind ?? undefined,
        acts: request.actsMs.map((ms) => ({ frame: msToFrames(ms, doc) })),
      },
      doc,
      pov,
    )
  }
  const docEnd = frameToMs(Math.max(doc.frameCount - 1, 0), doc)
  const startMs = Math.min(request.startMs, docEnd)
  const endMs = Math.min(request.endMs, docEnd)
  return { startMs, endMs, durationMs: endMs - startMs }
}

/**
 * runClipRender déroule un rendu et publie : `loading`, puis (`rendering:<n>/<total>` image par image) le résultat et
 * `done`, ou `error:<code>`.
 */
export async function runClipRender(o: ClipRunOptions, io: ClipRunIo, deps: ClipRunDeps = defaultDeps): Promise<void> {
  const { request } = o
  io.status({ kind: 'loading' })
  let env: ClipEnv | undefined
  try {
    env = await deps.probeEnv(request.fps, request.size)
    const { source, scene } = await waitForScene(o, deps)
    source.pause()
    const pov = request.pov ?? source.scene3d?.pov ?? null
    const win = windowOf(request, source, pov)
    const result = await deps.render({
      scene,
      doc: source.doc,
      startMs: win.startMs,
      endMs: win.endMs,
      fps: request.fps,
      size: request.size,
      camera: 'fp',
      pov,
      sound: { track: () => source.soundTrack?.(), volume: source.soundVolume, name: REPLAY_TEXT[source.locale].exportTrackMix },
      overlays: CLIP_SCENE_OVERLAYS,
      signal: o.signal,
      onProgress: (done, total) => io.status({ kind: 'rendering', done, total }),
      decorate: deps.compose(scene, request.size),
    })
    io.outcome({ ok: true, env, window: win, metrics: result.metrics, pov, url: deps.objectUrl(result.blob), bytes: result.blob.size }, result.blob)
    io.status({ kind: 'done' })
  } catch (err) {
    if (o.signal.aborted) return
    const code = err instanceof ClipRenderError ? err.code : 'render-failed'
    console.error('[clip-render] rendu interrompu', err)
    io.outcome({ ok: false, env, error: { code, message: err instanceof Error ? err.message : String(err) } })
    io.status({ kind: 'error', reason: code })
  }
}
