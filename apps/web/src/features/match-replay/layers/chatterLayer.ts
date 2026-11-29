/**
 * chatterLayer.ts — LE DESSIN DES RÉPLIQUES sur la carte : une bulle de texte au-dessus du joueur qui parle, ou une
 * icône de voix à son épaule. Fonctions pures de dessin ; le choix des répliques vivantes est dans
 * `model/chatterBubbles.ts`, la place de chaque bulle dans la mise en page commune des écrits (`writingBoard`,
 * `model/writingsLayout`), le câblage dans `useReplayChatter.ts`.
 *
 * TROIS CAS, selon les deux interrupteurs d'affichage :
 *  - bulle seule : le texte, dans une bulle reliée au pion ;
 *  - bulle et icône : la même bulle, avec une case d'icône devant le texte — un haut-parleur quand la réplique a une voix,
 *    un point sinon ;
 *  - icône seule : un petit disque à l'épaule du pion, avec le haut-parleur (rien du tout quand la réplique n'a pas de voix :
 *    l'icône ne promet pas un son qui n'existe pas).
 *
 * LA BULLE est une plaque à coins arrondis (rayon 6) posée au-dessus du pion, dont une queue en vrai triangle désigne le
 * joueur (un trait de rappel prend le relais quand la place libre est plus loin). Même langage que la plaque de frag
 * (`writingPaint`) : le fond de la carte, un filet à l'encre du thème, un texte centré sur son encre. Pendant un frag mis en
 * valeur la bulle passe en retrait : elle se dessine sous le voile, à `RETREAT_ALPHA` de son opacité.
 *
 * TAILLES EN PIXELS D'ÉCRAN, comme les pions (`k` est la densité de la toile) : le zoom de la carte déplace les bulles avec leur
 * joueur sans les grossir. La coupe par étage ne masque aucun joueur, donc aucune bulle.
 */
import type { XY } from '../../../lib/replay/replayLogic'
import type { LiveChatter } from '../model/chatterBubbles'
import { projectTo, type CanvasView } from '../model/replayView'
import { WRITING_COTES } from '../model/writingsLayout'
import { drawCenteredText, drawLeader, fillCircle, paintPlate, type PlateInk } from './writingPaint'
import type { BoardLayout, BubbleSource, PlacedBubble } from './writingBoard'

/** L'opacité d'une bulle pendant un frag mis en valeur : en retrait, sous le voile. */
export const RETREAT_ALPHA = 0.55
const DOT_PX = 3.2
const SOLO_ICON_RADIUS_PX = 10
const SOLO_ICON_DX_PX = 11
const SOLO_ICON_DY_PX = -13
const SOLO_ICON_PX = 14
const SOLO_BORDER_PX = 1.5
/** Le bord supérieur de la première ligne, sous le haut de la bulle (pixels d'écran). */
const TEXT_TOP_PX = 3.5

/** Ce que la construction des bulles lit : les répliques vivantes, où est chaque joueur, sa couleur. */
export interface ChatterSourceInput {
  live: readonly LiveChatter[]
  /** La position MONDE du joueur à l'image, ou `null` quand le film ne la donne pas (rien n'est deviné). */
  posOf: (xuid: string, frame: number) => XY | null
  /** Le slot du joueur à l'image : sa bulle et son nom se placent ensemble. */
  slotOf: (xuid: string, frame: number) => number | null
  colorOf: (xuid: string) => string | null
  frame: number
  /** La case d'icône est écrite devant le texte. */
  showIcon: boolean
  /** Une couleur de repli pour un joueur dont l'équipe n'est pas lue. */
  fallbackColor: string
}

/** chatterSources : les répliques vivantes dont le joueur est positionné, projetées sur la toile. Un joueur sans position n'a pas de bulle. */
export function chatterSources(view: CanvasView, p: ChatterSourceInput): BubbleSource[] {
  const out: BubbleSource[] = []
  for (const c of p.live) {
    const world = p.posOf(c.line.xuid, p.frame)
    if (!world) continue
    const at = projectTo(view, world)
    out.push({
      key: c.line.xuid,
      slot: p.slotOf(c.line.xuid, p.frame),
      x: at.x,
      y: at.y,
      color: p.colorOf(c.line.xuid) ?? p.fallbackColor,
      alpha: c.alpha,
      ageMs: c.ageMs,
      text: c.line.text,
      voice: c.line.voice !== null,
      withIcon: p.showIcon,
    })
  }
  return out
}

/** Les deux ondes du haut-parleur (grille de 24) : des arcs de cercle centrés sur l'axe du corps. */
const SPEAKER_WAVES: ReadonlyArray<{ cx: number; r: number; half: number }> = [
  { cx: 12.65, r: 4.5, half: 0.73 },
  { cx: 12.69, r: 8, half: 0.76 },
]

/** Le haut-parleur : un corps plein et deux ondes, sur une grille de 24, centré en (x, y), de côté `size`. */
function drawSpeaker(ctx: CanvasRenderingContext2D, x: number, y: number, size: number, color: string): void {
  ctx.save()
  ctx.translate(x - size / 2, y - size / 2)
  ctx.scale(size / 24, size / 24)
  ctx.fillStyle = color
  ctx.strokeStyle = color
  ctx.lineWidth = 2
  ctx.lineCap = 'round'
  ctx.beginPath()
  ctx.moveTo(4, 9)
  ctx.lineTo(4, 15)
  ctx.lineTo(8, 15)
  ctx.lineTo(13, 19)
  ctx.lineTo(13, 5)
  ctx.lineTo(8, 9)
  ctx.closePath()
  ctx.fill()
  for (const wave of SPEAKER_WAVES) {
    ctx.beginPath()
    ctx.arc(wave.cx, 12, wave.r, -wave.half, wave.half)
    ctx.stroke()
  }
  ctx.restore()
}

/**
 * Le tracé de la bulle : un corps à coins arrondis et sa queue en triangle, d'un seul chemin (la queue interdit le tracé
 * d'un rectangle arrondi seul, `roundedRectPath` ; les coins sont des quarts de cercle). Le repère est tourné pour que
 * la queue soit toujours « en bas » de la bulle ; l'appelant restaure le contexte.
 */
function bubblePath(ctx: CanvasRenderingContext2D, b: PlacedBubble, k: number): void {
  const { rect: r, tail } = b
  const c = WRITING_COTES.bubble
  const horiz = tail.side === 't' || tail.side === 'b'
  const cx = r.x + r.w / 2
  const cy = r.y + r.h / 2
  const hw = (horiz ? r.w : r.h) / 2
  const hh = (horiz ? r.h : r.w) / 2
  const rad = c.radius * k
  const angle = { b: 0, t: Math.PI, r: -Math.PI / 2, l: Math.PI / 2 }[tail.side]
  const signed = tail.side === 'b' || tail.side === 'l' ? 1 : -1
  const along = horiz ? cx : cy
  const u = signed * (tail.pos - along)
  const sh = signed * tail.shift
  const bw = (c.tailBase * k) / 2
  const len = tail.len
  ctx.translate(cx, cy)
  ctx.rotate(angle)
  const quarter = Math.PI / 2
  ctx.beginPath()
  ctx.moveTo(-hw + rad, -hh)
  ctx.lineTo(hw - rad, -hh)
  ctx.arc(hw - rad, -hh + rad, rad, -quarter, 0)
  ctx.lineTo(hw, hh - rad)
  ctx.arc(hw - rad, hh - rad, rad, 0, quarter)
  ctx.lineTo(u + bw, hh)
  ctx.lineTo(u + sh + 1.3 * k, hh + len - 1.1 * k)
  ctx.quadraticCurveTo(u + sh, hh + len + 0.5 * k, u + sh - 1.3 * k, hh + len - 1.1 * k)
  ctx.lineTo(u - bw, hh)
  ctx.lineTo(-hw + rad, hh)
  ctx.arc(-hw + rad, hh - rad, rad, quarter, Math.PI)
  ctx.lineTo(-hw, -hh + rad)
  ctx.arc(-hw + rad, -hh + rad, rad, Math.PI, 3 * quarter)
  ctx.closePath()
}

function drawBubble(ctx: CanvasRenderingContext2D, b: PlacedBubble, ink: PlateInk, k: number, alpha: number): void {
  const { rect: r, source } = b
  const c = WRITING_COTES.bubble
  ctx.save()
  ctx.globalAlpha = alpha
  if (b.leader) drawLeader(ctx, b.leader, source.color, { ink, k, bold: true })
  ctx.save()
  bubblePath(ctx, b, k)
  paintPlate(ctx, { ink, k })
  ctx.restore()
  ctx.fillStyle = ink.text
  const bx = r.x + r.w / 2
  b.lines.forEach((line, i) => {
    const cy = r.y + TEXT_TOP_PX * k + c.lineH * k * (i + 0.5)
    let tx = bx
    if (i === 0 && source.withIcon) {
      const left = bx - (b.iconW + line.ink) / 2
      const sx = left + (c.slot * k) / 2
      if (source.voice) drawSpeaker(ctx, sx, cy, c.slot * k, source.color)
      else fillCircle(ctx, sx, cy, DOT_PX * k, source.color)
      tx = left + b.iconW + line.ink / 2
    }
    ctx.fillStyle = ink.text
    drawCenteredText(ctx, b.font, line.t, tx, cy)
  })
  ctx.restore()
}

/**
 * drawBubbles dessine les bulles placées de l'image. Quand un frag est mis en valeur (`layout.focusActive`) elles passent en
 * retrait (`RETREAT_ALPHA`) : le calque est peint SOUS le voile.
 */
export function drawBubbles(ctx: CanvasRenderingContext2D, layout: BoardLayout, ink: PlateInk, k: number): void {
  const retreat = layout.focusActive ? RETREAT_ALPHA : 1
  for (const b of layout.bubbles) drawBubble(ctx, b, ink, k, b.source.alpha * retreat)
}

/** L'icône seule : un disque à l'épaule du pion portant le haut-parleur. Rien quand la réplique n'a pas de voix. */
export function drawSoloIcons(ctx: CanvasRenderingContext2D, speakers: readonly BubbleSource[], ink: PlateInk, k: number): void {
  ctx.save()
  for (const s of speakers) {
    if (!s.voice) continue
    const x = s.x + SOLO_ICON_DX_PX * k
    const y = s.y + SOLO_ICON_DY_PX * k
    ctx.globalAlpha = s.alpha
    ctx.beginPath()
    ctx.arc(x, y, SOLO_ICON_RADIUS_PX * k, 0, Math.PI * 2)
    ctx.fillStyle = ink.fill
    ctx.fill()
    ctx.strokeStyle = s.color
    ctx.lineWidth = SOLO_BORDER_PX * k
    ctx.stroke()
    drawSpeaker(ctx, x, y, SOLO_ICON_PX * k, s.color)
  }
  ctx.restore()
}
