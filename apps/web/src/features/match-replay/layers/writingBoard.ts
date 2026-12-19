/**
 * writingBoard.ts — LA PLANCHE DES ÉCRITS D'UNE IMAGE : l'endroit où les calques déposent ce qu'ils ont à écrire
 * sur la carte (noms de pions et de véhicules, bulles de réplique, plaques du frag mis en valeur, libellés de la
 * probabilité de réapparition, étiquettes des flèches de bord) pour qu'une seule mise en page
 * (`model/writingsLayout`) les place sans qu'aucun écrit n'en recouvre un autre, un pion, une équerre ou un repère.
 *
 * LE CYCLE D'UNE IMAGE. `paintReplayFrame` ouvre l'image (`begin`). Les calques des pions, des véhicules et de la
 * probabilité de réapparition déposent leurs ZONES INTERDITES (`markPawn` pour un pion ou une flèche de bord,
 * `markObstacle` pour un anneau, des équerres, la légende), leurs noms (`addName`), les étiquettes de leurs flèches de
 * bord (`addEdgeLabel` : ramenées entières dans le canevas, puis fixes) et leurs libellés (`addLabel`). Le calque « noms » résout la planche
 * (`solveWritings`) avec les bulles et le frag que les hooks lui donnent, puis écrit les noms et les libellés ; les
 * calques des répliques et de la mise en valeur lisent le résultat (`layout`) pour dessiner leurs bulles, leurs plaques
 * et leurs équerres à la place trouvée.
 *
 * UNE PLANCHE PAR CONTEXTE DE TOILE (`writingsOf`) : elle garde d'une image à l'autre la mémoire des places
 * libres, sans que la scène en dépende. Elle ne contient aucune couleur ni aucun texte : ce que les calques y
 * déposent suffit au dessin.
 */
import { placeEdgeLabels } from './edgeLabelPlacement'
import { markerOuterEdge } from './markerOutline'
import { drawPlacedLabel, labelFont, labelSize, type LabelDraw, type PlacedLabel } from './writingPaint'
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
  type LayoutLabel,
  type LayoutName,
  type NamePlaced,
} from '../model/writingsLayout'
import type { PixelRect } from '@/lib/replay/roundedRect'
import { createPlacementMemory, resetPlacementMemory, type Box, type PlacementMemory } from '../model/writingsPlacement'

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
  /** Opacité du fondu d'un nom qui apparaît ou disparaît faute de place (1 au repos). */
  alpha: number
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
  labels: PlacedLabel[]
  /** Un frag est mis en valeur : les bulles passent en retrait. */
  focusActive: boolean
}

export interface WritingBoard {
  pawns: PawnMark[]
  names: NameDraw[]
  /** Les étiquettes de flèche de bord : leur place est fixe (centrées sur leur ancre). */
  edgeLabels: NameDraw[]
  /** Le fondu de chaque nom connu : son opacité, et son dernier dessin pour le laisser s'éteindre. */
  fades: Map<string, NameFade>
  /** L'image de la dernière résolution : un saut dans le film remet la mémoire à zéro. */
  lastFrame: number | null
  labels: LabelDraw[]
  obstacles: Box[]
  memory: PlacementMemory
  layout: BoardLayout | null
  /** Ouvre une image : les dépôts de l'image précédente sont oubliés (la mémoire des places reste). */
  begin(): void
  markPawn(p: PawnMark): void
  addName(n: NameDraw): void
  /** Une étiquette de flèche de bord : `x`, `y` est le centre voulu (la planche la ramène dans le canevas), `edge` ne sert pas. */
  addEdgeLabel(n: NameDraw): void
  addLabel(l: LabelDraw): void
  /** Une zone interdite aux écrits (pixels de toile). */
  markObstacle(b: Box): void
}

const boards = new WeakMap<object, WritingBoard>()

function createBoard(): WritingBoard {
  const board: WritingBoard = {
    pawns: [],
    names: [],
    edgeLabels: [],
    fades: new Map(),
    lastFrame: null,
    labels: [],
    obstacles: [],
    memory: createPlacementMemory(),
    layout: null,
    begin() {
      board.pawns.length = 0
      board.names.length = 0
      board.edgeLabels.length = 0
      board.labels.length = 0
      board.obstacles.length = 0
      board.layout = null
    },
    markPawn(p) {
      board.pawns.push(p)
    },
    addName(n) {
      board.names.push(n)
    },
    addEdgeLabel(n) {
      board.edgeLabels.push(n)
    },
    addLabel(l) {
      board.labels.push(l)
    },
    markObstacle(b) {
      board.obstacles.push(b)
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

/** Le fondu d'un nom : son opacité et, tant qu'il s'éteint, le dessin qu'on laisse. */
interface NameFade {
  alpha: number
  last: { draw: NameDraw; text: string; rect: PixelRect } | null
}

/** La taille et la densité de la toile pour laquelle on résout, et l'image du film. */
export interface BoardFrame {
  width: number
  height: number
  k: number
  /** L'image du film : un saut de plus de `JUMP_MS` de film repart de zéro (places, états de nom, fondus). Absent = aucune détection. */
  frame?: number
  /** La durée d'une image du film (ms), pour mesurer un saut ; 100 par défaut. */
  frameMs?: number
  /** Mouvement réduit : un nom apparaît et disparaît sans fondu. */
  reducedMotion?: boolean
}

/** Un saut de plus de cette durée de film (ms) n'est pas une lecture continue : mémoire des places, états de nom et fondus repartent de zéro. */
const JUMP_MS = 600
const DEFAULT_FRAME_MS = 100
/** Un fondu dure autant d'images dessinées (environ 130 ms à 60 images par seconde). */
const FADE_DRAWS = 8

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
 * Les étiquettes de flèche de bord : une boîte centrée sur l'ancre, ramenée entière dans le canevas et écartée de ses voisines
 * (`placeEdgeLabels`), puis fixe : zone interdite aux autres écrits.
 */
function edgeLabelBoxes(ctx: CanvasRenderingContext2D, board: WritingBoard, f: BoardFrame): PlacedName[] {
  const c = WRITING_COTES.name
  const boxes = board.edgeLabels.map((draw) => {
    const w = nameWidth(ctx, draw, draw.text) + c.halo * f.k
    const h = c.height * f.k
    return { x: draw.x - w / 2, y: draw.y - h / 2, w, h }
  })
  const placed = placeEdgeLabels(boxes, f, WRITING_COTES.nameMargin * f.k, WRITING_COTES.nameSep * f.k)
  return board.edgeLabels.map((draw, i) => ({ draw, text: draw.text, rect: placed[i], alpha: 1 }))
}

function namesInput(ctx: CanvasRenderingContext2D, board: WritingBoard, k: number): LayoutName[] {
  return board.names.map((n) => ({
    key: n.key,
    slot: n.slot,
    x: n.x,
    y: n.y,
    gap: n.edge + WRITING_COTES.name.gap * k,
    widths: nameTexts(n.text).map((t) => nameWidth(ctx, n, t)),
  }))
}

function labelsInput(ctx: CanvasRenderingContext2D, board: WritingBoard): { items: LayoutLabel[]; inks: Ink[][] } {
  const inks: Ink[][] = []
  const items = board.labels.map((d): LayoutLabel => {
    const font = labelFont(d)
    const lineInks = d.lines.map((t) => inkOf(ctx, font, t))
    inks.push(lineInks)
    const { w, h } = labelSize(d, lineInks)
    return { key: d.key, x: d.x, y: d.y, w, h, gap: d.gap, anchor: d.anchor, endR: d.endR }
  })
  return { items, inks }
}

/** Les acteurs du frag mis en valeur, avec la mesure de leur plaque. */
function actorsInput(ctx: CanvasRenderingContext2D, board: WritingBoard, focus: FocusSource | null, k: number) {
  const c = WRITING_COTES
  const defaultEdge = markerOuterEdge(0) * k
  const font = fontOf(PLATE_FONT.weight, PLATE_FONT.size * k)
  const actors: LayoutActor[] = []
  const meta: { ink: Ink; pre: number }[] = []
  for (const a of focus?.actors ?? []) {
    const ink = a.name ? inkOf(ctx, font, a.name) : { w: 0, l: 0, r: 0, ink: 0 }
    const glyphs =
      a.role === 'killer'
        ? c.frag.disc + c.frag.glyphGap + (focus?.weaponSlot ? c.frag.weaponW + c.frag.glyphGap : 0)
        : c.frag.cross + c.frag.glyphGap
    const pre = glyphs * k
    meta.push({ ink, pre })
    actors.push({
      id: a.id,
      role: a.role,
      x: a.x,
      y: a.y,
      edge: edgeOfSlot(board.pawns, a.slot, defaultEdge),
      plateW: a.name ? 2 * c.frag.padX * k + pre + ink.ink : 0,
    })
  }
  return { actors, meta, font }
}

/**
 * solveWritings résout la planche de l'image : place les noms, les libellés, les bulles et le frag mis en valeur, et
 * range le résultat dans `board.layout`. À appeler une fois par image, après les calques qui déposent.
 */
export function solveWritings(
  ctx: CanvasRenderingContext2D,
  board: WritingBoard,
  f: BoardFrame,
  sources: WritingSources,
): BoardLayout {
  const k = f.k
  if (f.frame !== undefined) {
    if (board.lastFrame !== null && Math.abs(f.frame - board.lastFrame) * (f.frameMs ?? DEFAULT_FRAME_MS) > JUMP_MS) {
      resetPlacementMemory(board.memory)
      board.fades.clear()
    }
    board.lastFrame = f.frame
  }
  const defaultEdge = markerOuterEdge(0) * k
  const edge = edgeLabelBoxes(ctx, board, f)
  const bubbleFonts = sources.bubbles.map((b) => bubbleLayout(ctx, b, edgeOfSlot(board.pawns, b.slot, defaultEdge), f))
  const { actors, meta, font: plateFont } = actorsInput(ctx, board, sources.focus, k)
  const { items: labelItems, inks: labelInks } = labelsInput(ctx, board)

  const res = layoutWritings(
    {
      width: f.width,
      height: f.height,
      k,
      fixed: [...board.obstacles, ...edge.map((e) => e.rect)],
      pawns: board.pawns,
      actors,
      bubbles: bubbleFonts.map((b) => b.item),
      labels: labelItems,
      names: namesInput(ctx, board, k),
    },
    board.memory,
  )

  const layout: BoardLayout = { names: [...edge], bubbles: [], plates: [], brackets: [], labels: [], focusActive: actors.length > 0 }
  fadeNames(board, res.names, layout.names, f.reducedMotion ?? false)
  sources.bubbles.forEach((source, i) => {
    const p = res.bubbles[i]
    if (!p) return
    const m = bubbleFonts[i]
    layout.bubbles.push({ source, font: m.font, lines: m.lines, blockW: m.blockW, iconW: m.iconW, rect: p.rect, tail: p.tail, leader: p.leader })
  })
  board.labels.forEach((draw, i) => {
    const p = res.labels[i]
    if (p) layout.labels.push({ draw, font: labelFont(draw), inks: labelInks[i], rect: p.rect, leader: p.leader })
  })
  const list = sources.focus?.actors ?? []
  list.forEach((actor, i) => {
    const p = res.plates[i]
    const br = res.brackets[i]
    layout.brackets.push({ x: br.x, y: br.y, half: br.half, color: actor.color })
    if (p) layout.plates.push({ actor, font: plateFont, ink: meta[i].ink, pre: meta[i].pre, rect: p.rect, leader: p.leader })
  })
  board.layout = layout
  return layout
}

/**
 * fadeNames range les noms posés avec leur fondu : un nom qui REVIENT (il était masqué faute de place) monte de 0 à 1, un nom
 * qui disparaît s'éteint à sa dernière place, un nom vu pour la première fois est plein tout de suite. Au mouvement réduit,
 * chaque changement est immédiat. Les noms qui ne sont plus déposés (le joueur est parti) sont oubliés.
 */
function fadeNames(board: WritingBoard, placed: readonly (NamePlaced | null)[], out: PlacedName[], reduced: boolean): void {
  const step = reduced ? 1 : 1 / FADE_DRAWS
  const kept = new Set<string>()
  board.names.forEach((draw, i) => {
    kept.add(draw.key)
    const p = placed[i]
    let fade = board.fades.get(draw.key)
    if (p) {
      const text = nameTexts(draw.text)[p.variant]
      const alpha = fade ? Math.min(1, fade.alpha + step) : 1
      fade = { alpha, last: { draw, text, rect: p.rect } }
      board.fades.set(draw.key, fade)
      out.push({ draw, text, rect: p.rect, alpha })
      return
    }
    if (!fade) {
      board.fades.set(draw.key, { alpha: 0, last: null })
      return
    }
    fade.alpha = Math.max(0, fade.alpha - step)
    if (fade.alpha > 0 && fade.last) out.push({ ...fade.last, alpha: fade.alpha })
  })
  for (const key of board.fades.keys()) if (!kept.has(key)) board.fades.delete(key)
}

/** drawWrittenNames écrit les noms (et les étiquettes de flèche de bord) puis les libellés de l'image, chacun à la place que la résolution lui a trouvée. */
export function drawWrittenNames(ctx: CanvasRenderingContext2D, layout: BoardLayout): void {
  for (const n of layout.names) drawPlacedName(ctx, n.draw, n.text, n.rect, n.alpha)
  for (const l of layout.labels) drawPlacedLabel(ctx, l)
}
