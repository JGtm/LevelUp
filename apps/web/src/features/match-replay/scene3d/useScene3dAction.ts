/**
 * useScene3dAction — l'entrée « action » de la scène, mémoïsée : le même objet tant qu'aucune de ses valeurs ne
 * change. La scène la relit à chaque mise à jour de l'hôte ; un objet neuf par rendu (150 ms en lecture) la ferait
 * recalculer sans raison. Le canevas passe ses valeurs une à une : ce hook en fait la dépendance, pas l'objet.
 */
import { useMemo } from 'react'

import type { PageAction3dInputs } from '@jgtm/infinite-theater-3d-scene'

import { pageAction3dOf } from './scene3dAction'

type ActionInput = Parameters<typeof pageAction3dOf>[0]

export function useScene3dAction(input: ActionInput): PageAction3dInputs {
  const {
    shotFx, kills, mapObjectives, allegiance, pageAllegiance, inks, show, shotHoldFrames, baseFps, deathHoldFrames,
    colorOfSlot, colorOfXuid, nameOfSlot, nameOfXuid, seatedOfXuid, locale,
  } = input
  const {
    shotFx: showShots, killFx, weaponPads, groundWeapons, groundWeaponsSpecialOnly, groundWeaponsStarting,
    placements, vehicles, modeObjectives, flagCarries, vipCrown, bombCarrier,
  } = show
  return useMemo(
    () =>
      pageAction3dOf({
        shotFx, kills, mapObjectives, allegiance, pageAllegiance, inks, shotHoldFrames, baseFps, deathHoldFrames,
        colorOfSlot, colorOfXuid, nameOfSlot, nameOfXuid, seatedOfXuid, locale,
        show: {
          shotFx: showShots, killFx, weaponPads, groundWeapons, groundWeaponsSpecialOnly, groundWeaponsStarting,
          placements, vehicles, modeObjectives, flagCarries, vipCrown, bombCarrier,
        },
      }),
    [
      shotFx, kills, mapObjectives, allegiance, pageAllegiance, inks, shotHoldFrames, baseFps, deathHoldFrames,
      colorOfSlot, colorOfXuid, nameOfSlot, nameOfXuid, seatedOfXuid, locale,
      showShots, killFx, weaponPads, groundWeapons, groundWeaponsSpecialOnly, groundWeaponsStarting,
      placements, vehicles, modeObjectives, flagCarries, vipCrown, bombCarrier,
    ],
  )
}
