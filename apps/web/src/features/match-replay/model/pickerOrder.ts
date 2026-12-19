/**
 * pickerOrder.ts — L'ORDRE DU SÉLECTEUR DE JOUEURS de la fiche, sans React : les camps tels que la liste les montre, et le
 * joueur suivant ou précédent de la flèche.
 *
 *  - LES CAMPS sont ceux du film (`groupByTeam`), le camp du point de vue (alliés) en premier, l'autre ensuite ; chacun est
 *    nommé comme l'en-tête de son camp dans la colonne des équipes (`playerCampLabel`). Les joueurs dont le film tait l'équipe
 *    n'ont pas de camp : ils forment un dernier groupe SANS titre, pour que la liste montre tous les joueurs et que les flèches
 *    les atteignent.
 *  - LES FLÈCHES parcourent la liste à plat, dans l'ordre où elle s'affiche, et bouclent : après le dernier, le premier.
 *
 * Ce module ne lit ni l'image ni les compteurs : il ordonne des joueurs.
 */
import type { TeamNamingText } from '@/lib/halo/teamLabel'
import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import { groupByTeam, type ReplayPlayer } from '@/lib/replay/rosterLogic'

import { playerCampLabel } from './playerCampLabel'

export interface PickerGroup {
  /** Le désignateur du camp du film ; `null` pour les joueurs sans équipe au film. */
  team: number | null
  /** Le nom du camp ; `null` quand le film n'en donne pas (rien n'est écrit à la place). */
  label: string | null
  players: readonly ReplayPlayer[]
}

export function pickerGroups(
  players: readonly ReplayPlayer[],
  allegiance: Pick<FilmAllegiance, 'ofTeam'>,
  text: TeamNamingText,
): PickerGroup[] {
  const camps = groupByTeam(players).map<PickerGroup>((group) => ({
    team: group.team,
    label: playerCampLabel(group.players[0], players, text),
    players: group.players,
  }))
  // Le camp du point de vue d'abord ; l'ordre des désignateurs est gardé entre les autres.
  const ordered = [...camps.filter((c) => allegiance.ofTeam(c.team) === true), ...camps.filter((c) => allegiance.ofTeam(c.team) !== true)]
  const grouped = new Set(camps.flatMap((c) => c.players))
  const withoutTeam = players.filter((p) => !grouped.has(p))
  return withoutTeam.length > 0 ? [...ordered, { team: null, label: null, players: withoutTeam }] : ordered
}

/** Les joueurs à plat, dans l'ordre d'affichage de la liste. */
export function pickerOrder(groups: readonly PickerGroup[]): ReplayPlayer[] {
  return groups.flatMap((g) => g.players)
}

/**
 * Le joueur à `step` places du joueur `fromXuid` (clé de roster), en bouclant ; `null` quand la liste est vide ou que le
 * joueur n'y est pas (rien n'est deviné).
 */
export function pickerStep(order: readonly ReplayPlayer[], fromXuid: string, step: number): ReplayPlayer | null {
  const at = order.findIndex((p) => p.xuid === fromXuid)
  if (at < 0 || order.length === 0) return null
  return order[(((at + step) % order.length) + order.length) % order.length]
}
