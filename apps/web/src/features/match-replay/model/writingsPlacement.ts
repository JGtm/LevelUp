/**
 * writingsPlacement.ts — LES PRIMITIVES DU PLACEMENT DES ÉCRITS SUR LA CARTE : essayer des places autour
 * d'un pion, garder la première qui ne recouvre rien, sinon la moins mauvaise.
 *
 * UN ÉCRIT est tout texte posé sur la carte à côté d'un pion : nom, bulle de réplique, plaque de frag.
 * Chacun part des mêmes huit places autour de son pion (dans un ordre qui dépend de sa famille), puis des
 * mêmes un cran plus loin, puis deux crans. Une place est acceptée quand elle ne recouvre ni un écrit déjà
 * posé (jeu de `sep` entre deux écrits), ni une zone interdite (pions, équerres), et qu'elle tient dans le
 * cadre sans être repoussée. Un écrit qui peut s'omettre (`canOmit`) disparaît faute de place ; les autres
 * prennent la place qui gêne le moins.
 *
 * Tout est en pixels de toile ; l'appelant a déjà multiplié les cotes par la densité. Fonctions pures,
 * sans allocation par candidat : le placement tourne à chaque image dessinée (`writingsLayout.perf.test.ts`).
 */
import type { PixelRect } from '@/lib/replay/roundedRect'

export type Box = PixelRect

/** Les huit places autour d'un pion (dessus, dessous, côtés, diagonales), et `C` : centré sur le point, pour un libellé ancré à un lieu. */
export type Dir = 'A' | 'B' | 'R' | 'L' | 'AR' | 'AL' | 'BR' | 'BL' | 'C'

/** Le sens de chaque place, pour orienter une plaque loin de l'autre acteur d'un frag. */
const DIR_VECTOR: Readonly<Record<Dir, readonly [number, number]>> = {
  A: [0, -1],
  B: [0, 1],
  R: [1, 0],
  L: [-1, 0],
  AR: [1, -1],
  AL: [-1, -1],
  BR: [1, 1],
  BL: [-1, 1],
  C: [0, 0],
}

/** Ordre d'essai par famille : la bulle d'abord au-dessus, le nom d'abord dessous, la plaque dessous puis les côtés. */
export const ORDER_BUBBLE: readonly Dir[] = ['A', 'B', 'R', 'L', 'AR', 'AL', 'BR', 'BL']
export const ORDER_NAME: readonly Dir[] = ['B', 'A', 'R', 'L', 'BR', 'BL', 'AR', 'AL']
export const ORDER_FRAG: readonly Dir[] = ['B', 'BR', 'BL', 'R', 'L', 'AR', 'AL', 'A']
export const ORDER_CENTER: readonly Dir[] = ['C', 'A', 'B', 'R', 'L', 'AR', 'AL', 'BR', 'BL']

/** Le nombre de crans (distances) essayés : la place voisine, puis un cran, puis deux crans plus loin. */
export const RINGS_FAR = 3
export const RINGS_NEAR = 1

/** Écart entre deux crans, en plus de la hauteur de l'écrit (pixels d'écran). */
const RING_EXTRA_PX = 6
/** Les diagonales se rapprochent du pion de ce rapport. */
const DIAG_RATIO = 0.72
/** Un écrit déplacé de plus que cela par le cadre n'est plus « à sa place » (pixels de toile). */
const SHIFT_EPSILON = 0.5
const OVERLAP_EPSILON = 0.01
const SHIFT_WEIGHT = 5
const SOFT_WEIGHT = 0.5
const HARD_WEIGHT = 1000
const ORDER_WEIGHT = 0.4

/** La place retenue la dernière fois pour un écrit : sa direction et son cran. */
export interface PlacementSpot {
  d: Dir
  ring: number
}

/** La mémoire des places d'une image à l'autre : un écrit qui avait une place libre la garde. */
export type PlacementMemory = Map<string, PlacementSpot>

/** Au-delà, la mémoire est vidée : les clés d'un autre match ne s'y accumulent pas. */
const MEMORY_MAX = 512

/** Ce qu'il faut placer : sa taille, le pion qu'il accompagne et la façon d'en essayer les abords. */
export interface Slot {
  key: string
  /** Le centre du pion. */
  ax: number
  ay: number
  w: number
  h: number
  /** Distance du centre du pion au bord de l'écrit, pour les places droites. */
  gap: number
  /** Distance minimale d'une diagonale, par axe. */
  diagMin: number
  /** Marge au cadre. */
  margin: number
  /** Jeu entre deux écrits. */
  sep: number
  canOmit: boolean
  /** Un écrit omissible déplacé de plus que cela par le cadre disparaît (pixels de toile). */
  maxShift: number
  order: readonly Dir[]
  rings: number
}

/** L'état d'une passe : le cadre, les écrits posés, les zones interdites, la mémoire et le décompte des essais. */
export interface PlaceState {
  width: number
  height: number
  /** Densité de la toile : les écarts de cran en pixels d'écran s'y multiplient. */
  k: number
  placed: Box[]
  obstacles: Box[]
  memory: PlacementMemory
  evaluated: number
}

/** Une place retenue : la boîte, sa direction et son cran. */
export interface Placed {
  rect: Box
  dir: Dir
  ring: number
}

/** Un essai : tout en nombres, un seul objet réutilisé pour ne rien allouer par candidat. */
interface Trial {
  x: number
  y: number
  d: Dir
  ring: number
  shift: number
  hard: number
  soft: number
}

function clamp(v: number, lo: number, hi: number): number {
  return v < lo ? lo : v > hi ? hi : v
}

/** La surface commune du rectangle (x, y, w, h) élargi de `m` et de `b` (0 si rien). */
function overlapXY(x: number, y: number, w: number, h: number, b: Box, m: number): number {
  const dx = Math.min(x + w + m, b.x + b.w) - Math.max(x - m, b.x)
  const dy = Math.min(y + h + m, b.y + b.h) - Math.max(y - m, b.y)
  return dx > 0 && dy > 0 ? dx * dy : 0
}

/** La surface commune de `a` élargi de `m` et de `b` (0 si rien). */
export function overlapArea(a: Box, b: Box, m: number): number {
  return overlapXY(a.x, a.y, a.w, a.h, b, m)
}

/** L'ordre d'essai d'une plaque de frag : les places qui s'éloignent de l'autre acteur d'abord. */
export function fragOrder(away: { x: number; y: number }): Dir[] {
  const first: Dir[] = []
  const last: Dir[] = []
  for (const d of ORDER_FRAG) {
    const [vx, vy] = DIR_VECTOR[d]
    const dot = (vx * away.x + vy * away.y) / Math.hypot(vx, vy)
    ;(dot > -0.35 ? first : last).push(d)
  }
  return first.concat(last)
}

/** Remplit `t` : le coin haut gauche de la place `d` au cran `ring`, calé dans le cadre, et ce qu'il recouvre. */
function evaluate(it: Slot, d: Dir, ring: number, st: PlaceState, t: Trial): void {
  st.evaluated++
  const g = it.gap + ring * (it.h + RING_EXTRA_PX * st.k)
  const [vx, vy] = DIR_VECTOR[d]
  let x: number
  let y: number
  if (d === 'C') {
    x = it.ax - it.w / 2
    y = it.ay - it.h / 2
  } else if (vx === 0) {
    x = it.ax - it.w / 2
    y = vy > 0 ? it.ay + g : it.ay - g - it.h
  } else if (vy === 0) {
    y = it.ay - it.h / 2
    x = vx > 0 ? it.ax + g : it.ax - g - it.w
  } else {
    const gd = Math.max(g * DIAG_RATIO, it.diagMin)
    x = vx > 0 ? it.ax + gd : it.ax - gd - it.w
    y = vy > 0 ? it.ay + gd : it.ay - gd - it.h
  }
  const m = it.margin
  const cx = clamp(x, m, Math.max(m, st.width - m - it.w))
  const cy = clamp(y, m, Math.max(m, st.height - m - it.h))
  t.x = cx
  t.y = cy
  t.d = d
  t.ring = ring
  t.shift = Math.abs(cx - x) + Math.abs(cy - y)
  t.hard = 0
  t.soft = 0
  for (let i = 0; i < st.placed.length; i++) {
    const a = overlapXY(cx, cy, it.w, it.h, st.placed[i], it.sep)
    if (a > OVERLAP_EPSILON) {
      t.hard++
      t.soft += a
    }
  }
  for (let i = 0; i < st.obstacles.length; i++) {
    const a = overlapXY(cx, cy, it.w, it.h, st.obstacles[i], 0)
    if (a > OVERLAP_EPSILON) {
      t.hard++
      t.soft += a
    }
  }
}

function copyTrial(from: Trial, to: Trial): void {
  to.x = from.x
  to.y = from.y
  to.d = from.d
  to.ring = from.ring
  to.shift = from.shift
  to.hard = from.hard
  to.soft = from.soft
}

const isFree = (t: Trial): boolean => t.hard === 0 && t.shift < SHIFT_EPSILON

/**
 * place rend la place de `it`, ou `null` quand il disparaît (omissible, sans place libre ou trop repoussé).
 * La place libre retenue à l'image précédente est reprise d'abord : un écrit ne saute pas d'une image à l'autre
 * tant que sa place reste libre. La mémoire n'est mise à jour que pour un écrit posé ; l'appelant ajoute la boîte
 * rendue à `st.placed`.
 */
export function placeSlot(it: Slot, st: PlaceState): Placed | null {
  const cur: Trial = { x: 0, y: 0, d: 'B', ring: 0, shift: 0, hard: 0, soft: 0 }
  const best: Trial = { x: 0, y: 0, d: 'B', ring: 0, shift: 0, hard: 0, soft: 0 }
  const mem = st.memory.get(it.key)
  let found = false
  if (mem && mem.ring === 0) {
    evaluate(it, mem.d, 0, st, cur)
    if (isFree(cur)) {
      copyTrial(cur, best)
      found = true
    }
  }
  let bestScore = Infinity
  let index = 0
  for (let ring = 0; ring < it.rings && !found; ring++) {
    for (let i = 0; i < it.order.length && !found; i++, index++) {
      // Le centre n'a qu'un cran : les crans suivants l'essaieraient au même endroit.
      if (ring > 0 && it.order[i] === 'C') continue
      evaluate(it, it.order[i], ring, st, cur)
      if (isFree(cur)) {
        copyTrial(cur, best)
        found = true
        break
      }
      const score = cur.hard * HARD_WEIGHT + cur.soft * SOFT_WEIGHT + cur.shift * SHIFT_WEIGHT + index * ORDER_WEIGHT
      if (score < bestScore) {
        bestScore = score
        copyTrial(cur, best)
      }
    }
  }
  if (it.canOmit && (best.hard > 0 || best.shift > it.maxShift)) return null
  if (st.memory.size >= MEMORY_MAX && !st.memory.has(it.key)) st.memory.clear()
  st.memory.set(it.key, { d: best.d, ring: best.ring })
  return { rect: { x: best.x, y: best.y, w: it.w, h: it.h }, dir: best.d, ring: best.ring }
}
