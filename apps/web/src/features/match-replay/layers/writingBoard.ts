/**
 * writingBoard.ts — LA PLANCHE DES ÉCRITS D'UNE IMAGE : l'endroit où les calques déposent ce qu'ils ont à écrire
 * sur la carte (noms de pions et de véhicules, bulles de réplique, plaques du frag mis en valeur) pour qu'une
 * seule mise en page (`model/writingsLayout`) les place sans qu'aucun écrit n'en recouvre un autre, un pion ou
 * une équerre.
 *
 * LE CYCLE D'UNE IMAGE. `paintReplayFrame` ouvre l'image (`begin`). Les calques des pions et des véhicules
 * déposent chaque pion dessiné (`markPawn`, sa zone interdite) et chaque nom demandé (`addName`). Le calque
 * « noms » résout la planche (`solveWritings`) avec les bulles et le frag que les hooks lui donnent, puis écrit
 * les noms ; les calques des répliques et de la mise en valeur lisent le résultat (`layout`) pour dessiner
 * leurs bulles, leurs plaques et leurs équerres à la place trouvée.
 *
 * UNE PLANCHE PAR CONTEXTE DE TOILE (`writingsOf`) : elle garde d'une image à l'autre la mémoire des places
 * libres, sans que la scène en dépende. Elle ne contient aucune couleur ni aucun texte : ce que les calques y
 * déposent suffit au dessin.
 */
import { markerOuterEdge } from './markerOutline'
import type { InkLine, Ink, FontSpec } from './textInk'
import { fontOf, inkOf, wrapInk } from './textInk'
import { drawPlacedName, nameTexts, nameWidth, type NameDraw } from './replayLabels'
import {
  layoutWritings,
  WRITING_COTES,
  type BubbleTail,
  type Leader,
  type LayoutActor,
  type LayoutBubble,
  type LayoutName,
  type LayoutPawn,
} from '../model/writingsLayout'
import type { PixelRect } from '@/lib/replay/roundedRect'
import type { PlacementMemory } from '../model/writingsPlacement'

/** Un pion dessiné cette image : sa zone interdite aux écrits. `edge` = bord extérieur de tout ce qu'il dessine. */
export interface PawnMark {
  slot: number | null
  x: number
  y: number
  edge: number
}

/** Ce qu'une bulle de réplique demande : où est le joueur qui parle, ce qu'il dit, et l'opacité de sa bulle. */
export interface BubbleSource {
  /** Le joueur (sa clé du film) : une seule bulle par joueur. */
  key: string
  slot: number | null
  x: number
  y: number
  color: string
  alpha: number
  ageMs: number
  text: string
  /** La réplique a une voix : haut-parleur ; sinon un point. */
  voice: boolean
  /** La case d'icône est écrite devant le texte. */
  withIcon: boolean
}

/** Le tueur ou la victime du frag mis en valeur : sa position à l'écran, sa couleur et son nom. */
export interface FocusActorSource {
  id: string
  role: 'killer' | 'victim'
  slot: number | null
  x: number
  y: number
  color: string
  name: string | null
}

/** Le frag mis en valeur : ses acteurs dans le cadre, et si la plaque du tueur réserve la place de l'arme. */
export interface FocusSource {
  actors: readonly FocusActorSource[]
  weaponSlot: boolean
}

export interface PlacedName {
  draw: NameDraw
  text: string
  rect: PixelRect
}

export interface PlacedBubble {
  source: BubbleSource
  font: FontSpec
  lines: readonly InkLine[]
  /** Largeur du bloc de texte, icône comprise. */
  blockW: number
  iconW: number
  rect: PixelRect
  tail: BubbleTail
  leader: Leader | null
}

export interface PlacedPlate {
  actor: FocusActorSource
  font: FontSpec
  ink: Ink
  /** Largeur réservée devant le texte (pastille et arme, ou croix). */
  pre: number
  rect: PixelRect
  leader: Leader | null
}

export interface PlacedBracket {
  x: number
  y: number
  half: number
  color: string
}

/** Le résultat d'une image : ce qui est placé, prêt à dessiner. */
export interface BoardLayout {
  names: PlacedName[]
  bubbles: PlacedBubble[]
  plates: PlacedPlate[]
  brackets: PlacedBracket[]
  /** Un frag est mis en valeur : les bulles passent en retrait. */
  focusActive: boolean
}

export interface WritingBoard {
  pawns: PawnMark[]
  names: NameDraw[]
  memory: PlacementMemory
  layout: BoardLayout | null
  /** Ouvre une image : les dépôts de l'image précédente sont oubliés (la mémoire des places reste). */
  begin(): void
  markPawn(p: PawnMark): void
  addName(n: NameDraw): void
}

const boards = new WeakMap<object, WritingBoard>()

function createBoard(): WritingBoard {
  const board: WritingBoard = {
    pawns: [],
    names: [],
    memory: new Map(),
    layout: null,
    begin() {
      board.pawns.length = 0
      board.names.length = 0
      board.layout = null
    },
    markPawn(p) {
      board.pawns.push(p)
    },
    addName(n) {
      board.names.push(n)
    },
  }
  return board
}

/** writingsOf : la planche de la toile qui porte `ctx` ; la même à chaque appel. */
export function writingsOf(ctx: object): WritingBoard {
  let b = boards.get(ctx)
  if (!b) {
    b = createBoard()
    boards.set(ctx, b)
  }
  return b
}

/** La taille et la densité de la toile pour laquelle on résout. */
export interface BoardFrame {
  width: number
  height: number
  k: number
}

/** Ce que les hooks ajoutent aux dépôts des pions : les bulles vivantes et le frag mis en valeur. */
export interface WritingSources {
  bubbles: readonly BubbleSource[]
  focus: FocusSource | null
}

const BUBBLE_FONT = { weight: 500, size: 12 } as const
const PLATE_FONT = { weight: 600, size: 11 } as const
/** Part de la largeur de la carte qu'une bulle ne dépasse pas, et bornes de son texte (pixels d'écran). */
const BUBBLE_MAX_WIDTH_RATIO = 0.34
const BUBBLE_MIN_TEXT_PX = 100
const BUBBLE_MAX_TEXT_PX = 170

function edgeOfSlot(pawns: readonly PawnMark[], slot: number | null, fallback: number): number {
  if (slot === null) return fallback
  for (const p of pawns) if (p.slot === slot) return p.edge
  return fallback
}

function bubbleLayout(ctx: CanvasRenderingContext2D, b: BubbleSource, edge: number, f: BoardFrame) {
  const c = WRITING_COTES.bubble
  const k = f.k
  const font = fontOf(BUBBLE_FONT.weight, BUBBLE_FONT.size * k)
  const iconW = b.withIcon ? (c.slot + c.slotGap) * k : 0
  const maxText = Math.max(BUBBLE_MIN_TEXT_PX * k, Math.min(BUBBLE_MAX_TEXT_PX * k, f.width * BUBBLE_MAX_WIDTH_RATIO))
  const lines = wrapInk(ctx, font, b.text, maxText - iconW, true)
  let blockW = 0
  lines.forEach((l, i) => {
    blockW = Math.max(blockW, l.ink + (i === 0 ? iconW : 0))
  })
  const item: LayoutBubble = {
    key: b.key,
    slot: b.slot,
    x: b.x,
    y: b.y,
    edge,
    w: 2 * c.padX * k + blockW,
    h: (lines.length * c.lineH + c.lineExtra) * k,
    ageMs: b.ageMs,
  }
  return { font, lines, blockW, iconW, item }
}

/**
 * solveWritings résout la planche de l'image : place les noms déposés, les bulles et le frag mis en valeur, et
 * range le résultat dans `board.layout`. À appeler une fois par image, après les calques qui déposent les pions.
 */
export function solveWritings(
  ctx: CanvasRenderingContext2D,
  board: WritingBoard,
  f: BoardFrame,
  sources: WritingSources,
): BoardLayout {
  const k = f.k
  const c = WRITING_COTES
  const defaultEdge = markerOuterEdge(0) * k
  const pawns: LayoutPawn[] = board.pawns
  const names: LayoutName[] = board.names.map((n) => {
    const texts = nameTexts(n.text)
    return { key: n.key, slot: n.slot, x: n.x, y: n.y, gap: n.edge + c.name.gap * k, widths: texts.map((t) => nameWidth(ctx, n, t)) }
  })

  const bubbleFonts = sources.bubbles.map((b) => bubbleLayout(ctx, b, edgeOfSlot(board.pawns, b.slot, defaultEdge), f))
  const plateFont = fontOf(PLATE_FONT.weight, PLATE_FONT.size * k)
  const actors: LayoutActor[] = []
  const plateMeta: { ink: Ink; pre: number }[] = []
  for (const a of sources.focus?.actors ?? []) {
    const ink = a.name ? inkOf(ctx, plateFont, a.name) : { w: 0, l: 0, r: 0, ink: 0 }
    const glyphs =
      a.role === 'killer'
        ? c.frag.disc + c.frag.glyphGap + (sources.focus?.weaponSlot ? c.frag.weaponW + c.frag.glyphGap : 0)
        : c.frag.cross + c.frag.glyphGap
    const pre = glyphs * k
    plateMeta.push({ ink, pre })
    actors.push({
      id: a.id,
      role: a.role,
      x: a.x,
      y: a.y,
      edge: edgeOfSlot(board.pawns, a.slot, defaultEdge),
      plateW: a.name ? 2 * c.frag.padX * k + pre + ink.ink : 0,
    })
  }

  const res = layoutWritings(
    { width: f.width, height: f.height, k, pawns, actors, bubbles: bubbleFonts.map((b) => b.item), names },
    board.memory,
  )

  const layout: BoardLayout = { names: [], bubbles: [], plates: [], brackets: [], focusActive: actors.length > 0 }
  board.names.forEach((draw, i) => {
    const p = res.names[i]
    if (p) layout.names.push({ draw, text: nameTexts(draw.text)[p.variant], rect: p.rect })
  })
  sources.bubbles.forEach((source, i) => {
    const p = res.bubbles[i]
    if (!p) return
    const m = bubbleFonts[i]
    layout.bubbles.push({ source, font: m.font, lines: m.lines, blockW: m.blockW, iconW: m.iconW, rect: p.rect, tail: p.tail, leader: p.leader })
  })
  const list = sources.focus?.actors ?? []
  list.forEach((actor, i) => {
    const p = res.plates[i]
    const br = res.brackets[i]
    layout.brackets.push({ x: br.x, y: br.y, half: br.half, color: actor.color })
    if (p) layout.plates.push({ actor, font: plateFont, ink: plateMeta[i].ink, pre: plateMeta[i].pre, rect: p.rect, leader: p.leader })
  })
  board.layout = layout
  return layout
}

/** drawWrittenNames écrit les noms de l'image, chacun à la place que la résolution lui a trouvée. */
export function drawWrittenNames(ctx: CanvasRenderingContext2D, layout: BoardLayout): void {
  for (const n of layout.names) drawPlacedName(ctx, n.draw, n.text, n.rect)
}
