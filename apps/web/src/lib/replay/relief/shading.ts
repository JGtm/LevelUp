/**
 * relief/shading — LE GRIS OMBRE : la clarté suit la hauteur, l'ombrage suit la pente.
 *
 * Formule de la maquette validée (conception §6.4, D-15) : une clarté `0,36 + 0,64 × t` (`t` = la
 * hauteur ramenée à la rampe `low`..`high` du JSON), modulée par un ombrage de Lambert calculé sur
 * les hauteurs LISSEES (moyenne 5 × 5 des seuls pixels connus ET de la même surface). Le résultat est un gris
 * 0..255 par pixel ; la teinte est appliquée ensuite (`tint.ts`), une même image grise servant toutes les teintes.
 *
 * LES RUPTURES DE HAUTEUR NE SE LISSENT PAS. Un mur, une marche ou un bord de pont sépare deux surfaces : le lissage
 * ne mélange que les pixels dont la hauteur est à moins de `breakStepU` du pixel lissé, et la pente ne se lit jamais
 * à travers une rupture. Chaque structure reste un aplat, et son bord est un trait net d'UN pixel : le pixel du pied
 * (côté bas) garde `FOOT_GREY_KEEP` de sa clarté. Même parti que le rendu de terrain d'OpenSpartan Cartographer
 * (Den, MIT) — des aplats et un bord net —, écrit ici sur nos hauteurs ; la coupe par étage et les palettes n'en
 * dépendent pas.
 *
 * LUMIERE : toujours depuis le HAUT A GAUCHE DE L'ECRAN, carte tournée ou non. Une carte tournée de
 * 180° serait éclairée par le bas à droite et le relief s'inverserait à l'œil (les bosses se lisent
 * en creux). Comme l'ombrage se calcule dans le navigateur, la direction de la lumière est exprimée
 * DANS LE REPERE DE L'IMAGE pour `q` quarts de tour horaires de la carte :
 * `(−1 ; −1)`, `(−1 ; +1)`, `(+1 ; +1)`, `(+1 ; −1)` pour `q` = 0, 1, 2, 3 (x vers la droite, y vers
 * le bas). Un ombrage par orientation, mis en cache par l'appelant (`engine.ts`).
 *
 * La rotation de la carte à l'écran n'est PAS appliquée ici (`orientation.ts` la définit seul) : ce
 * module ne fait que choisir la direction de la lumière dans le repère de l'image.
 */
import { FLAG_KNOWN } from './constants'
import { boxMean, dilateBox } from './grid'
import type { QuarterTurns } from '../orientation'
import type { ReliefHeightMeta, ReliefHeights } from './types'

/** Rayon du lissage (carré 5 × 5). */
const SMOOTH_RADIUS = 2
/** Hauteur de la lumière au-dessus du plan, relative à son déplacement horizontal. */
const LIGHT_ELEVATION = 1.4
/** Clarté du bas de la rampe et part de la rampe dans la clarté. */
const GREY_BASE = 0.36
const GREY_RANGE = 0.64
/** Part de la clarté qui ne dépend pas de l'ombrage, et part qui en dépend. */
const SHADE_BASE = 0.62
const SHADE_RANGE = 0.38
/** Bornes de l'ombrage relatif au plat. */
const SHADE_MIN = 0.35
const SHADE_MAX = 1.3
/** Amplitude minimale de la rampe (unités) : une carte plate ne divise pas par zéro. */
const MIN_SPAN_U = 1
/**
 * LA RUPTURE : deux pixels voisins dont les hauteurs diffèrent de plus que `breakStepU` ne sont pas sur la même surface
 * (un mur, une marche, un bord de pont). Le seuil est la plus grande de deux valeurs : un plancher en unités (une marche
 * franchissable ne coupe rien) et une pente maximale praticable à l'échelle du fond (une rampe raide reste une surface).
 */
const BREAK_MIN_U = 0.5
const BREAK_MAX_SLOPE = 2
/** Part de la clarté gardée par le pixel du pied d'une rupture : le trait net d'un pixel au bas d'un mur. */
const FOOT_GREY_KEEP = 0.5

/** La direction de la lumière dans le repère de l'image (x vers la droite, y vers le bas). */
export interface LightDirection {
  x: number
  y: number
}

const LIGHT_BY_TURNS: Record<QuarterTurns, LightDirection> = {
  0: { x: -1, y: -1 },
  1: { x: -1, y: 1 },
  2: { x: 1, y: 1 },
  3: { x: 1, y: -1 },
}

/** lightForTurns rend la direction de la lumière dans le repère de l'image pour `turns` quarts de tour horaires. */
export function lightForTurns(turns: QuarterTurns): LightDirection {
  return LIGHT_BY_TURNS[turns]
}

/** La clarté d'une hauteur sur la rampe, 0..1 (sans ombrage) : celle d'un sol plat. */
export function heightGrey(z: number, meta: Pick<ReliefHeightMeta, 'low' | 'high'>): number {
  const span = Math.max(MIN_SPAN_U, meta.high - meta.low)
  const t = Math.min(1, Math.max(0, (z - meta.low) / span))
  return GREY_BASE + GREY_RANGE * t
}

/** Le seuil de rupture (unités) pour un fond à `mpp` unités par pixel. */
function breakStepU(mpp: number): number {
  return Math.max(BREAK_MIN_U, BREAK_MAX_SLOPE * mpp)
}

/** Les pixels qui touchent une rupture (`touch`) et ceux qui sont au pied d'un mur (`foot`). */
interface RuptureMasks {
  touch: Uint8Array
  foot: Uint8Array
}

/** Marque la paire de voisins `p`, `q` si elle est une rupture : les deux touchent, le plus bas est au pied. */
function markPair(heights: Float32Array, p: number, q: number, step: number, masks: RuptureMasks): void {
  const d = heights[q] - heights[p]
  if (Math.abs(d) <= step) return
  masks.touch[p] = 1
  masks.touch[q] = 1
  masks.foot[d > 0 ? p : q] = 1
}

/**
 * ruptureMasks dit, pour chaque pixel connu, s'il touche une rupture : `touch` (un voisin connu à plus de `step`
 * d'écart) et `foot` (un voisin connu plus haut de plus de `step` : le pixel est au pied d'un mur). Chaque paire de
 * voisins (à droite, en dessous) n'est lue qu'une fois.
 */
function ruptureMasks(image: ReliefHeights, step: number): RuptureMasks {
  const { width, height, heights, flags } = image
  const masks: RuptureMasks = { touch: new Uint8Array(width * height), foot: new Uint8Array(width * height) }
  for (let j = 0; j < height; j++) {
    for (let i = 0; i < width; i++) {
      const p = j * width + i
      if ((flags[p] & FLAG_KNOWN) === 0) continue
      if (i < width - 1 && (flags[p + 1] & FLAG_KNOWN) !== 0) markPair(heights, p, p + 1, step, masks)
      if (j < height - 1 && (flags[p + width] & FLAG_KNOWN) !== 0) markPair(heights, p, p + width, step, masks)
    }
  }
  return masks
}

/** La moyenne des pixels connus du carré autour de `p` dont la hauteur est à moins de `step` de la sienne. */
function guardedMean(image: ReliefHeights, p: number, step: number): number {
  const { width, height, heights, flags } = image
  const i0 = p % width
  const j0 = (p - i0) / width
  let sum = 0
  let count = 0
  for (let j = Math.max(0, j0 - SMOOTH_RADIUS); j <= Math.min(height - 1, j0 + SMOOTH_RADIUS); j++) {
    for (let i = Math.max(0, i0 - SMOOTH_RADIUS); i <= Math.min(width - 1, i0 + SMOOTH_RADIUS); i++) {
      const q = j * width + i
      if ((flags[q] & FLAG_KNOWN) === 0 || Math.abs(heights[q] - heights[p]) > step) continue
      sum += heights[q]
      count++
    }
  }
  return count > 0 ? sum / count : heights[p]
}

/**
 * smoothHeights lisse les hauteurs sur le carré 5 × 5 sans traverser une rupture. Loin de toute rupture le lissage est
 * la moyenne glissante de toujours (temps constant par pixel) ; seuls les pixels à moins d'un rayon d'une rupture sont
 * relus pixel par pixel, en ne gardant que leur surface.
 */
function smoothHeights(image: ReliefHeights, touch: Uint8Array, step: number): Float32Array {
  const { width, height, heights, flags } = image
  const smooth = boxMean(heights, (p) => (flags[p] & FLAG_KNOWN) !== 0, width, height, SMOOTH_RADIUS)
  const near = dilateBox(touch, width, height, SMOOTH_RADIUS)
  for (let p = 0; p < width * height; p++) {
    if (near[p] && (flags[p] & FLAG_KNOWN) !== 0) smooth[p] = guardedMean(image, p, step)
  }
  return smooth
}

/** La hauteur lissée du voisin `q` de `p`, ou celle de `p` quand `q` est inconnu ou de l'autre côté d'une rupture. */
function slopeSide(image: ReliefHeights, smooth: Float32Array, p: number, q: number, step: number): number {
  const { heights, flags } = image
  const sameSurface = (flags[q] & FLAG_KNOWN) !== 0 && Math.abs(heights[q] - heights[p]) <= step
  return sameSurface ? smooth[q] : smooth[p]
}

/**
 * shadeRelief calcule le gris ombré de chaque pixel CONNU (0 ailleurs) pour une orientation.
 * `mpp` est l'échelle du fond en unités par pixel : elle donne la pente en unités par unité.
 */
export function shadeRelief(
  image: ReliefHeights,
  meta: Pick<ReliefHeightMeta, 'low' | 'high'>,
  mpp: number,
  turns: QuarterTurns,
): Uint8Array {
  const { width, height, heights, flags } = image
  const step = breakStepU(mpp)
  const { touch, foot } = ruptureMasks(image, step)
  const smooth = smoothHeights(image, touch, step)
  const light = lightForTurns(turns)
  const norm = Math.sqrt(light.x * light.x + light.y * light.y + LIGHT_ELEVATION * LIGHT_ELEVATION)
  const flat = LIGHT_ELEVATION / norm
  const grey = new Uint8Array(width * height)
  for (let j = 0; j < height; j++) {
    for (let i = 0; i < width; i++) {
      const p = j * width + i
      if ((flags[p] & FLAG_KNOWN) === 0) continue
      const xl = i > 0 ? slopeSide(image, smooth, p, p - 1, step) : smooth[p]
      const xr = i < width - 1 ? slopeSide(image, smooth, p, p + 1, step) : smooth[p]
      const yu = j > 0 ? slopeSide(image, smooth, p, p - width, step) : smooth[p]
      const yd = j < height - 1 ? slopeSide(image, smooth, p, p + width, step) : smooth[p]
      const gx = (xr - xl) / (2 * mpp)
      const gy = (yd - yu) / (2 * mpp)
      const nn = Math.sqrt(gx * gx + gy * gy + 1)
      const lambert = Math.max(0, (-gx * light.x - gy * light.y + LIGHT_ELEVATION) / (nn * norm))
      const shade = Math.min(SHADE_MAX, Math.max(SHADE_MIN, lambert / flat))
      const value = Math.min(1, heightGrey(heights[p], meta) * (SHADE_BASE + SHADE_RANGE * shade))
      grey[p] = Math.round(value * 255 * (foot[p] ? FOOT_GREY_KEEP : 1))
    }
  }
  return grey
}
