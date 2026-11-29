/**
 * writingsLayout.ts — LA MISE EN PAGE DES ÉCRITS D'UNE IMAGE : noms de pions, bulles de réplique, plaques
 * du frag mis en valeur, et les équerres qui désignent le tueur et la victime. Une seule fonction pure,
 * `layoutWritings`, rend la place de chacun ; le dessin et la mesure du texte sont ailleurs.
 *
 * LA RÈGLE. Les écrits se posent dans un ordre fixe : les plaques de frag, les noms de
 * ceux qui parlent, les bulles (la plus récente d'abord), les libellés de la probabilité de réapparition, les autres noms.
 * Chacun essaie ses places autour de son point d'ancrage (`writingsPlacement`), plus loin avec un trait de rappel, et ne
 * recouvre jamais un autre écrit, un pion (anneaux d'étage compris), ni une équerre, ni une zone fixe (repères de la
 * probabilité, flèches de bord et leurs étiquettes, légende), ni le bord du cadre. Un nom sans place s'abrège (variante
 * suivante) puis disparaît ; une bulle sans place disparaît, la plus ancienne d'abord puisque les récentes
 * sont posées avant.
 *
 * Tout est en pixels de toile : l'appelant fournit des positions et des tailles déjà multipliées par la
 * densité `k`, que la fonction applique à ses propres cotes (écrites en pixels d'écran).
 */
import type { XY } from '../../../lib/replay/replayLogic'
import {
  fragOrder,
  ORDER_BUBBLE,
  ORDER_CENTER,
  ORDER_NAME,
  placeSlot,
  MAX_PENALTY,
  CALM_DRAWS,
  RETURN_DRAWS,
  RINGS_FAR,
  RINGS_NEAR,
  type Box,
  type NameState,
  type PlaceState,
  type Placed,
  type PlacementMemory,
  type Slot,
} from './writingsPlacement'

/** Les cotes des écrits, en pixels d'écran. */
/** Un nom qu'on n'a pas relu depuis ce nombre d'images repart de l'état complet ; et la borne de la mémoire des noms. */
const NAME_STALE_TICKS = 12
const NAME_MEMORY_MAX = 512

export const WRITING_COTES = {
  /** Marge au cadre d'une plaque ou d'une bulle ; d'un nom. */
  margin: 6,
  nameMargin: 2,
  /** Jeu entre deux écrits ; entre deux noms. */
  sep: 3,
  nameSep: 1,
  /** Demi-côté minimal de la zone interdite autour d'un pion, et ce qu'on ajoute à son bord extérieur. */
  pawnKeep: 7,
  pawnPad: 1.9,
  /** Un nom déplacé de plus que cela par le cadre disparaît. */
  nameMaxShift: 8,
  name: { height: 12, halo: 3, gap: 2.9 },
  frag: { height: 18, padX: 7, glyphGap: 5, weaponW: 17, disc: 6, cross: 7, gap: 4, diagExtra: 2, leaderSlack: 6 },
  label: { leaderSlack: 6, diagMin: 4 },
  bracket: { min: 11, over: 3.5, minOver: 2.5, arm: 5, apart: 1.5 },
  bubble: { padX: 9, slot: 12, slotGap: 6, lineH: 15, lineExtra: 7, gap: 7.9, radius: 6, tailBase: 9, tailMin: 5, tailMax: 12, tailTouch: 2, leaderMin: 3.5 },
} as const

/** Un pion dessiné : de quoi construire sa zone interdite. `edge` = bord extérieur de tout ce qu'il dessine. */
export interface LayoutPawn extends XY {
  edge: number
  /** Le slot du joueur : son nom ne compte pas son propre pion comme un voisin. */
  slot?: number | null
}

/** Le tueur ou la victime du frag mis en valeur ; `plateW` nul = pas de plaque (nom inconnu). */
export interface LayoutActor extends XY {
  id: string
  role: 'killer' | 'victim'
  edge: number
  plateW: number
}

export interface LayoutBubble extends XY {
  key: string
  slot: number | null
  edge: number
  w: number
  h: number
  /** Âge de la réplique : la plus récente se pose la première. */
  ageMs: number
}

export interface LayoutName extends XY {
  key: string
  slot: number | null
  /** Distance du centre du pion au haut du nom (bord du pion, plus l'écart, plus la ligne du véhicule). */
  gap: number
  /** Largeur d'encre de chaque variante du texte, de la complète à la plus courte. */
  widths: readonly number[]
}

/**
 * Un libellé ancré à un lieu de la carte (anneau ou point de réapparition, zone de la probabilité) : `above` et `below` le
 * posent d'abord au-dessus ou au-dessous de l'ancre, à `gap` d'elle ; `center` le centre sur l'ancre. `endR` : rayon de la
 * zone fixe autour de l'ancre, où s'arrête le trait de rappel. Un libellé disparaît faute de place : la légende de la
 * probabilité dit la même chose qu'une puce ou qu'une étiquette d'apparition, une étiquette de zone se lit sur la teinte.
 */
export interface LayoutLabel extends XY {
  key: string
  w: number
  h: number
  gap: number
  anchor: 'above' | 'below' | 'center'
  endR: number
}

export interface LayoutInput {
  width: number
  height: number
  k: number
  /** Les zones interdites que d'autres calques posent déjà : repères de la probabilité, flèches de bord, étiquettes de flèche, légende. */
  fixed: readonly Box[]
  pawns: readonly LayoutPawn[]
  actors: readonly LayoutActor[]
  bubbles: readonly LayoutBubble[]
  labels: readonly LayoutLabel[]
  names: readonly LayoutName[]
}

/** Un trait de rappel : du bord de l'écrit vers le pion, arrêté à `endR` du centre. */
export interface Leader {
  x1: number
  y1: number
  x2: number
  y2: number
}

export interface Bracket extends XY {
  id: string
  half: number
}

export interface PlatePlaced extends Placed {
  leader: Leader | null
}

/** Où la queue d'une bulle se pose : le côté tourné vers le pion, sa position, sa longueur. */
export interface BubbleTail {
  side: 't' | 'b' | 'l' | 'r'
  /** Position de la base le long du côté (abscisse ou ordonnée de toile). */
  pos: number
  /** Décalage de la pointe par rapport à la base. */
  shift: number
  len: number
  tipX: number
  tipY: number
}

export interface BubblePlaced extends Placed {
  tail: BubbleTail
  leader: Leader | null
}

export interface NamePlaced extends Placed {
  variant: number
}

export interface LabelPlaced extends Placed {
  leader: Leader | null
}

export interface Layout {
  brackets: Bracket[]
  /** Parallèle à `actors` : `null` = pas de plaque. */
  plates: (PlatePlaced | null)[]
  /** Parallèle à `bubbles` : `null` = bulle sans place, effacée. */
  bubbles: (BubblePlaced | null)[]
  /** Parallèle à `labels` : `null` = libellé omissible sans place, effacé. */
  labels: (LabelPlaced | null)[]
  /** Parallèle à `names` : `null` = nom sans place, masqué. */
  names: (NamePlaced | null)[]
  /** Les places essayées : la mesure du coût. */
  evaluated: number
}

function clamp(v: number, lo: number, hi: number): number {
  return v < lo ? lo : v > hi ? hi : v
}

function box(cx: number, cy: number, half: number): Box {
  return { x: cx - half, y: cy - half, w: half * 2, h: half * 2 }
}

/**
 * bracketHalf : le demi-côté des équerres d'un acteur — au-delà du dernier anneau d'étage sans le toucher ;
 * quand l'autre acteur est tout près, il se resserre jusqu'à la demi-distance, sans descendre sous le bord + 2,5.
 */
export function bracketHalf(edge: number, k: number, apartFromOther: number | null): number {
  const c = WRITING_COTES.bracket
  const nominal = Math.max(c.min * k, edge + c.over * k)
  if (apartFromOther === null) return nominal
  return clamp(apartFromOther / 2 - c.apart * k, edge + c.minOver * k, nominal)
}

/** La pointe d'une ligne de rappel : de `from` vers `to`, arrêtée à `endR` de `to` ; `null` si déjà plus près. */
export function leaderTo(from: XY, to: XY, endR: number): (Leader & { d: number }) | null {
  const dx = to.x - from.x
  const dy = to.y - from.y
  const d = Math.hypot(dx, dy)
  if (d <= endR) return null
  const f = (d - endR) / d
  return { x1: from.x, y1: from.y, x2: from.x + dx * f, y2: from.y + dy * f, d }
}

/** Le point de `r` le plus proche de `p`. */
function nearestOn(r: Box, p: XY): XY {
  return { x: clamp(p.x, r.x, r.x + r.w), y: clamp(p.y, r.y, r.y + r.h) }
}

/** La queue d'une bulle `r` vers le pion `a` : le côté tourné vers lui, jamais dans un coin arrondi. */
function tailFor(r: Box, a: XY, edge: number, k: number): BubbleTail {
  const c = WRITING_COTES.bubble
  const dxs = a.x < r.x ? r.x - a.x : a.x > r.x + r.w ? a.x - (r.x + r.w) : 0
  const dys = a.y < r.y ? r.y - a.y : a.y > r.y + r.h ? a.y - (r.y + r.h) : 0
  const side: BubbleTail['side'] = dys >= dxs ? (a.y > r.y + r.h ? 'b' : a.y < r.y ? 't' : 'b') : a.x > r.x + r.w ? 'r' : 'l'
  const horiz = side === 't' || side === 'b'
  const pad = (c.radius + c.tailBase / 2 + 1) * k
  const lo = horiz ? r.x + pad : r.y + pad
  const hi = horiz ? r.x + r.w - pad : r.y + r.h - pad
  const along = horiz ? a.x : a.y
  const pos = lo > hi ? (horiz ? r.x + r.w / 2 : r.y + r.h / 2) : clamp(along, lo, hi)
  const shift = clamp(along - pos, -4 * k, 4 * k)
  const dist = side === 'b' ? a.y - (r.y + r.h) : side === 't' ? r.y - a.y : side === 'r' ? a.x - (r.x + r.w) : r.x - a.x
  const len = clamp(dist - edge - c.tailTouch * k, c.tailMin * k, c.tailMax * k)
  const tip =
    side === 'b'
      ? { x: pos + shift, y: r.y + r.h + len }
      : side === 't'
        ? { x: pos + shift, y: r.y - len }
        : side === 'r'
          ? { x: r.x + r.w + len, y: pos + shift }
          : { x: r.x - len, y: pos + shift }
  return { side, pos, shift, len, tipX: tip.x, tipY: tip.y }
}

/** Le côté opposé à l'autre acteur ; pions superposés : le tueur dessus, la victime dessous. */
function awayFrom(me: LayoutActor, other: LayoutActor | undefined): XY {
  if (!other) return { x: 0, y: 1 }
  const dx = me.x - other.x
  const dy = me.y - other.y
  const dd = Math.hypot(dx, dy)
  if (dd >= 2) return { x: dx / dd, y: dy / dd }
  return { x: 0, y: me.role === 'killer' ? -1 : 1 }
}

function placePlates(inp: LayoutInput, brackets: Bracket[], st: PlaceState, out: (PlatePlaced | null)[]): void {
  const k = inp.k
  const c = WRITING_COTES
  inp.actors.forEach((me, i) => {
    if (me.plateW <= 0) {
      out.push(null)
      return
    }
    const half = brackets[i].half
    const other = inp.actors.find((a) => a !== me)
    const slot: Slot = {
      key: `frag:${me.role}`,
      ax: me.x,
      ay: me.y,
      w: me.plateW,
      h: c.frag.height * k,
      gap: half + c.frag.gap * k,
      diagMin: half + c.frag.diagExtra * k,
      margin: c.margin * k,
      sep: c.sep * k,
      canOmit: false,
      maxShift: Infinity,
      order: fragOrder(awayFrom(me, other)),
      rings: RINGS_FAR,
    }
    const res = placeSlot(slot, st)
    if (!res) {
      out.push(null)
      return
    }
    st.placed.push(res.rect)
    const near = nearestOn(res.rect, me)
    const far = Math.hypot(me.x - near.x, me.y - near.y) > half + (c.frag.gap + c.frag.leaderSlack) * k
    out.push({ ...res, leader: far ? leaderTo(near, me, half) : null })
  })
}

function nameSlot(n: LayoutName, variant: number, k: number, self: Box | undefined): Slot {
  const c = WRITING_COTES
  return {
    key: `n:${n.key}:${variant}`,
    ax: n.x,
    ay: n.y,
    w: n.widths[variant] + c.name.halo * k,
    h: c.name.height * k,
    gap: n.gap,
    diagMin: (c.pawnKeep + 1) * k,
    margin: c.nameMargin * k,
    sep: c.nameSep * k,
    canOmit: true,
    maxShift: c.nameMaxShift * k,
    order: ORDER_NAME,
    rings: RINGS_NEAR,
    self,
  }
}

/** La mémoire de l'état d'un nom : neuve pour un nom qu'on n'a pas vu depuis longtemps (état complet par défaut). */
function nameState(n: LayoutName, mem: PlacementMemory): NameState {
  const known = mem.names.get(n.key)
  if (known && mem.tick - known.seen <= NAME_STALE_TICKS) return known
  if (mem.names.size >= NAME_MEMORY_MAX) mem.names.clear()
  const fresh: NameState = { state: 0, up: 0, seen: mem.tick, penalty: 0, calm: 0 }
  mem.names.set(n.key, fresh)
  return fresh
}

/**
 * placeName pose un nom dans l'état qu'il avait (variante complète, abrégée, ou masqué : le dernier état), ou dans un
 * état moins complet si celui-là n'a plus de place — la dégradation est immédiate, rien ne se recouvre. Le retour à l'état
 * plus complet n'a lieu qu'après `RETURN_DRAWS` images consécutives où cet état était possible : en foule dense un nom
 * ne clignote pas d'une image à l'autre et ne passe pas du complet à l'abrégé et retour.
 */
function placeName(n: LayoutName, k: number, st: PlaceState, self: Box | undefined): NamePlaced | null {
  const variants = n.widths.length
  const mem = nameState(n, st.memory)
  mem.seen = st.memory.tick
  let from = Math.min(mem.state, variants)
  if (from > 0) {
    mem.up = placeSlot(nameSlot(n, from - 1, k, self), st, true) ? mem.up + 1 : 0
    if (mem.up >= RETURN_DRAWS * (1 + mem.penalty)) {
      from--
      mem.up = 0
    }
  }
  for (let v = from; v < variants; v++) {
    const res = placeSlot(nameSlot(n, v, k, self), st)
    if (!res) continue
    settle(mem, v)
    st.placed.push(res.rect)
    return { ...res, variant: v }
  }
  settle(mem, variants)
  return null
}

/**
 * settle range l'état d'un nom à cette image : un état plus dégradé qu'avant est une dégradation de force (elle allonge le délai
 * de retour), un état plus complet un retour ; après `CALM_DRAWS` images sans dégradation le délai redevient celui de base.
 */
function settle(mem: NameState, state: number): void {
  if (state > mem.state) {
    mem.penalty = Math.min(MAX_PENALTY, mem.penalty + 1)
    mem.calm = 0
  } else if (++mem.calm >= CALM_DRAWS) {
    mem.penalty = Math.max(0, mem.penalty - 1)
    mem.calm = 0
  }
  if (state !== mem.state) mem.up = 0
  mem.state = state
}

/** Ce qu'une passe de noms lit : la densité, l'état de la passe et la zone interdite du pion de chaque slot. */
interface NamePass {
  k: number
  st: PlaceState
  pawnBoxes: ReadonlyMap<number, Box>
}

function placeNames(names: readonly LayoutName[], want: (n: LayoutName) => boolean, pass: NamePass, out: (NamePlaced | null)[]): void {
  names.forEach((n, i) => {
    if (want(n)) out[i] = placeName(n, pass.k, pass.st, n.slot === null ? undefined : pass.pawnBoxes.get(n.slot))
  })
}

function placeBubbles(inp: LayoutInput, st: PlaceState, out: (BubblePlaced | null)[]): void {
  const k = inp.k
  const c = WRITING_COTES
  const byAge = inp.bubbles.map((_, i) => i).sort((a, b) => inp.bubbles[a].ageMs - inp.bubbles[b].ageMs)
  for (const i of byAge) {
    const b = inp.bubbles[i]
    const slot: Slot = {
      key: `b:${b.key}`,
      ax: b.x,
      ay: b.y,
      w: b.w,
      h: b.h,
      gap: b.edge + c.bubble.gap * k,
      diagMin: (c.pawnKeep + 1) * k,
      margin: c.margin * k,
      sep: c.sep * k,
      canOmit: true,
      maxShift: Infinity,
      order: ORDER_BUBBLE,
      rings: RINGS_FAR,
    }
    const res = placeSlot(slot, st)
    if (!res) continue
    st.placed.push(res.rect)
    const tail = tailFor(res.rect, b, b.edge, k)
    const ld = leaderTo({ x: tail.tipX, y: tail.tipY }, b, b.edge + 1.5 * k)
    out[i] = { ...res, tail, leader: ld && ld.d > c.bubble.leaderMin * k ? ld : null }
  }
}

function placeLabels(inp: LayoutInput, st: PlaceState, out: (LabelPlaced | null)[]): void {
  const k = inp.k
  const c = WRITING_COTES
  inp.labels.forEach((l, i) => {
    const slot: Slot = {
      key: `l:${l.key}`,
      ax: l.x,
      ay: l.y,
      w: l.w,
      h: l.h,
      gap: l.gap,
      diagMin: Math.max(l.gap, c.label.diagMin * k),
      margin: c.margin * k,
      sep: c.sep * k,
      canOmit: true,
      maxShift: Infinity,
      order: l.anchor === 'above' ? ORDER_BUBBLE : l.anchor === 'below' ? ORDER_NAME : ORDER_CENTER,
      rings: RINGS_FAR,
    }
    const res = placeSlot(slot, st)
    if (!res) return
    st.placed.push(res.rect)
    const near = nearestOn(res.rect, l)
    const far = Math.hypot(l.x - near.x, l.y - near.y) > Math.max(l.gap, l.endR) + c.label.leaderSlack * k
    out[i] = { ...res, leader: far ? leaderTo(near, l, l.endR) : null }
  })
}

/**
 * layoutWritings place tous les écrits d'une image. `memory` garde d'une image à l'autre la place de chaque écrit et l'état de
 * chaque nom (`writingsPlacement`, `placeName`) : un écrit ne bouge pas tant que sa place reste libre ; elle appartient à l'appelant.
 */
export function layoutWritings(inp: LayoutInput, memory: PlacementMemory): Layout {
  const k = inp.k
  const c = WRITING_COTES
  memory.tick++
  const obstacles: Box[] = [...inp.fixed]
  const pawnBoxes = new Map<number, Box>()
  for (const p of inp.pawns) {
    const b = box(p.x, p.y, Math.max(c.pawnKeep * k, p.edge + c.pawnPad * k))
    obstacles.push(b)
    if (p.slot !== undefined && p.slot !== null) pawnBoxes.set(p.slot, b)
  }
  const brackets: Bracket[] = inp.actors.map((a) => {
    const other = inp.actors.find((o) => o !== a)
    const half = bracketHalf(a.edge, k, other ? Math.hypot(a.x - other.x, a.y - other.y) : null)
    obstacles.push(box(a.x, a.y, half + c.bracket.apart * k))
    return { id: a.id, x: a.x, y: a.y, half }
  })
  const st: PlaceState = { width: inp.width, height: inp.height, k, placed: [], obstacles, memory, evaluated: 0 }
  const plates: (PlatePlaced | null)[] = []
  placePlates(inp, brackets, st, plates)
  const speakers = new Set<number>()
  for (const b of inp.bubbles) if (b.slot !== null) speakers.add(b.slot)
  const names: (NamePlaced | null)[] = inp.names.map(() => null)
  const pass: NamePass = { k, st, pawnBoxes }
  placeNames(inp.names, (n) => n.slot !== null && speakers.has(n.slot), pass, names)
  const bubbles: (BubblePlaced | null)[] = inp.bubbles.map(() => null)
  placeBubbles(inp, st, bubbles)
  const labels: (LabelPlaced | null)[] = inp.labels.map(() => null)
  placeLabels(inp, st, labels)
  placeNames(inp.names, (n) => n.slot === null || !speakers.has(n.slot), pass, names)
  return { brackets, plates, bubbles, labels, names, evaluated: st.evaluated }
}
