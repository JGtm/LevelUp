/**
 * useOpenFollow — OUVRIR LE REJEU AVEC UN JOUEUR SUIVI (`?follow=<xuid>`, lien « Voir dans le rejeu » d'un temps
 * fort). La caméra suit ce joueur, en 2D (la carte se cadre sur lui) comme en 3D (la scène reçoit `followedXuid`) :
 * le même geste que « Suivre » de la fiche (`PlayerPanel.onFollow`).
 *
 * APPLIQUÉ UNE SEULE FOIS PAR MATCH, quand le roster contient le joueur : le roster n'existe qu'une fois le document
 * lu, donc l'effet attend. Une fois appliqué, un geste de la main (zoom, déplacement) éteint le suivi et le lien ne
 * le rallume pas. `scopeKey` désigne le match : la route garde le même composant quand seul `$matchId` change, et
 * un autre match rejoue le lien.
 *
 * UN JOUEUR ABSENT DU ROSTER N'EST PAS SUIVI : jamais un joueur deviné (même règle que `followedPlayerOf`).
 */
import { useEffect, useRef } from 'react'

import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

export function useOpenFollow(
  scopeKey: string,
  followXuid: string | undefined,
  onFollow: (xuid: string | null) => void,
  players: readonly ReplayPlayer[],
): void {
  const appliedFor = useRef<string | null>(null)
  useEffect(() => {
    if (!followXuid) return
    const applied = `${scopeKey}|${followXuid}`
    if (appliedFor.current === applied) return
    if (!players.some((p) => p.xuid === followXuid)) return
    appliedFor.current = applied
    onFollow(followXuid)
  }, [scopeKey, followXuid, onFollow, players])
}
