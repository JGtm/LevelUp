/**
 * selectFrame — LE GESTE DU BOUTON D'UN CADRE : mener la page au cadre demandé avec les seuls
 * événements que le modèle connaît (`toggleCinema`, `exit`). Aucune transition n'est redite ici ;
 * ce module ne fait que les enchaîner.
 *
 * Pendant un export vidéo rien ne bascule (`disabled`) : le modèle l'ignore déjà pour la bascule, et
 * la sortie du Cinéma, qu'il admet, ne se demande pas par ce bouton.
 */
import type { ReplayFrameControl } from '../../hooks/useReplayFrame'
import type { ReplayFullscreen } from '../../hooks/useReplayFullscreen'
import type { ReplayFrame } from '../../model/replayFrame'

export type FrameSelector = Pick<ReplayFrameControl, 'disabled' | 'peek' | 'toggleCinema'>

export function selectFrame(control: FrameSelector, target: ReplayFrame): void {
  if (control.disabled || control.peek().frame === target) return
  control.toggleCinema()
}

/**
 * leaveCinema — LA SORTIE DU CINÉMA par un geste de l'utilisateur (le bouton « Quitter » de l'en-tête,
 * l'icône du Cinéma courant) : rend le Standard et, comme Échap, referme le plein écran du
 * système s'il est atteint. Un seul chemin pour les deux gestes : une sortie qui ne referme que le cadre
 * laisserait la page en plein écran natif sans cadre qui le motive.
 *
 * La sortie reste admise pendant un export vidéo (le modèle l'admet) ; le plein écran du système, lui, est
 * inerte alors (`fullscreen.toggle` ne fait rien si `disabled`) : le cadre se referme, le natif attend la fin.
 */
export function leaveCinema(
  control: Pick<ReplayFrameControl, 'exit'>,
  fullscreen: Pick<ReplayFullscreen, 'active' | 'toggle'>,
): void {
  control.exit()
  if (fullscreen.active) fullscreen.toggle()
}
