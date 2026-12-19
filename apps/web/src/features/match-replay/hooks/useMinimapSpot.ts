/**
 * useMinimapSpot — OÙ EST LE JOUEUR SUIVI PAR LA SCÈNE 3D, pour la mini-carte : sa position à l'image montrée,
 * relue à chaque image d'écran (`useFollowSpot`), rendue en état pour que le cadrage de la toile la suive.
 *
 * LE CADRAGE DE LA 2D N'EST PAS TOUCHÉ : la position n'entre pas dans le zoom de l'utilisateur, elle ne sert qu'à
 * `minimapBounds`.
 *
 * LA POSITION EST RANGÉE AVEC SON JOUEUR : changer de joueur suivi ne sert jamais la position du précédent, et un
 * joueur sans position connue donne `null` (la carte entière) — jamais une position devinée. Un joueur qui perd sa
 * position (mort depuis plus que la fenêtre après-mort) garde la dernière : la carte reste où elle est.
 */
import { useCallback, useState } from 'react'

import type { XY } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { useFollowSpot } from './useFollowSpot'

export interface MinimapSpotOptions {
  doc: ReplayDocumentReady
  /** Le joueur que la scène suit, retrouvé au roster ; `null` = aucun, ou la mini-carte n'est pas à l'écran. */
  player: ReplayPlayer | null
  /** La cellule de dessin du canvas : lue, jamais écrite. */
  frameRef: { readonly current: number }
}

export function useMinimapSpot({ doc, player, frameRef }: MinimapSpotOptions): XY | null {
  const [spot, setSpot] = useState<{ owner: string; at: XY } | null>(null)
  const onSpot = useCallback((at: XY) => player && setSpot({ owner: player.xuid, at }), [player])
  useFollowSpot({ doc, player, enabled: player !== null, frameRef, onSpot })
  return spot !== null && spot.owner === player?.xuid ? spot.at : null
}
