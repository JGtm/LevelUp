/**
 * writingPaint.ts — LE LANGAGE COMMUN DES ÉCRITS POSÉS SUR LA CARTE : une plaque au fond de la carte (presque
 * opaque) bordée d'un filet à l'encre du thème, un texte centré sur son encre mesurée, un trait de rappel qui
 * relie un écrit écarté à son pion. La bulle de réplique et la plaque de frag en sont deux familles — l'une
 * arrondie avec une queue, l'autre presque droite et sans queue —, jamais deux styles.
 *
 * Tailles en pixels d'écran, multipliées par la densité `k` de la toile par l'appelant. Aucune couleur écrite
 * ici : les encres arrivent résolues (`PlateInk`).
 */
import type { PixelRect } from '@/lib/replay/roundedRect'
import { roundedRectPath } from '@/lib/replay/roundedRect'
import type { Leader } from '../model/writingsLayout'
import { fontOf, inkBaselineY, inkOf, inkStartX, type FontSpec, type Ink } from './textInk'

/** Les encres d'une plaque : le fond de la carte, l'encre du texte (et du filet), l'encre sombre des contours. */
export interface PlateInk {
  fill: string
  text: string
  /** Contour sombre sous un trait ou un dessin posé sans plaque (trait de rappel, équerres). */
  casing: string
}

const PLATE_FILL_ALPHA = 0.97
const PLATE_EDGE_ALPHA = 0.34
const PLATE_EDGE_PX = 1
const LEADER_CASING_PX = 3.4
const LEADER_CASING_ALPHA = 0.55
const LEADER_PX = 1.4
const LEADER_DOT_PX = 2.2
const THIN_CASING_PX = 2.4
const THIN_CASING_ALPHA = 0.4
const THIN_PX = 1

/** Ce que le dessin d'une plaque ou d'un trait lit : les encres, la densité de la toile et une opacité facultative. */
export interface PlateStyle {
  ink: PlateInk
  k: number
  /** Part de l'opacité courante (1 par défaut). */
  alpha?: number
}

/** Remplit la plaque (le chemin courant) au fond de la carte, puis la borde d'un filet à l'encre du texte. */
export function paintPlate(ctx: CanvasRenderingContext2D, { ink, k, alpha = 1 }: PlateStyle): void {
  const a0 = ctx.globalAlpha
  ctx.fillStyle = ink.fill
  ctx.globalAlpha = a0 * alpha * PLATE_FILL_ALPHA
  ctx.fill()
  ctx.globalAlpha = a0 * alpha * PLATE_EDGE_ALPHA
  ctx.lineWidth = PLATE_EDGE_PX * k
  ctx.lineJoin = 'round'
  ctx.strokeStyle = ink.text
  ctx.stroke()
  ctx.globalAlpha = a0
}

/** Une plaque rectangulaire à coins arrondis de rayon `radius` (pixels de toile). */
export function drawPlateRect(ctx: CanvasRenderingContext2D, r: PixelRect, radius: number, style: PlateStyle): void {
  roundedRectPath(ctx, r, radius)
  paintPlate(ctx, style)
}

/** Un disque plein. */
export function fillCircle(ctx: CanvasRenderingContext2D, x: number, y: number, r: number, fill: string): void {
  ctx.beginPath()
  ctx.arc(x, y, r, 0, Math.PI * 2)
  ctx.fillStyle = fill
  ctx.fill()
}

/** Écrit `text` centré sur (cx, cy) : l'encre en largeur, la hauteur des capitales en hauteur. */
export function drawCenteredText(
  ctx: CanvasRenderingContext2D,
  font: FontSpec,
  text: string,
  cx: number,
  cy: number,
): void {
  const m = inkOf(ctx, font, text)
  ctx.font = font.css
  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  ctx.fillText(text, inkStartX(m, cx), inkBaselineY(ctx, font, cy))
}

/**
 * Le trait de rappel d'un écrit écarté de son pion. `bold` : celui d'une bulle (filet sombre épais, point à
 * l'arrivée) ; sinon le fil fin d'une plaque de frag.
 */
export function drawLeader(
  ctx: CanvasRenderingContext2D,
  ld: Leader,
  color: string,
  style: Omit<PlateStyle, 'alpha'> & { bold: boolean },
): void {
  const { ink, k, bold } = style
  ctx.save()
  ctx.lineCap = 'round'
  ctx.beginPath()
  ctx.moveTo(ld.x1, ld.y1)
  ctx.lineTo(ld.x2, ld.y2)
  const a0 = ctx.globalAlpha
  ctx.globalAlpha = a0 * (bold ? LEADER_CASING_ALPHA : THIN_CASING_ALPHA)
  ctx.lineWidth = (bold ? LEADER_CASING_PX : THIN_CASING_PX) * k
  ctx.strokeStyle = ink.casing
  ctx.stroke()
  ctx.globalAlpha = a0
  ctx.lineWidth = (bold ? LEADER_PX : THIN_PX) * k
  ctx.strokeStyle = color
  ctx.stroke()
  if (bold) {
    fillCircle(ctx, ld.x2, ld.y2, LEADER_DOT_PX * k, ink.casing)
    fillCircle(ctx, ld.x2, ld.y2, (LEADER_DOT_PX - 0.8) * k, color)
  }
  ctx.restore()
}

const LABEL_PAD_X_PX = 6
const LABEL_PAD_Y_PX = 3
const LABEL_RADIUS_PX = 4
const LABEL_BORDER_PX = 1.2
const LABEL_LINE_RATIO = 1.25
const LABEL_WEIGHT = 600

/** Un libellé ancré à un lieu de la carte (repères de la probabilité de réapparition) : une ou deux lignes sur une plaque. */
export interface LabelDraw {
  /** Identifie l'écrit d'une image à l'autre (mémoire de sa place). */
  key: string
  /** L'ancre, en pixels de toile. */
  x: number
  y: number
  anchor: 'above' | 'below' | 'center'
  /** Distance de l'ancre au bord de la plaque (au-dessus ou au-dessous), en pixels de toile. */
  gap: number
  /** Rayon de la zone fixe autour de l'ancre, où s'arrête le trait de rappel. */
  endR: number
  lines: readonly string[]
  /** Corps du texte, en pixels d'écran. */
  fontPx: number
  k: number
  /** Liseré : la couleur du joueur dont le libellé parle. */
  border: string
  alpha: number
  ink: PlateInk
}

/** Un libellé posé : sa plaque, la mesure de chaque ligne et le trait de rappel quand il est écarté de son ancre. */
export interface PlacedLabel {
  draw: LabelDraw
  font: FontSpec
  inks: readonly Ink[]
  rect: PixelRect
  leader: Leader | null
}

/** labelFont : la police d'un libellé. */
export function labelFont(d: Pick<LabelDraw, 'fontPx' | 'k'>): FontSpec {
  return fontOf(LABEL_WEIGHT, d.fontPx * d.k)
}

/** labelSize : la taille de la plaque d'un libellé, d'après la mesure de ses lignes (pixels de toile). */
export function labelSize(d: Pick<LabelDraw, 'fontPx' | 'k' | 'lines'>, inks: readonly Ink[]): { w: number; h: number } {
  const widest = inks.reduce((m, i) => Math.max(m, i.ink), 0)
  return {
    w: widest + 2 * LABEL_PAD_X_PX * d.k,
    h: d.lines.length * d.fontPx * LABEL_LINE_RATIO * d.k + 2 * LABEL_PAD_Y_PX * d.k,
  }
}

/** drawPlacedLabel dessine la plaque d'un libellé : fond de la carte, liseré à la couleur du joueur, lignes centrées sur leur encre. */
export function drawPlacedLabel(ctx: CanvasRenderingContext2D, p: PlacedLabel): void {
  const { draw: d, rect: r } = p
  const k = d.k
  ctx.save()
  if (p.leader) {
    ctx.globalAlpha = d.alpha
    drawLeader(ctx, p.leader, d.border, { ink: d.ink, k, bold: false })
  }
  roundedRectPath(ctx, r, LABEL_RADIUS_PX * k)
  ctx.globalAlpha = d.alpha * PLATE_FILL_ALPHA
  ctx.fillStyle = d.ink.fill
  ctx.fill()
  ctx.globalAlpha = d.alpha
  ctx.strokeStyle = d.border
  ctx.lineWidth = LABEL_BORDER_PX * k
  ctx.stroke()
  ctx.fillStyle = d.ink.text
  const lineH = d.fontPx * LABEL_LINE_RATIO * k
  d.lines.forEach((line, i) => {
    drawCenteredText(ctx, p.font, line, r.x + r.w / 2, r.y + LABEL_PAD_Y_PX * k + lineH * (i + 0.5))
  })
  ctx.restore()
}
