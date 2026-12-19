/**
 * useFeedGridShape — LA FORME DE GRILLE des lignes d'élimination d'un fil, calculée UNE fois par fil et par
 * carte (`feedGridShapeOf`), jamais pendant la lecture : les colonnes d'un fil ne bougent pas quand une ligne
 * arrive. `entries` est le fil ENTIER du match, pas les lignes visibles ; `zoneOf` absent = la carte n'a aucune
 * zone nommée, donc pas de colonne du lieu. `onPlan` : la forme posée sur le plan, sans marques ni médailles.
 */
import { useMemo } from 'react'

import { feedGridShapeOf, type FeedGridShape } from '../model/feedGridShape'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import type { FeedZoneOf } from './useFeedZones'

export function useFeedGridShape(
  entries: readonly ReplayFeedEntry[],
  xuidMeta: ReadonlyMap<string, { gamertag: string }>,
  zoneOf: FeedZoneOf | undefined,
  onPlan = false,
): FeedGridShape {
  const withZones = zoneOf !== undefined
  return useMemo(
    () =>
      feedGridShapeOf(entries, {
        lieu: withZones,
        avecMarques: !onPlan,
        avecMedailles: !onPlan,
        gamertagOf: (xuid) => xuidMeta.get(xuid)?.gamertag,
      }),
    [entries, xuidMeta, withZones, onPlan],
  )
}
