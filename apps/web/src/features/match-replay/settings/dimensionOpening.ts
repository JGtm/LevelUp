/**
 * dimensionOpening.ts — LA DIMENSION DEMANDÉE PAR LE LIEN (`?view=3d`), pour l'OUVERTURE seulement : un état en mémoire,
 * jamais écrit dans les préférences. Le canevas et le menu « Vue » lisent chacun leur instance de `useReplayDimension` ;
 * ce petit magasin leur donne la même valeur. Il se vide à la sortie de la page et dès que le joueur choisit au
 * segment 2D / 3D (son choix, lui, est mémorisé).
 */
import { useSyncExternalStore } from 'react'

import type { ReplayDimension } from './replayPreferences'

let opening: ReplayDimension | null = null
const listeners = new Set<() => void>()

function subscribe(fn: () => void): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

/** Pose (ou lève, avec `null`) la dimension demandée par le lien ; ne touche à aucune préférence. */
export function setDimensionOpening(next: ReplayDimension | null): void {
  if (opening === next) return
  opening = next
  for (const fn of listeners) fn()
}

/**
 * Pose la dimension demandée par le lien SANS prévenir les abonnés : pour le premier rendu de la page, avant ses effets.
 * Ce qui se monte dans ce même rendu la lit déjà ; `setDimensionOpening`, dans l'effet, prévient les autres.
 */
export function primeDimensionOpening(next: ReplayDimension): void {
  opening = next
}

/** La dimension demandée par le lien, ou `null` : la préférence mémorisée vaut. */
export function useDimensionOpening(): ReplayDimension | null {
  return useSyncExternalStore(subscribe, () => opening, () => null)
}
