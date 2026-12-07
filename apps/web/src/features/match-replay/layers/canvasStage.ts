/**
 * canvasStage.ts — LA PRÉPARATION DE LA TOILE avant chaque tracé du rejeu : la taille de dessin à la
 * densité du moment, le repère, l'effacement.
 *
 * EXTRAIT DE `ReplayCanvas.tsx` (lot 2 du plan « maquettes du rejeu »), sans changement de rendu : le
 * composant est au plafond de taille, et ce geste-là n'a rien à voir avec le choix des calques.
 *
 * LA RÉSOLUTION EST CELLE DU FORMAT PENDANT UN EXPORT, celle de l'écran sinon (`canvasPixelRatio`), réduite de `scale` pour la
 * mini-carte de la vue 3D (`CanvasView.pixelScale`) : le repère de dessin garde sa taille, la résolution suit l'affichage. Les
 * TAILLES des marquages, elles, restent en pixels CSS : les calques reçoivent `canvasSizeFactor`, jamais la résolution. Le
 * backing store n'est retouché que s'il a changé : le redimensionner EFFACE la toile et coûte une
 * réallocation, à chaque image.
 */
import { canvasPixelRatio, canvasSizeFactor } from '../export/exportLayoutStore'

/**
 * Ce qu'un tracé reçoit : le contexte prêt, et le facteur de taille à passer aux calques (`k`). Le repère du contexte porte
 * déjà la résolution : `k` ne multiplie que les tailles (1 à l'écran, la densité du format pendant un export).
 */
export interface Stage {
  ctx: CanvasRenderingContext2D
  k: number
}

/**
 * prepareStage dimensionne, pose le repère à la densité (`scale` : part de la densité de l'écran, 1 par défaut) et efface.
 * `null` quand il n'y a rien à
 * peindre : pas de toile montée, largeur pas encore mesurée, ou contexte indisponible.
 */
export function prepareStage(
  canvas: HTMLCanvasElement | null,
  renderWidth: number,
  renderHeight: number,
  scale = 1,
): Stage | null {
  if (!canvas || renderWidth === 0) return null
  const ctx = canvas.getContext('2d')
  if (!ctx) return null
  const resolution = canvasPixelRatio() * scale
  const pw = Math.round(renderWidth * resolution)
  const ph = Math.round(renderHeight * resolution)
  if (canvas.width !== pw || canvas.height !== ph) {
    canvas.width = pw
    canvas.height = ph
  }
  ctx.setTransform(resolution, 0, 0, resolution, 0, 0)
  ctx.clearRect(0, 0, renderWidth, renderHeight)
  return { ctx, k: canvasSizeFactor() }
}
