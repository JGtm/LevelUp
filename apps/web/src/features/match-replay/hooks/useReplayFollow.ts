/**
 * useReplayFollow — « SUIVRE » : la carte se cadre sur un joueur à chaque image (panneau de
 * joueur, lot 4 du plan « maquettes du rejeu »).
 *
 * UNE BOUCLE D'IMAGES D'ÉCRAN, PAS UN ABONNEMENT AU TEMPS : `useFollowSpot` relit la cellule de dessin du canvas
 * (`frameRef`) à chaque image d'écran. Elle n'écrit jamais le temps — Suivre ne change que le cadrage —, et ne vit
 * que tant que Suivre est allumé : éteint, rien ne tourne.
 *
 * LE CADRAGE PASSE PAR `zoom.focusOn`, l'action du programme : elle monte au palier minimal
 * (`FOLLOW_MIN_LEVEL`) sans jamais descendre un palier déjà plus haut, et ne compte pas comme un
 * geste de la main. C'est la main, elle, qui arrête le suivi : `useReplayView` prévient la page
 * (`onManualMove`) au premier geste de zoom ou de déplacement, et la page éteint Suivre.
 *
 * UN JOUEUR IMMOBILE NE REDEMANDE RIEN, et SANS POSITION la carte reste où elle est — ni saut, ni position
 * devinée (`useFollowSpot`, `followLogic`).
 */
import { useCallback } from 'react'

import { FOLLOW_MIN_LEVEL } from '../model/followLogic'
import type { XY } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import type { QuarterTurns } from '@/lib/replay/orientation'
import { useFollowSpot } from './useFollowSpot'
import type { ReplayZoom } from './useReplayZoom'

export interface ReplayFollowOptions {
  doc: ReplayDocumentReady
  /** Le joueur suivi ; `null` = personne (le panneau est fermé ou son joueur n'est plus au roster). */
  player: ReplayPlayer | null
  /** Suivre est-il allumé ? */
  enabled: boolean
  /** La cellule de dessin du canvas : l'image montrée, fractionnaire en lecture. Lue, jamais écrite. */
  frameRef: { readonly current: number }
  zoom: ReplayZoom
  /**
   * L'orientation de la carte : un changement d'orientation ramène le zoom à la carte entière, et le
   * suivi doit alors recadrer le joueur sur sa position COURANTE sans attendre qu'il bouge. Elle ne
   * sert que de déclencheur (la conversion monde -> carte tournée est faite par le zoom).
   */
  turns?: QuarterTurns
}

export function useReplayFollow({ doc, player, enabled, frameRef, zoom, turns = 0 }: ReplayFollowOptions): void {
  const { focusOn } = zoom
  // L'action de cadrage change de visage à chaque palier : `useFollowSpot` lit la dernière, sans se relancer.
  const onSpot = useCallback((at: XY) => focusOn(at, FOLLOW_MIN_LEVEL), [focusOn])
  useFollowSpot({ doc, player, enabled, frameRef, onSpot, restartKey: turns })
}
