/**
 * playerNowFrame.ts — CE QUE LE BLOC « À L'INSTANT » DÉCIDE AVANT DE DESSINER : à quelle image il lit l'inventaire d'un joueur qui
 * n'est pas en vie (`lastLifeEndFrame`), et combien de cases de grenade il garde (`grenadeSlots`).
 *
 * L'IMAGE D'INVENTAIRE D'UN JOUEUR QUI N'EST PAS EN VIE.
 *
 * Un joueur mort (ou parti) n'a plus de vie à l'image lue : les lectures d'inventaire (armes, grenades, équipement) se
 * font sur le SLOT de la vie, qui n'existe plus. Le bloc garde pourtant ses cases, éteintes : elles montrent ce que le joueur
 * portait à sa mort. Cette image est la DERNIÈRE de sa dernière vie close avant l'image lue — la même vie que celle dont
 * `playerStateAt` date la mort. Un joueur qui n'a encore eu aucune vie n'a pas d'image : le bloc ne montre pas de cases.
 *
 * Rien n'est mesuré ici : on désigne une image, les lectures existantes (`playerNowReadings`) font le reste.
 */
import type { PlayerNowReadings } from './playerNowReadings'
import { trackWindow } from '../../../lib/replay/replayLogic'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'

export function lastLifeEndFrame(player: ReplayPlayer, frame: number): number | null {
  let end: number | null = null
  for (const life of player.lives) {
    const w = trackWindow(life)
    if (w.end < frame && (end === null || w.end > end)) end = w.end
  }
  return end
}

/** Le nombre de cases de grenade : au moins deux (une vide tient la place d'un type non porté), davantage si plus de types sont portés. */
export function grenadeSlots(read: Pick<PlayerNowReadings, 'grenades'>): number {
  return Math.max(2, read.grenades.length)
}
