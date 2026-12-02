/**
 * clipRenderBridge.ts — CE QUE LA PAGE DE RENDU D'UN CLIP PREND À LA PAGE DE REJEU : la scène 3D, la piste sonore, le
 * document, et la pause. Un petit magasin en mémoire, écrit par `useReplayCapture` (le seul endroit où la scène à
 * l'écran, la piste du son et le document se retrouvent), lu par `ClipRenderHost`.
 *
 * POURQUOI UN MAGASIN ET PAS UNE PROPRIÉTÉ. La scène, le son et la fenêtre de lecture naissent dans `ReplayCanvas`
 * (715 lignes, sous seuil de taille) ; les passer à travers `ReplayStage` ferait grossir sept interfaces pour un
 * lecteur qui n'existe que sur la page de rendu. La page de rendu monte la MÊME toile que la page de rejeu et lit ici
 * ce qu'elle a publié : aucune seconde dérivation de l'action, des encres ni du son.
 *
 * LA PUBLICATION SUIT LA VIE DE LA TOILE : posée à son montage, retirée à son démontage (`null`). Sans toile montée,
 * aucun lecteur n'a de source.
 */
import { useEffect, useSyncExternalStore } from 'react'

import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayLocale } from '../i18n/i18n'
import type { ClipSoundTrack } from './clipAudio'
import type { Scene3dExportTarget } from './export3dFrames'

/** Ce que la toile prête à un rendu de clip. */
export interface ClipRenderSource {
  doc: ReplayDocumentReady
  locale: ReplayLocale
  /** La scène à l'écran (`null` en 2D et tant qu'elle n'est pas chargée) : sa source, sa caméra, son joueur suivi. */
  scene3d: Scene3dExportTarget | null
  /** La piste sonore du rejeu (`useReplaySound.exportTrack`) ; absente : clip muet. */
  soundTrack?: () => ClipSoundTrack
  /** Le volume réglé dans la page, que le mixage suit. */
  soundVolume: number
  /** Met la lecture en pause : le rendu n'a pas à se disputer l'horloge avec la boucle d'animation. */
  pause: () => void
}

let current: ClipRenderSource | null = null
const listeners = new Set<() => void>()

function subscribe(fn: () => void): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

/** Pose (ou retire, avec `null`) la source publiée. */
export function publishClipRenderSource(next: ClipRenderSource | null): void {
  if (current === next) return
  current = next
  for (const fn of listeners) fn()
}

/** La source publiée à cet instant (lue par la boucle d'attente de la page de rendu, hors rendu React). */
export function currentClipRenderSource(): ClipRenderSource | null {
  return current
}

/** La source publiée, et le rendu qui change avec elle. */
export function useClipRenderSource(): ClipRenderSource | null {
  return useSyncExternalStore(subscribe, currentClipRenderSource, () => null)
}

/** Publie `source` tant que la toile qui l'appelle est montée. `source` doit être mémoïsée par l'appelant. */
export function usePublishClipRenderSource(source: ClipRenderSource | null): void {
  useEffect(() => {
    publishClipRenderSource(source)
    return () => publishClipRenderSource(null)
  }, [source])
}

let clipMode = false
const modeListeners = new Set<() => void>()

function subscribeMode(fn: () => void): () => void {
  modeListeners.add(fn)
  return () => modeListeners.delete(fn)
}

/**
 * Pose le mode rendu de clip : la scène garde alors SON radar et SON fil des éliminations (un clip ressemble au jeu), et
 * la page n'affiche aucun calque de LevelUp (ni sa mini-carte 2D ni son fil). Posé par `ClipRenderHost` tant qu'il est monté.
 */
export function setClipRenderMode(on: boolean): void {
  if (clipMode === on) return
  clipMode = on
  for (const fn of modeListeners) fn()
}

/** La page rend-elle un clip ? Lue par la couche 3D pour régler l'hôte de la scène. */
export function useClipRenderMode(): boolean {
  return useSyncExternalStore(subscribeMode, () => clipMode, () => false)
}
