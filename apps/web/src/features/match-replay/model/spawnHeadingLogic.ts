/**
 * spawnHeadingLogic.ts — LE CAP D'UNE APPARITION, dans l'ordre de ses trois sources. Logique PURE : la
 * goutte d'apparition d'une vie (`livesMarks`) s'oriente sur
 *
 *   1. l'axe « avant » du point d'apparition de la variante de carte, quand le départ de la vie est à
 *      moins de 2 m de ce point (`MapBackground.spawns`, servi avec le fond) : c'est la direction dans
 *      laquelle le joueur apparaît, et il couvre les vies qui n'ont aucun cap lu (apparition initiale) ;
 *   2. sinon, le premier cap lu dans les 2 s qui suivent l'apparition (`Point.h`) : une carte sans fond,
 *      sans point, ou une vie commencée hors d'un point ;
 *   3. sinon rien : la goutte reste un anneau, sans pointe.
 *
 * La lecture du cap s'arrête à la vie : les points d'une piste sont ceux d'UNE vie, jamais d'une autre.
 * Crédit : l'axe du point est celui que lit libfilmshell (Den Delimarsky, OpenSpartan, MIT) ; le serveur le
 * range dans le sidecar du fond (`cmd/mapfond-build`).
 */
import type { ReplayMapBackground } from '@/lib/api/types'

import { altitudeAt, positionAt, type XY } from '../../../lib/replay/replayLogic'
import type { ReplayCutPoint } from '../../../lib/replay/replayReadyTypes'

/** Un point d'apparition de joueur de la variante de carte : position monde et cap de son axe, en degrés. */
export type SpawnPoint = NonNullable<ReplayMapBackground['spawns']>[number]

/** Distance, en mètres, sous laquelle le départ d'une vie est celui d'un point d'apparition. */
export const SPAWN_ATTACH_RADIUS_M = 2

/** Durée, en ms, pendant laquelle le premier cap lu après l'apparition tient lieu de cap d'apparition. */
export const SPAWN_AIM_WINDOW_MS = 2000

/** La source du cap : l'axe d'un point, le cap lu, ou aucune (anneau seul). */
export type SpawnHeadingSource = 'point' | 'aim' | 'ring'

export interface SpawnHeading {
  /** Cap en degrés (même sens que `Point.h`), `null` pour l'anneau seul. */
  deg: number | null
  source: SpawnHeadingSource
}

/** Où est la vie à son apparition : le plan, et la hauteur quand elle est connue. */
export interface SpawnPlace extends XY {
  z?: number
}

/**
 * nearestSpawnPoint — le point d'apparition le plus proche de `place`, à MOINS de 2 m (la limite est
 * exclue). La distance compte la hauteur quand la vie en porte une : un point d'un autre étage n'est pas le
 * bon. `null` sans point ou sans point assez proche.
 */
export function nearestSpawnPoint(
  spawns: readonly SpawnPoint[] | null | undefined,
  place: SpawnPlace,
): SpawnPoint | null {
  let best: SpawnPoint | null = null
  let bestDist = SPAWN_ATTACH_RADIUS_M
  for (const s of spawns ?? []) {
    const dz = place.z === undefined ? 0 : place.z - s.z
    const d = Math.hypot(place.x - s.x, place.y - s.y, dz)
    if (d < bestDist) {
      best = s
      bestDist = d
    }
  }
  return best
}

/** Le premier cap lu de l'image `frame` à `frame + windowFrames` incluses ; `null` sans lecture. 0 est un cap. */
function firstAimWithin(
  points: ReplayCutPoint[],
  frame: number,
  windowFrames: number,
): number | null {
  for (const p of points) {
    if (p.t < frame) continue
    if (p.t > frame + windowFrames) return null
    if (p.h !== undefined) return p.h
  }
  return null
}

export interface SpawnHeadingInput {
  /** Les points de la vie, par image. */
  points: ReplayCutPoint[]
  /** L'image d'apparition de la vie. */
  frame: number
  /** Les points d'apparition de la carte ; absents, nuls ou vides = carte sans point. */
  spawns: readonly SpawnPoint[] | null | undefined
  /** `SPAWN_AIM_WINDOW_MS` en images du document. */
  windowFrames: number
}

/**
 * resolveSpawnHeading — le cap de l'apparition d'une vie à l'image `frame`, et d'où il vient. L'ordre est
 * celui de l'en-tête : axe du point (à moins de 2 m), premier cap lu dans la fenêtre, anneau.
 */
export function resolveSpawnHeading(i: SpawnHeadingInput): SpawnHeading {
  const pos = positionAt(i.points, i.frame)
  if (pos && i.spawns?.length) {
    const hasHeight = i.points.some((p) => p.z !== undefined)
    const z = hasHeight ? (altitudeAt(i.points, i.frame) ?? undefined) : undefined
    const point = nearestSpawnPoint(i.spawns, { x: pos.x, y: pos.y, z })
    if (point) return { deg: point.h, source: 'point' }
  }
  const aim = firstAimWithin(i.points, i.frame, i.windowFrames)
  return aim === null ? { deg: null, source: 'ring' } : { deg: aim, source: 'aim' }
}
