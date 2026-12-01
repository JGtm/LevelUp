/**
 * sceneBoundary.ts — CE QUE LA FRONTIÈRE DE LA SCÈNE FAIT AUX PISTES, AUX PROJECTILES ET AUX LANCERS, et que celle
 * de LevelUp ne fait pas.
 *
 * Jumeau de la partie correspondante de `web/src/lib/replay/replayNormalize.ts` du dépôt de la scène
 * (JGtm/installation-08, fork de llampwall/infinite-theater-3d, AGPL-3.0-only, termes additionnels de son
 * NOTICE.md). La frontière de LevelUp sert la 2D, qui ne lit ni le plein débit, ni la hauteur des projectiles, ni
 * leur accroche, ni la détonation d'un lancer sans vol : elle les laisse tels que le serveur les publie. La scène
 * les lit relus ; chaque fonction ci-dessous prend la sortie de la frontière de LevelUp et rend ce que la scène attend.
 */
import type { ReplayDocumentReady } from '@/lib/replay/replayReadyTypes'

import { decodeFullRate, decodeFullRateFlight, type RawFullRateFlight, type RawFullRateTrack } from './sceneFullRate'

/**
 * Demi-étendue, en unités du monde, des trois quanta de 16 bits de la pose d'une accroche. Le décodeur les publie
 * BRUTS ; chaque quantum est symétrique sur [-2, 2] et se lit à son milieu (mesure du dépôt de la scène).
 */
const ATTACH_POSE_HALF_RANGE = 2

/** Une accroche telle que la scène la lit : la pose en unités du monde. */
interface SceneAttach {
  fromFrame: number
  parentSlot: number
  node: number
  pose: [number, number, number]
}

/** La détonation d'un lancer sans vol (schéma 129) telle que la scène la lit. */
interface SceneDetonation {
  t: number
  x: number
  y: number
  z: number
}

/** dequantizeAttachPose : un quantum de pose (0..65535) en unités du monde, arrondi au millimètre. */
function dequantizeAttachPose(q: number): number {
  const v = ATTACH_POSE_HALF_RANGE * ((2 * (q + 0.5)) / 65536 - 1)
  return (Math.sign(v) * Math.round(Math.abs(v) * 1000)) / 1000
}

/** attachOf : l'accroche d'un projectile quand tous ses champs sont là, sinon absente ; la pose est déquantifiée. */
function attachOf(raw: unknown): SceneAttach | undefined {
  const a = raw as Partial<SceneAttach> | null | undefined
  if (!a || !Number.isFinite(a.fromFrame) || !Number.isFinite(a.parentSlot) || !Number.isFinite(a.node)) return undefined
  if (!Array.isArray(a.pose) || a.pose.length !== 3 || !a.pose.every(Number.isFinite)) return undefined
  const [x, y, z] = a.pose.map(dequantizeAttachPose)
  return { fromFrame: a.fromFrame as number, parentSlot: a.parentSlot as number, node: a.node as number, pose: [x, y, z] }
}

/** detonationOf : la détonation d'un lancer quand ses quatre champs sont là, sinon absente. */
function detonationOf(raw: unknown): SceneDetonation | undefined {
  const d = raw as Partial<SceneDetonation> | null | undefined
  if (!d || ![d.t, d.x, d.y, d.z].every(Number.isFinite)) return undefined
  return { t: d.t as number, x: d.x as number, y: d.y as number, z: d.z as number }
}

/**
 * sceneTracks : les pistes avec leur plein débit relu. Sans `frameIntervalMs` (artefact antérieur au schéma 109) le
 * plein débit brut est retiré : la scène retombe sur la grille, jamais sur des colonnes différentielles lues comme absolues.
 */
export function sceneTracks(tracks: ReplayDocumentReady['tracks'], frameIntervalMs: number | undefined): ReplayDocumentReady['tracks'] {
  return tracks.map((track) => {
    const { fullRate, ...rest } = track as typeof track & { fullRate?: RawFullRateTrack }
    return fullRate && frameIntervalMs ? { ...rest, fullRate: decodeFullRate(fullRate, frameIntervalMs) } : rest
  }) as ReplayDocumentReady['tracks']
}

/**
 * sceneProjectiles : les projectiles avec leur vol au débit du film relu, leur hauteur gardée seulement quand elle
 * suit `p` point pour point (sinon la scène l'estime), et leur accroche déquantifiée.
 */
export function sceneProjectiles(
  projectiles: ReplayDocumentReady['projectiles'],
  frameIntervalMs: number | undefined,
): ReplayDocumentReady['projectiles'] {
  return projectiles.map((pr) => {
    const { fullRate, attach, z, ...rest } = pr as typeof pr & { fullRate?: RawFullRateFlight; attach?: unknown; z?: number[] | null }
    return {
      ...rest,
      z: z && z.length === pr.p.length ? z : undefined,
      ...(fullRate && frameIntervalMs ? { fullRate: decodeFullRateFlight(fullRate, frameIntervalMs) } : {}),
      attach: attachOf(attach),
    }
  }) as unknown as ReplayDocumentReady['projectiles']
}

/** sceneGrenades : les lancers dont la détonation (schéma 129) n'est gardée que complète. */
export function sceneGrenades(grenades: ReplayDocumentReady['grenades']): ReplayDocumentReady['grenades'] {
  return grenades.map((g) => {
    const { deto, ...rest } = g as typeof g & { deto?: unknown }
    const detonation = detonationOf(deto)
    return (detonation ? { ...rest, deto: detonation } : rest) as typeof g
  })
}
