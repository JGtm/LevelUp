/**
 * exportTagsPaint.ts — LES ÉTIQUETTES DES JOUEURS POSÉES SUR UNE IMAGE DE L'EXPORT 3D : nom à la couleur du joueur, avec
 * l'opacité de distance que la scène leur a donnée, et un contour sombre qui les garde lisibles sur la scène. C'est un
 * calque (il reçoit un contexte de dessin) ; `export/export3dFrames.ts` l'appelle après le rendu de la scène.
 */
import type { Replay3DExportSource } from '@jgtm/infinite-theater-3d-scene'

/** Une surimpression peinte sur l'image rendue (le panneau du verdict) : le contexte de la toile de l'export et sa taille. */
export type SceneOverPaint = (ctx: CanvasRenderingContext2D, width: number, height: number) => void

/** Les encres des étiquettes : la famille de police de la page, et un contour sombre qui les garde lisibles sur la scène. */
export interface TagPaint {
  family: string
  stroke: string
}

/** Taille d'une étiquette, en part de la hauteur de l'image (28 px sur 1080). */
const TAG_SIZE_RATIO = 0.026

/** Pose les étiquettes visibles de la dernière image rendue : nom à la couleur du joueur, avec son opacité de distance. */
export function paintTags(ctx: CanvasRenderingContext2D, source: Replay3DExportSource, paint: TagPaint, height: number): void {
  ctx.font = `600 ${Math.round(height * TAG_SIZE_RATIO)}px ${paint.family}`
  ctx.textAlign = 'center'
  ctx.textBaseline = 'bottom'
  ctx.lineWidth = 3
  ctx.strokeStyle = paint.stroke
  ctx.lineJoin = 'round'
  for (const tag of source.exportTags()) {
    if (tag.opacity <= 0) continue
    ctx.globalAlpha = tag.opacity
    ctx.strokeText(tag.name, tag.x, tag.y)
    ctx.fillStyle = tag.color
    ctx.fillText(tag.name, tag.x, tag.y)
  }
  ctx.globalAlpha = 1
}

