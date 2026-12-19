/**
 * minimapFrame — LE CADRAGE DE LA MINI-CARTE du rejeu 3D, en logique pure.
 *
 * La mini-carte est la toile 2D réduite dans un coin de la vue 3D. Elle ne montre pas ce que la 2D montre : elle
 * se centre sur le joueur que la caméra de la scène suit et ne montre que la portée de SON radar — le plus petit
 * demi-côté de la fenêtre vaut la portée, donc le cercle entier du radar est visible. Sans joueur suivi (ou sans position), ou sans portée connue, elle montre la carte
 * entière : jamais un rayon deviné.
 *
 * LE CADRAGE DE LA 2D N'EST PAS TOUCHÉ. Ce module ne rend qu'une fenêtre (des bornes) ; `useReplayView` la pose à
 * la place de celle que le zoom de l'utilisateur donne, sans écrire dans l'état du zoom — l'utilisateur retrouve sa
 * vue telle qu'il l'avait laissée.
 *
 * L'ORIENTATION EST CELLE DE LA CARTE : la fenêtre se lit dans le repère de la carte tournée (celui du cadre), où le
 * joueur est porté par la même rotation que le dessin. La carte ne tourne pas avec le joueur.
 */
import type { ReplayBounds } from '@/lib/api/types'
import { metersToGameUnits } from '@/lib/formatters/distance'
import { orientAbout, type ViewOrientation } from '@/lib/replay/orientation'

import { sceneCenter, visibleBounds, type XY } from '../../../lib/replay/replayLogic'

/** Ce que la mini-carte sait du joueur suivi : où il est (monde), et la portée de son radar en unités du jeu. */
export interface MinimapRadar {
  /** La position du joueur suivi dans le repère du monde ; `null` = aucun joueur suivi, ou position inconnue. */
  at: XY | null
  /** La portée du radar en unités du jeu ; `null` = inconnue. */
  radiusUnits: number | null
}

/**
 * radarRadiusUnits convertit la portée du radar (vrais mètres, telle que l'API la sert) en unités du jeu, le repère
 * des positions du rejeu. Une portée absente ou inexploitable (nulle, négative, non finie) est une portée INCONNUE.
 */
export function radarRadiusUnits(radarRangeM: number | null | undefined): number | null {
  if (radarRangeM == null || !Number.isFinite(radarRangeM) || radarRangeM <= 0) return null
  return metersToGameUnits(radarRangeM)
}

/**
 * minimapBounds rend la fenêtre de la mini-carte, dans le repère de la carte tournée. `frame` est le cadre de la
 * toile (la scène tournée élargie à sa forme) ; `orient` l'orientation de la carte (`undefined` = non tournée).
 *
 * La fenêtre est centrée sur le joueur SANS être ramenée dans la carte : près d'un bord, le joueur reste au centre,
 * comme sur un radar. Elle a la forme du cadre : son plus petit côté vaut deux fois la portée (le cercle du radar y
 * tient entier), l'autre côté suit les proportions du cadre. Une portée dont le diamètre couvre déjà le plus petit côté
 * du cadre ne cadre rien de plus près que la carte : la carte entière.
 */
export function minimapBounds(frame: ReplayBounds, orient: ViewOrientation | undefined, radar: MinimapRadar): ReplayBounds {
  const whole = () => {
    const c = sceneCenter(frame)
    return visibleBounds(frame, 1, c.x, c.y)
  }
  const { at, radiusUnits } = radar
  const width = frame.maxX - frame.minX
  const height = frame.maxY - frame.minY
  if (!at || radiusUnits === null || !(radiusUnits > 0) || !Number.isFinite(radiusUnits)) return whole()
  const smallest = Math.min(width, height)
  if (!(smallest > 0) || radiusUnits * 2 >= smallest) return whole()
  const c = orient ? orientAbout(at, orient.turns, orient.pivot) : at
  const halfW = (radiusUnits * width) / smallest
  const halfH = (radiusUnits * height) / smallest
  return { minX: c.x - halfW, maxX: c.x + halfW, minY: c.y - halfH, maxY: c.y + halfH, minZ: frame.minZ, maxZ: frame.maxZ }
}
