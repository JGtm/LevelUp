/**
 * lib/replay/relief — LA BIBLIOTHEQUE DU FOND « RELIEF ».
 *
 * Fonctions pures et un worker, sans branchement à l'interface. Le
 * contrat de format et les seuils sont ceux de la brique `himap` (`DonneesRelief`, `CalculeRelief`).
 *
 * Parcours d'une carte :
 *   1. `parseReliefData(json)` et `readReliefImage(blob, calibration, height)` -> `ReliefData`, `ReliefHeights` ;
 *      toute `ReliefError` = repli sur le Plan ;
 *   2. `createReliefComputer()` puis `load({ image, data })` ;
 *   3. `render({ turns, cut, base, lines, masks })` -> `ReliefFrame` (image teintée, masques, traits) ;
 *   4. le suivi du joueur ouvert (`stepFollow`) et les rangs d'étage (`floorRanks`, `snapCut`) tournent
 *      sur le fil principal, sans worker.
 */
export * from './constants'
export * from './errors'
export type * from './types'
export { parseReliefData, hasNoMesh } from './decodeData'
export { readReliefImage } from './decodeImage'

export { bearingFloor } from './floorMesh'

export { reliefRamp, rgbToCss } from './tint'

export { cutWeight } from './slice'

export { floorRanks, meshShareOf, quantizeCut } from './floors'
export type { FloorRank } from './floors'
export { FOLLOW_INITIAL, stepFollow } from './follow'
export type { FollowContext, FollowSample, FollowState } from './follow'

export type { ReliefFrame, ReliefInfo, ReliefRenderRequest } from './engine'
export { ReliefComputer, createReliefComputer } from './client'
