/**
 * useMinimapFraming — CE QUE LA MINI-CARTE DU REJEU 3D DONNE AU CADRAGE DE LA TOILE : le joueur que la scène suit,
 * sa position à l'image montrée, et la portée de son radar en unités du jeu. `null` tant que la mini-carte n'est pas
 * à l'écran : la toile garde alors le cadrage du zoom de l'utilisateur.
 *
 * Le joueur est retrouvé au roster par le xuid que la scène suit (`Replay3dLayer.followedXuid`). Un joueur absent
 * du roster, ou sans position, donne `at: null` ; une portée absente donne `radiusUnits: null` : dans les deux cas
 * `minimapBounds` rend la carte entière.
 */
import { useMemo } from 'react'

import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { radarRadiusUnits, type MinimapRadar } from '../model/minimapFrame'
import { useMinimapSpot } from './useMinimapSpot'

export interface MinimapFramingOptions {
  doc: ReplayDocumentReady
  /** La mini-carte est-elle à l'écran (`Replay3dLayer.minimap`) ? */
  active: boolean
  /** Le joueur que la scène suit (`Replay3dLayer.followedXuid`). */
  followedXuid: string | null
  players: readonly ReplayPlayer[]
  /** La portée du radar du mode joué, en mètres (`header.radar_range_m`) ; absente = inconnue. */
  radarRangeM: number | null | undefined
  /** La cellule de dessin du canvas : lue, jamais écrite. */
  frameRef: { readonly current: number }
}

export function useMinimapFraming({ doc, active, followedXuid, players, radarRangeM, frameRef }: MinimapFramingOptions): MinimapRadar | null {
  const followed = useMemo(
    () => (active && followedXuid !== null ? (players.find((p) => p.xuid === followedXuid) ?? null) : null),
    [active, followedXuid, players],
  )
  const at = useMinimapSpot({ doc, player: followed, frameRef })
  const radiusUnits = radarRadiusUnits(radarRangeM)
  return useMemo(() => (active ? { at, radiusUnits } : null), [active, at, radiusUnits])
}
