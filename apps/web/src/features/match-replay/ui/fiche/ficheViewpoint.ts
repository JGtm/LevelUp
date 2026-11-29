/**
 * ficheViewpoint — CE QUE LA FICHE D'UN JOUEUR DIT DU POINT DE VUE : « Lire de son côté » pose ce joueur comme point de
 * vue de la page (`useReplayViewpoint`), le même geste que le menu de la frise. C'est ici, et sur la frise, que le côté de
 * lecture se prend : le menu de caméra ne propose que « Suivre ». Rien n'est recopié : la valeur est celle du menu
 * (`viewpointValueOf`), et la règle d'inertie aussi — un joueur sans ligne de tableau de score est listé mais inerte, sa
 * piste serait vide quoi qu'il arrive (cf. `model/viewpointOptions`).
 *
 * Il ne touche ni au temps, ni aux calques, ni au contrat : changer de joueur change ce qu'on voit, jamais où l'on en est.
 */
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { ReplayViewpoint } from '../../hooks/useReplayViewpoint'
import { viewpointValueOf } from '../../model/viewpointOptions'

export interface FicheViewpoint {
  /** Ce joueur est déjà le point de vue : la commande est grisée, avec son infobulle. */
  current: boolean
  /** Sans ligne de tableau de score : la commande est grisée, la raison en infobulle. */
  inert: boolean
  onTake: () => void
}

export function ficheViewpointOf(player: ReplayPlayer, viewpoint: ReplayViewpoint): FicheViewpoint {
  const value = viewpointValueOf(player)
  return {
    current: viewpoint.xuid === value,
    inert: !player.board,
    onTake: () => viewpoint.select(value),
  }
}
