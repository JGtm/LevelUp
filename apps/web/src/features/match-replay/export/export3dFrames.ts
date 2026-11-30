/**
 * export3dFrames.ts — L'EXPORT DE LA VUE 3D : la capture d'écran et les images du clip vidéo viennent de la SCÈNE
 * (`exportSource()`, D-17), jamais de la toile 2D. Ce module est le pendant 3D de `replayCapture.ts` (image) et du
 * dessin d'une image de `useReplayExport.ts` (vidéo) ; il ne connaît ni React ni l'encodeur.
 *
 * LA SCÈNE EST PRISE, PUIS RENDUE (`beginExport`, `exportFrame`, `endExport`) : elle se rend à la taille du fichier,
 * avec la caméra et le joueur suivi de l'écran, et l'écran se tait le temps de l'export ; `endExport` rend tout.
 * L'ordre est tenu ici, sur tous les chemins, y compris l'erreur et l'annulation.
 *
 * L'EXPORT ATTEND QUE LA SCÈNE N'AIT PLUS DE CHARGEMENT EN COURS : un modèle d'arme ou une armure demandés par
 * l'image qu'on vient de poser peuvent arriver après son rendu ; la scène le dit (`exportPendingLoads`) et l'image se
 * rend UNE FOIS DE PLUS, pour qu'aucune image ne parte avec un modèle manquant.
 *
 * LES ÉTIQUETTES DES JOUEURS (`exportTags`) sont posées par l'hôte sur l'image rendue, à la couleur de leur équipe
 * résolue par la scène ; la surimpression du verdict (écran de fin) est celle de la 2D (`paintOverlayPanel`).
 */
import type { CameraMode3d, Replay3DExportSource } from '@jgtm/infinite-theater-3d-scene'

import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { readInk } from '../layers/canvasInk'
import { paintTags, type SceneOverPaint, type TagPaint } from '../layers/exportTagsPaint'
import { frameToMs } from '../../../lib/replay/replayLogic'
import { captureCanvasImage } from './replayCapture'

/** Ce que la couche 3D prête à l'export : la source de la scène (chargée ou non), la caméra et le joueur suivi à l'écran. */
export type { TagPaint }

export interface Scene3dExportTarget {
  source: () => Replay3DExportSource | null
  camera: CameraMode3d
  /** Le joueur dont la scène prend le point de vue ; `null` : aucun. */
  pov: string | null
}

/** La taille d'une capture d'écran de la scène : 16:9, 1080p, comme le défaut du catalogue des formats vidéo. */
export const SCREENSHOT_3D_SIZE = { width: 1920, height: 1080 } as const

/** Lit les encres des étiquettes sur la page (la police et le fond du thème), une fois par export. */
export function readTagPaint(): TagPaint {
  const sans = getComputedStyle(document.documentElement).getPropertyValue('--sans').trim()
  return { family: sans || 'system-ui, sans-serif', stroke: readInk('--background') }
}

/** Un export de la scène ouvert : rend l'image d'un instant, puis rend la scène à l'écran. */
export interface Scene3dFrames {
  /**
   * Rend l'image `frame` à la taille du fichier, étiquettes posées, puis laisse `paintOver` y peindre (écran de fin).
   * La toile rendue est celle de l'export : valable jusqu'à l'appel suivant.
   */
  frameAt(frame: number, paintOver?: SceneOverPaint): Promise<HTMLCanvasElement>
  /** Rend la scène à l'écran. À appeler sur TOUS les chemins. */
  end(): void
}

/**
 * renderSettled rend l'image `frame` et, si la scène charge encore quelque chose pour elle, attend la fin des
 * chargements puis la rend une seconde fois (cf. l'en-tête).
 */
async function renderSettled(source: Replay3DExportSource, frame: number): Promise<HTMLCanvasElement> {
  let out = source.exportFrame(frame)
  const pending = source.exportPendingLoads()
  if (pending) {
    await pending
    out = source.exportFrame(frame)
  }
  return out
}

/**
 * open3dExport prend la scène pour un export de `width` x `height` à partir de `startFrame`, et attend que ses
 * premiers chargements soient finis. `null` quand la scène n'est pas (ou plus) chargée : l'appelant le dit, il ne
 * retombe PAS sur la toile 2D.
 */
export async function open3dExport(
  target: Scene3dExportTarget,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  size: { width: number; height: number },
  startFrame: number,
  paint: TagPaint,
): Promise<Scene3dFrames | null> {
  const source = target.source()
  if (!source) return null
  source.beginExport({
    width: size.width, height: size.height, camera: target.camera, pov: target.pov, frame: startFrame,
    frameMs: frameToMs(1, doc),
  })
  let ended = false
  const end = () => {
    if (ended) return
    ended = true
    source.endExport()
  }
  const compose = document.createElement('canvas')
  compose.width = size.width
  compose.height = size.height
  try {
    await renderSettled(source, startFrame)
  } catch (err) {
    end()
    throw err
  }
  return {
    end,
    async frameAt(frame, paintOver) {
      const rendered = await renderSettled(source, frame)
      const ctx = compose.getContext('2d')
      if (!ctx) throw new Error('export 3D : contexte 2D indisponible')
      ctx.clearRect(0, 0, compose.width, compose.height)
      ctx.drawImage(rendered, 0, 0, compose.width, compose.height)
      paintTags(ctx, source, paint, compose.height)
      paintOver?.(ctx, compose.width, compose.height)
      return compose
    },
  }
}

/**
 * capture3dImage rend la scène telle qu'elle est à l'image `frame`, en PNG à la taille d'une capture d'écran de la
 * scène. `null` : la scène n'est pas chargée, ou l'encodage a refusé — jamais un fichier vide.
 */
export async function capture3dImage(
  target: Scene3dExportTarget,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  frame: number,
  paint: TagPaint,
): Promise<Blob | null> {
  const frames = await open3dExport(target, doc, SCREENSHOT_3D_SIZE, frame, paint)
  if (!frames) return null
  try {
    return await captureCanvasImage(await frames.frameAt(frame))
  } finally {
    frames.end()
  }
}
