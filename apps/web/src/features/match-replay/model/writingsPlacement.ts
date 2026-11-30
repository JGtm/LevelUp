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

/**
 * LA STABILITÉ D'UN ÉCRIT QUI BOUGE AVEC SON PION. Les pions se déplacent d'environ un pixel par image : sans mémoire, une
 * bulle saute d'un côté à l'autre dès qu'une place plus tôt dans l'ordre d'essai se libère. Deux règles, que
 * `RETURN_DRAWS` mesure en images DESSINÉES (le rythme de l'écran, pas celui du film : rien à convertir avec le pas du document) :
 *  - une place libre est GARDÉE, à n'importe quel cran, tant qu'elle reste libre ;
 *  - un retour vers une place meilleure (plus tôt dans l'ordre d'essai) n'a lieu qu'après `RETURN_DRAWS` images
 *    consécutives où CETTE place est libre. À 60 images par seconde, c'est une demi-seconde : assez pour qu'un pion qui
 *    frôle une place ne la fasse pas battre, assez court pour qu'un écrit regagne sa place naturelle après un croisement.
 * Un nom abrégé ou masqué suit la même règle pour retrouver un état plus complet (`NameState`).
 */
export const RETURN_DRAWS = 30

/**
 * La marge qu'une place meilleure doit avoir pour qu'on y revienne (pixels d'écran) : un pion qui avance d'un à deux pixels par
 * image referme une place qui n'a qu'un pixel de jeu en quelques images, et l'écrit reviendrait pour repartir aussitôt.
 */
export const RETURN_MARGIN_PX = 8

/** Un nom qui s'est dégradé de force attend `RETURN_DRAWS` de plus par dégradation récente, au plus `MAX_PENALTY` fois ; il se calme après `CALM_DRAWS` sans dégradation. */
export const MAX_PENALTY = 2
export const CALM_DRAWS = 4 * RETURN_DRAWS

/** Une mémoire qu'on n'a pas relue depuis ce nombre d'images est oubliée (le joueur est mort, l'écrit a disparu). */
const STALE_TICKS = 12

/** La place retenue la dernière fois pour un écrit : sa direction et son cran, et la meilleure place qui attend son retour. */
export interface PlacementSpot {
  d: Dir
  ring: number
  /** La dernière image où cette mémoire a servi. */
  seen: number
  /** La place meilleure qui était libre à la dernière image, et depuis combien d'images consécutives. */
  better: { d: Dir; ring: number } | null
  up: number
}

/** L'état d'un nom : la variante écrite (0 = complète, 1 = abrégée, la dernière = masqué) et l'attente d'un retour. */
export interface NameState {
  state: number
  up: number
  seen: number
  /** Les dégradations subies depuis le dernier calme : chacune allonge d'autant le délai de retour (jusqu'à `MAX_PENALTY`). */
  penalty: number
  /** Les images consécutives sans dégradation. */
  calm: number
}

/** La mémoire des places et des états de nom d'une image à l'autre. */
export interface PlacementMemory {
  spots: Map<string, PlacementSpot>
  names: Map<string, NameState>
  /** Le nombre d'images résolues. */
  tick: number
}

export function createPlacementMemory(): PlacementMemory {
  return { spots: new Map(), names: new Map(), tick: 0 }
}

/** Oublie tout : après un saut dans le film, les places d'avant n'ont plus de sens. */
export function resetPlacementMemory(m: PlacementMemory): void {
  m.spots.clear()
  m.names.clear()
}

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
  /** Jeu de plus autour des écrits et des zones interdites : un essai « de retour » exige de la marge (pixels de toile). */
  slack?: number
  /** La zone interdite du pion de l'écrit : le jeu de `slack` ne s'y applique pas (le nom se pose à un pixel de son propre pion). */
  self?: Box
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
  const slack = it.slack ?? 0
  for (let i = 0; i < st.placed.length; i++) {
    const a = overlapXY(cx, cy, it.w, it.h, st.placed[i], it.sep + slack)
    if (a > OVERLAP_EPSILON) {
      t.hard++
      t.soft += a
    }
  }
  for (let i = 0; i < st.obstacles.length; i++) {
    const a = overlapXY(cx, cy, it.w, it.h, st.obstacles[i], st.obstacles[i] === it.self ? 0 : slack)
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

const newTrial = (): Trial => ({ x: 0, y: 0, d: 'B', ring: 0, shift: 0, hard: 0, soft: 0 })

/** Le rang d'essai de la place `d` au cran `ring` dans l'ordre de `it` (-1 : cette direction n'est pas dans l'ordre). */
function trialIndex(it: Slot, d: Dir, ring: number): number {
  const i = it.order.indexOf(d)
  return i < 0 ? -1 : ring * it.order.length + i
}

/** La première place libre PLUS TÔT que le rang `before` dans l'ordre d'essai, ou `null`. */
function betterFree(it: Slot, st: PlaceState, before: number, t: Trial): boolean {
  const roomy: Slot = { ...it, slack: RETURN_MARGIN_PX * st.k }
  let index = 0
  for (let ring = 0; ring < it.rings; ring++) {
    for (let i = 0; i < it.order.length; i++, index++) {
      if (index >= before) return false
      if (ring > 0 && it.order[i] === 'C') continue
      evaluate(roomy, it.order[i], ring, st, t)
      if (isFree(t)) return true
    }
  }
  return false
}

function result(it: Slot, t: Trial): Placed {
  return { rect: { x: t.x, y: t.y, w: it.w, h: it.h }, dir: t.d, ring: t.ring }
}

/** Écrit la mémoire d'une place choisie. */
function remember(it: Slot, st: PlaceState, t: Trial): void {
  const spots = st.memory.spots
  if (spots.size >= MEMORY_MAX && !spots.has(it.key)) spots.clear()
  spots.set(it.key, { d: t.d, ring: t.ring, seen: st.memory.tick, better: null, up: 0 })
}

/**
 * La place libre retenue à l'image précédente, reprise à n'importe quel cran. Une place meilleure qui se libère n'est
 * reprise qu'après `RETURN_DRAWS` images consécutives. `null` : pas de mémoire, mémoire périmée, ou place devenue occupée.
 */
function keepMemorised(it: Slot, st: PlaceState, out: Trial): boolean {
  const mem = st.memory.spots.get(it.key)
  if (!mem || st.memory.tick - mem.seen > STALE_TICKS) return false
  evaluate(it, mem.d, mem.ring, st, out)
  if (!isFree(out)) return false
  mem.seen = st.memory.tick
  const at = trialIndex(it, mem.d, mem.ring)
  const probe = newTrial()
  if (at > 0 && betterFree(it, st, at, probe)) {
    const same = mem.better !== null && mem.better.d === probe.d && mem.better.ring === probe.ring
    mem.up = same ? mem.up + 1 : 1
    mem.better = { d: probe.d, ring: probe.ring }
    if (mem.up >= RETURN_DRAWS) {
      copyTrial(probe, out)
      remember(it, st, out)
    }
  } else {
    mem.up = 0
    mem.better = null
  }
  return true
}

/**
 * place rend la place de `it`, ou `null` quand il disparaît (omissible, sans place libre ou trop repoussé).
 * La place libre retenue à l'image précédente est gardée tant qu'elle reste libre, à n'importe quel cran, et un
 * retour vers une place meilleure se fait avec hystérésis (`RETURN_DRAWS`) : un écrit qui accompagne un pion en mouvement
 * ne saute pas d'un côté à l'autre. La mémoire n'est mise à jour que pour un écrit posé ; l'appelant ajoute la boîte
 * rendue à `st.placed`. `probe` : essai à blanc, la mémoire n'est ni lue ni écrite (savoir si une place existerait).
 */
export function placeSlot(it: Slot, st: PlaceState, probe = false): Placed | null {
  const cur = newTrial()
  if (probe) it = { ...it, slack: RETURN_MARGIN_PX * st.k }
  if (!probe && keepMemorised(it, st, cur)) return result(it, cur)
  const best = newTrial()
  let bestScore = Infinity
  let index = 0
  let found = false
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
  if (!probe) remember(it, st, best)
  return result(it, best)
}
