/**
 * replayFrame.ts — LES DEUX CADRES DE LA PAGE DU REJEU et leurs transitions. Logique pure, sans
 * React, sans DOM, sans lecture de touche (replayFrame.test.ts).
 *
 * DEUX MANIÈRES DE REGARDER LE MÊME LECTEUR :
 *  - `standard` : la page à largeur bornée, dans l'application ;
 *  - `cinema`   : le lecteur recouvre la fenêtre du navigateur, sans la navigation de l'application
 *    et SANS plein écran système.
 * Le plein écran du système n'est pas un cadre : il s'ajoute à l'un ou à l'autre et vit hors de ce
 * module.
 *
 * UNE MANIÈRE, PAS UN ENDROIT. L'état naît `standard` à chaque montage de la page ; rien n'est
 * mémorisé ni porté par l'URL.
 *
 * DES ÉVÉNEMENTS DÉJÀ NOMMÉS. Le module ne lit aucune touche : l'appelant traduit la frappe ou le
 * clic en `ReplayFrameEvent`. C'est lui, et non ce module, qui décide quelle couche ouverte
 * (fiche, menu, tiroir) reçoit d'abord la sortie.
 *
 * LA SORTIE RENVOIE AU STANDARD. La bascule Cinéma entre dans le Cinéma ou en sort ; la sortie
 * (Échap, « Quitter ») n'a aucun effet dans le Standard.
 *
 * PENDANT UN EXPORT VIDÉO, AUCUNE BASCULE. Le clip se dessine à son propre format : changer de
 * cadre en cours d'export changerait la toile qui le produit. La bascule est ignorée. La sortie
 * du Cinéma reste admise : elle ne touche pas le clip.
 */

/** Les deux cadres de la page. */
export type ReplayFrame = 'standard' | 'cinema'

/** L'état : le cadre affiché. */
export interface ReplayFrameState {
  readonly frame: ReplayFrame
}

const STANDARD: ReplayFrameState = { frame: 'standard' }
const CINEMA: ReplayFrameState = { frame: 'cinema' }

/** L'état de départ de chaque montage de la page. */
export const INITIAL_REPLAY_FRAME: ReplayFrameState = STANDARD

/** Les événements nommés que la page ou les raccourcis envoient. */
export type ReplayFrameEvent =
  /** Touche F ou icône Cinéma : `standard` et `cinema` s'échangent. */
  | { type: 'toggleCinema' }
  /** Échap ou « Quitter » : ne fait quelque chose que dans le Cinéma, d'où il rend le Standard. */
  | { type: 'exit' }

/** Ce que le réducteur doit savoir du dehors. */
export interface ReplayFrameContext {
  /** Un export vidéo tient la toile : la bascule est ignorée. */
  readonly exportActive: boolean
}

/**
 * reduceReplayFrame applique un événement à l'état. Un événement sans effet (sortie hors Cinéma,
 * bascule pendant un export) rend le MÊME objet, pour ne réveiller personne.
 */
export function reduceReplayFrame(
  state: ReplayFrameState,
  event: ReplayFrameEvent,
  context: ReplayFrameContext,
): ReplayFrameState {
  switch (event.type) {
    case 'toggleCinema':
      if (context.exportActive) return state
      return state.frame === 'cinema' ? STANDARD : CINEMA
    case 'exit':
      return state.frame === 'cinema' ? STANDARD : state
  }
}

/**
 * Ce cadre montre-t-il la navigation de l'application (en-tête, fil d'Ariane, languettes) ?
 * Seul le Standard la montre : le Cinéma la recouvre.
 */
export function showsAppNavigation(frame: ReplayFrame): boolean {
  return frame === 'standard'
}

/**
 * Ce cadre utilise-t-il la barre de lecture d'une ligne ? Le Standard garde la zone de lecture
 * d'aujourd'hui ; le Cinéma prend la barre compacte.
 */
export function usesCompactBar(frame: ReplayFrame): boolean {
  return frame !== 'standard'
}

/**
 * Ce cadre peut-il poser la rangée de fiches (un camp, le score, l'autre camp) au-dessus du plan ?
 * Le Cinéma ; le Standard a sa colonne d'équipes. Que la rangée TIENNE (deux camps, places, largeur)
 * est une autre question (`rowLayout`).
 */
export function canPlaceCardRow(frame: ReplayFrame): boolean {
  return frame !== 'standard'
}
