/**
 * clip3dRender.ts — LA BOUCLE DE RENDU D'UN CLIP DEPUIS LA SCÈNE 3D (C.2) : de `startMs` à `endMs` du film, image
 * par image, jusqu'à un MP4 (H.264, et AAC quand il y a du son) rendu en `Blob`, avec des mesures.
 *
 * ELLE NE CONNAÎT NI REACT NI LA PAGE : la scène (`exportSource()` de la poignée de `SceneMount`), l'encodeur
 * (`openVideoExport`), le mixage du son et l'horloge entrent par la requête et par `deps` ; les tests les remplacent
 * par des inventions. La page de rendu (`ClipRenderHost`) les branche.
 *
 * L'HORLOGE EST LE NUMÉRO D'IMAGE, JAMAIS LE TEMPS RÉEL. Le clip a `durée x cadence` images ; l'image `i` du fichier
 * porte l'instant `startMs + i / cadence` du film (`clipFilmFrame`), et l'horodatage que reçoit l'encodeur est
 * calculé de même (`replayVideoEncoder.addFrame`). Le temps de calcul n'entre nulle part dans le fichier.
 *
 * LA SCÈNE EST PRISE PAR `beginExport` ET REMISE PAR `endExport` SUR TOUS LES CHEMINS : succès, erreur du rendu,
 * erreur de l'encodeur, annulation (`AbortSignal`). Une scène qu'on ne rend pas reste muette à l'écran.
 *
 * UNE IMAGE QUI ATTENDAIT UN CHARGEMENT SE RENDORT DE NOUVEAU (reprise de la boucle du contributeur, `take3dScene`) :
 * un modèle d'arme demandé par l'image qu'on vient de poser peut arriver après son rendu, et l'image partirait sinon
 * avec un modèle manquant. La reprise est bornée : un chargeur qui relance sans cesse ne retient pas le clip.
 *
 * LE SON SE MIXE AVANT D'OUVRIR LE CONTENEUR (il déclare ses pistes une fois pour toutes), hors ligne et coupé à la
 * durée du clip (`clipAudio.ts`). Un son demandé mais impossible ne perd pas le clip : il sort muet et la mesure le dit.
 */
import type { CameraMode3d, Export3dOverlays, Replay3DExportSource } from '@jgtm/infinite-theater-3d-scene'

import { frameToMs, msToFrames } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { mixClipAudio, type ClipSoundTrack } from './clipAudio'
import { yieldToEvents } from './eventLoopYield'
import { openVideoExport, type VideoExportOptions, type VideoExportSink } from './replayVideoEncoder'

/** Les cadences d'un clip : 60 i/s si la mesure de C.1 le tient, sinon 30. */
export type ClipFps = 30 | 60

/** La taille d'un clip : 1080p, 16:9. */
export const CLIP_DEFAULT_SIZE = { width: 1920, height: 1080 } as const

/** La cadence de départ : celle que C.1 mesure. */
const CLIP_DEFAULT_FPS: ClipFps = 60

/**
 * Combien de fois une image attend des chargements et se rend de nouveau. Une image attend une fois, au plus, un
 * modèle qu'elle a demandé ; la borne n'arrête qu'un chargeur qui relance sans fin.
 */
const MAX_LOAD_WAITS = 4

/** Ce que la boucle lit de la scène : les quatre gestes de l'export, rien d'autre. */
export type ClipScene = Pick<Replay3DExportSource, 'beginExport' | 'exportFrame' | 'exportPendingLoads' | 'endExport'>

/** Le son d'un clip : la piste du rejeu (lue au lancement), son volume, le nom de la piste du fichier. */
export interface ClipSoundRequest {
  track: () => ClipSoundTrack | undefined
  volume: number
  name: string
}

export interface ClipRenderRequest {
  scene: ClipScene
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>
  /** Les bornes du clip sur l'axe du film, en millisecondes (`clipWindow`). */
  startMs: number
  endMs: number
  fps?: ClipFps
  size?: { width: number; height: number }
  /** La vue de la scène : la vue subjective par défaut. */
  camera?: CameraMode3d
  /** Le joueur dont la scène prend le point de vue (`followedXuid`). */
  pov: string | null
  supersample?: 1 | 2
  /** Ce que la scène compose elle-même dans chaque image (son radar, son affichage) ; absent : la scène seule. */
  overlays?: Export3dOverlays
  sound?: ClipSoundRequest
  signal?: AbortSignal
  /** Reçoit `(images faites, images à faire)` : `0` au départ, le total à la fin. */
  onProgress?: (done: number, total: number) => void
  /** Pose sur l'image rendue ce que la scène ne dessine pas (étiquettes) ; rend la toile à encoder. */
  decorate?: (rendered: HTMLCanvasElement, filmFrame: number) => HTMLCanvasElement
}

/** Ce que la boucle ne tient pas elle-même : remplaçable par les tests. */
export interface ClipRenderDeps {
  openEncoder: (o: VideoExportOptions) => Promise<VideoExportSink | null>
  mixAudio: (track: ClipSoundTrack | undefined, window: { startMs: number; durationMs: number }, volume: number) => Promise<AudioBuffer | null>
  yieldToEvents: () => Promise<void>
  now: () => number
}

export type ClipAudioState = 'none' | 'empty' | 'refused' | 'mixed'

export interface ClipRenderMetrics {
  frames: number
  fps: number
  width: number
  height: number
  /** La durée du fichier : `images / cadence`. */
  clipMs: number
  /** Mixage du son et ouverture de l'encodeur. */
  prepareMs: number
  /** Les images et la fin du fichier : ce qu'on compare au temps réel. */
  renderMs: number
  totalMs: number
  /** Images rendues par seconde de calcul. */
  framesPerSecond: number
  /** `renderMs / clipMs` : sous 1, le rendu va plus vite que le clip. */
  realtimeRatio: number
  bytes: number
  /** Images rendues de nouveau pour avoir attendu un chargement. */
  redraws: number
  /** Attentes que la scène a abandonnées (`exportPendingLoads` a rendu `true`). */
  loadTimeouts: number
  audio: ClipAudioState
}

export interface ClipRenderResult {
  blob: Blob
  metrics: ClipRenderMetrics
}

export type ClipRenderErrorCode = 'aborted' | 'video-unsupported' | 'empty-window' | 'scene-missing' | 'scene-timeout' | 'scene-error'

/** Une erreur dont la page publie le code (`error:<code>`). */
export class ClipRenderError extends Error {
  code: ClipRenderErrorCode

  constructor(code: ClipRenderErrorCode, message?: string) {
    super(message ?? code)
    this.name = 'ClipRenderError'
    this.code = code
  }
}

/** Le nombre d'images d'un clip : la durée multipliée par la cadence, au moins une. */
export function clipFrameCount(durationMs: number, fps: number): number {
  return Math.max(1, Math.round((durationMs * fps) / 1000))
}

/** L'image du FILM que pose l'image `index` du fichier : l'axe du fichier se lit en numéro d'image, pas en horloge. */
export function clipFilmFrame(startMs: number, index: number, fps: number, doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>): number {
  return msToFrames(startMs + (index * 1000) / fps, doc)
}

const defaultDeps: ClipRenderDeps = {
  openEncoder: openVideoExport,
  mixAudio: (track, window, volume) => mixClipAudio(track, window, volume),
  yieldToEvents,
  now: () => performance.now(),
}

function throwIfAborted(signal: AbortSignal | undefined): void {
  if (signal?.aborted) throw new ClipRenderError('aborted', 'rendu annulé')
}

/** Les compteurs d'une boucle. */
interface LoopStats {
  redraws: number
  loadTimeouts: number
}

/** Rend l'image avec `paint` ; tant que la scène charge pour elle, attend et la rend de nouveau (bornée). */
async function renderSettled(scene: ClipScene, paint: () => HTMLCanvasElement, stats: LoopStats): Promise<HTMLCanvasElement> {
  let canvas = paint()
  for (let i = 0; i < MAX_LOAD_WAITS; i++) {
    const pending = scene.exportPendingLoads()
    if (!pending) return canvas
    if (await pending) stats.loadTimeouts++
    stats.redraws++
    canvas = paint()
  }
  return canvas
}

/** Ce qu'un clip a décidé avant de rendre : le compte, la cadence, la taille, l'image de départ. */
interface ClipPlan {
  frames: number
  fps: ClipFps
  size: { width: number; height: number }
  startFrame: number
  durationMs: number
}

function planClip(req: ClipRenderRequest): ClipPlan {
  const durationMs = req.endMs - req.startMs
  if (!Number.isFinite(durationMs) || durationMs <= 0) throw new ClipRenderError('empty-window', 'plage de clip vide')
  const fps = req.fps ?? CLIP_DEFAULT_FPS
  return {
    frames: clipFrameCount(durationMs, fps),
    fps,
    size: req.size ?? CLIP_DEFAULT_SIZE,
    startFrame: msToFrames(req.startMs, req.doc),
    durationMs,
  }
}

/** Le son du clip, mixé hors ligne ; `none` quand il n'est pas demandé, `empty` quand il n'y a rien à mixer. */
async function prepareAudio(req: ClipRenderRequest, plan: ClipPlan, deps: ClipRenderDeps): Promise<AudioBuffer | null> {
  if (!req.sound) return null
  return deps.mixAudio(req.sound.track(), { startMs: req.startMs, durationMs: plan.durationMs }, req.sound.volume)
}

/** Prend la scène, rend et encode chaque image, la remet : `endExport` tient sur tous les chemins. */
async function paintFrames(
  req: ClipRenderRequest,
  plan: ClipPlan,
  sink: VideoExportSink,
  deps: ClipRenderDeps,
  stats: LoopStats,
): Promise<void> {
  const { scene, doc } = req
  const total = plan.frames
  req.onProgress?.(0, total)
  try {
    scene.beginExport({
      ...plan.size,
      camera: req.camera ?? 'fp',
      pov: req.pov,
      frame: plan.startFrame,
      frameMs: frameToMs(1, doc),
      supersample: req.supersample ?? 1,
      ...(req.overlays ? { overlays: req.overlays } : {}),
    })
    for (let i = 0; i < total; i++) {
      throwIfAborted(req.signal)
      const filmFrame = clipFilmFrame(req.startMs, i, plan.fps, doc)
      const rendered = await renderSettled(scene, () => scene.exportFrame(filmFrame), stats)
      await sink.addFrame(req.decorate ? req.decorate(rendered, filmFrame) : rendered, i)
      req.onProgress?.(i + 1, total)
      await deps.yieldToEvents()
    }
  } finally {
    scene.endExport()
  }
}

/** L'état du son dans le fichier : ce que le navigateur a retenu de ce qu'on lui a demandé. */
function audioStateOf(req: ClipRenderRequest, mixed: AudioBuffer | null, sink: VideoExportSink): ClipAudioState {
  if (!req.sound) return 'none'
  if (!mixed) return 'empty'
  return sink.audioEnabled ? 'mixed' : 'refused'
}

/**
 * renderClip rend le clip `[startMs, endMs)` de la scène et rend le MP4 avec ses mesures. Lève `ClipRenderError`
 * (annulation, plage vide, encodage impossible) ou l'erreur de la scène ou de l'encodeur, après avoir remis la scène.
 */
export async function renderClip(req: ClipRenderRequest, deps: ClipRenderDeps = defaultDeps): Promise<ClipRenderResult> {
  const plan = planClip(req)
  throwIfAborted(req.signal)
  const t0 = deps.now()
  const mixed = await prepareAudio(req, plan, deps)
  const sink = await deps.openEncoder({
    ...plan.size,
    fps: plan.fps,
    audioTracks: mixed && req.sound ? [req.sound.name] : undefined,
  })
  if (!sink) throw new ClipRenderError('video-unsupported', 'configuration vidéo refusée par le navigateur')
  const stats: LoopStats = { redraws: 0, loadTimeouts: 0 }
  let finished = false
  try {
    if (mixed && req.sound && sink.audioEnabled) await sink.addAudioTracks([{ name: req.sound.name, buffer: mixed }])
    const t1 = deps.now()
    await paintFrames(req, plan, sink, deps, stats)
    const blob = await sink.finish()
    finished = true
    const t2 = deps.now()
    return { blob, metrics: metricsOf(plan, { prepareMs: t1 - t0, renderMs: t2 - t1, bytes: blob.size, stats, audio: audioStateOf(req, mixed, sink) }) }
  } finally {
    if (!finished) sink.abort()
  }
}

function metricsOf(
  plan: ClipPlan,
  m: { prepareMs: number; renderMs: number; bytes: number; stats: LoopStats; audio: ClipAudioState },
): ClipRenderMetrics {
  const clipMs = (plan.frames * 1000) / plan.fps
  return {
    frames: plan.frames,
    fps: plan.fps,
    width: plan.size.width,
    height: plan.size.height,
    clipMs,
    prepareMs: m.prepareMs,
    renderMs: m.renderMs,
    totalMs: m.prepareMs + m.renderMs,
    framesPerSecond: m.renderMs > 0 ? (plan.frames / m.renderMs) * 1000 : 0,
    realtimeRatio: m.renderMs / clipMs,
    bytes: m.bytes,
    redraws: m.stats.redraws,
    loadTimeouts: m.stats.loadTimeouts,
    audio: m.audio,
  }
}
