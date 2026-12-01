/**
 * useFollowSpot — LA BOUCLE QUI SUIT LA POSITION D'UN JOUEUR, à chaque image d'écran.
 *
 * Commune à « Suivre » de la 2D (`useReplayFollow`, qui cadre le zoom) et à la mini-carte du rejeu 3D
 * (`useMinimapSpot`, qui retient la position) : une seule lecture de « où est ce joueur à l'image montrée ».
 *
 * La cellule de dessin (`frameRef`) est la source de l'image montrée, fractionnaire en lecture ; la boucle la relit
 * à chaque image d'écran, qu'elle avance par la lecture, par un saut de frise ou pas à pas. Elle n'écrit jamais le
 * temps, et ne vit que tant que `enabled` est vrai et qu'un joueur est donné.
 *
 * UN JOUEUR IMMOBILE NE REDEMANDE RIEN : `onSpot` n'est appelé que si la position a changé depuis le dernier appel.
 * SANS POSITION (mort depuis plus que la fenêtre après-mort, lacune, avant sa première vie), `onSpot` n'est pas
 * appelé : ni saut, ni position devinée (`followLogic`).
 */
import { useEffect, useMemo, useRef } from 'react'

import { buildEmbarkedPosAt } from '../model/carrierPosition'
import { followPositionAt, sameSpot } from '../model/followLogic'
import { deathWindowFrames } from '../model/livesPosition'
import type { XY } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'

export interface FollowSpotOptions {
  doc: ReplayDocumentReady
  /** Le joueur suivi ; `null` = personne. */
  player: ReplayPlayer | null
  enabled: boolean
  /** La cellule de dessin du canvas : lue, jamais écrite. */
  frameRef: { readonly current: number }
  /** Reçoit la position (repère du monde) à chaque changement ; la dernière version est lue sans relancer la boucle. */
  onSpot: (at: XY) => void
  /** Un changement relance la boucle : la position courante est alors redemandée même si le joueur n'a pas bougé. */
  restartKey?: unknown
}

export function useFollowSpot({ doc, player, enabled, frameRef, onSpot, restartKey }: FollowSpotOptions): void {
  const embarkedAt = useMemo(() => buildEmbarkedPosAt(doc.vehicles), [doc.vehicles])
  const deathFrames = useMemo(() => deathWindowFrames(doc), [doc])
  const onSpotRef = useRef(onSpot)
  useEffect(() => {
    onSpotRef.current = onSpot
  })

  useEffect(() => {
    if (!enabled || !player) return
    let raf = 0
    let last: XY | null = null
    const step = () => {
      const at = followPositionAt(player, frameRef.current, embarkedAt, deathFrames)
      if (at && !sameSpot(at, last)) {
        last = at
        onSpotRef.current(at)
      }
      raf = requestAnimationFrame(step)
    }
    step()
    return () => cancelAnimationFrame(raf)
    // `restartKey` relance la boucle : `last` repart de zéro, donc la position courante est redemandée.
  }, [enabled, player, frameRef, embarkedAt, deathFrames, restartKey])
}
