/**
 * scene3dAction.ts — CE QUE LA PAGE A DÉJÀ CALCULÉ POUR LA 2D ET QUE LA 3D NE RECALCULE PAS : tirs, éliminations
 * alignées sur le fil, objectifs, encres du thème, bascules de calques, résolveurs d'identité (`PageAction3dInputs`).
 *
 * UNE SEULE FABRIQUE, appelée par le canevas avec ses propres valeurs : la scène lit exactement les listes que la
 * 2D peint, jamais une seconde dérivation. Les bascules de calques valent pour les deux vues (masquer les tirs les
 * masque partout). Pur : le résultat ne change que si une entrée change.
 */
import type { Action3dShow, PageAction3dInputs } from '@jgtm/infinite-theater-3d-scene'

type Inputs = Omit<PageAction3dInputs, 'show' | 'framesPerSecond'> & {
  show: {
    shotFx: boolean
    killFx: boolean
    weaponPads: boolean
    groundWeapons: boolean
    groundWeaponsSpecialOnly: boolean
    groundWeaponsStarting: boolean
    placements: boolean
    vehicles: boolean
    modeObjectives: boolean
    flagCarries: boolean
    vipCrown: boolean
    bombCarrier: boolean
  }
  /** Cadence native du document (`useReplayTiming.baseFps`). */
  baseFps: number
}

/** Les bascules de la 2D, sous les noms que la scène attend. */
function action3dShowOf(show: Inputs['show']): Action3dShow {
  return {
    shots: show.shotFx,
    kills: show.killFx,
    weaponPads: show.weaponPads,
    groundWeapons: show.groundWeapons,
    groundWeaponsSpecialOnly: show.groundWeaponsSpecialOnly,
    groundWeaponsStarting: show.groundWeaponsStarting,
    placements: show.placements,
    vehicles: show.vehicles,
    objectives: show.modeObjectives,
    flags: show.flagCarries,
    vipCrown: show.vipCrown,
    bombCarrier: show.bombCarrier,
  }
}

/** pageAction3dOf assemble l'entrée « action » de la scène. */
export function pageAction3dOf(input: Inputs): PageAction3dInputs {
  const { show, baseFps, ...rest } = input
  return { ...rest, show: action3dShowOf(show), framesPerSecond: baseFps }
}
