/**
 * transportBarLogic — DEUX DÉCISIONS PURES DE LA BARRE DE LECTURE D'UNE LIGNE (Cinéma) : sur
 * combien de lignes elle se range, et sous quelle forme elle se montre au Cinéma. Pas de React, pas de DOM :
 * le composant mesure et écoute, ces fonctions décident (`transportBarLogic.test.ts`).
 *
 * LES LIGNES. La barre tient sur UNE ligne tant que la frise y garde sa largeur minimale ; sinon la frise passe
 * seule sur la première ligne, toute la largeur, et les commandes sur la seconde. La frise ne descend jamais sous
 * `friseLargeurMinPx` : c'est le critère du passage sur deux lignes, pas une valeur qu'elle atteindrait ensuite.
 * Une marge de bascule (`MARGE_BASCULE_PX`, celle des dispositions de la rangée) évite le battement : on quitte
 * la ligne unique dès que la largeur requise manque, on n'y revient qu'avec la marge en plus.
 *
 * LA FORME. Au Cinéma, la barre est posée sur le bas du plan (surimpression) et FINE pendant la lecture. Elle est
 * PLEINE dès qu'on s'en sert : pause, survol, focus clavier, geste récent (une touche, un survol tout juste quitté).
 * Hors Cinéma, elle reste fixe, dans le bloc, et pleine.
 */
import { COTES_BARRE_COMPACTE as C } from './cotesBarreCompacte'
import type { ReplayFrame } from './replayFrame'
import { MARGE_BASCULE_PX } from './rowLayout'

/** Le nombre de lignes de la barre. */
export type BarLines = 1 | 2

/** Ce que la règle des lignes lit : la largeur de la barre et celle de chaque groupe de commandes hors frise. */
export interface BarLinesInput {
  /** La largeur utile de la barre, marges comprises ; 0 tant qu'elle n'est pas mesurée. */
  availableWidth: number
  /** La largeur de chaque groupe de commandes visible, hors frise, avec ses marges propres. */
  groupWidths: readonly number[]
}

/**
 * requiredWidthOneLine rend la largeur minimale pour tenir sur une ligne : les groupes, un écart entre deux
 * éléments (la frise est un élément : autant d'écarts que de groupes), les deux marges de la barre, et la frise à sa
 * largeur minimale avec ses deux marges.
 */
export function requiredWidthOneLine(groupWidths: readonly number[]): number {
  const groups = groupWidths.reduce((sum, w) => sum + w, 0)
  return groups + C.ecartPx * groupWidths.length + 2 * C.margeXPx + C.friseLargeurMinPx + 2 * C.friseMargePx
}

/**
 * barLines est LE CHOIX, avec la décision précédente en mémoire (`null` = aucune). Une largeur ou des groupes pas
 * encore mesurés donnent une ligne. Sur une ligne, on la garde tant que la largeur requise tient ; sur deux, on ne
 * revient à une ligne qu'à la largeur requise plus `MARGE_BASCULE_PX`. Pure : même entrée et même précédente,
 * même réponse.
 */
export function barLines(input: BarLinesInput, previous: BarLines | null): BarLines {
  if (input.availableWidth <= 0 || input.groupWidths.length === 0) return 1
  const required = requiredWidthOneLine(input.groupWidths)
  if (previous === 2) return input.availableWidth >= required + MARGE_BASCULE_PX ? 1 : 2
  return input.availableWidth >= required ? 1 : 2
}

/** La forme de la barre : la forme fine n'existe qu'en surimpression. */
export type BarForm = 'fine' | 'pleine'

/** overlaysTransportBar dit si la barre est posée SUR le plan : au Cinéma, toujours ; en Standard, elle est dans le bloc. */
export function overlaysTransportBar(frame: ReplayFrame): boolean {
  return frame === 'cinema'
}

/**
 * LA PLACE DE LA BARRE par rapport au bloc du plan : `in-block` (Standard : la barre complète est dans le bloc,
 * que le cadre pose autour de la carte et de sa colonne) ou `overlay` (Cinéma : posée sur le bas du plan).
 */
export type BarPlacement = 'in-block' | 'overlay'

/** barPlacement décide de la place de la barre : sur le plan au Cinéma, dans le bloc en Standard. */
export function barPlacement(frame: ReplayFrame): BarPlacement {
  return overlaysTransportBar(frame) ? 'overlay' : 'in-block'
}

/** Le liseré d'un pixel du cadre du plan, sous la barre posée en surimpression (`bottom-px` de `ReplayCanvasBlock`). */
const BAR_FRAME_EDGE_PX = 1

/**
 * barReservePx rend la hauteur du bas du plan que la barre posée dessus peut cacher : les calques du bas (mini-carte de la
 * 3D, légende de la probabilité de réapparition, fil des éliminations) se posent au-dessus. Dans le bloc (Standard) la barre est sous
 * le plan : 0. En surimpression (Cinéma) : la hauteur de la barre PLEINE (une ligne : `barreHauteurPx` ; deux : la hauteur
 * mesurée de la rangée, jamais moins), plus le liseré d'un pixel du cadre sous elle. La forme fine, plus basse, ne compte
 * pas : une place qui changerait au survol ferait sauter les calques à chaque passage du pointeur.
 */
export function barReservePx(placement: BarPlacement, lines: BarLines, rowHeight: number): number {
  if (placement === 'in-block') return 0
  const fullBar = lines === 1 ? C.barreHauteurPx : Math.max(rowHeight, C.barreHauteurPx)
  return fullBar + BAR_FRAME_EDGE_PX
}

/** Ce que la règle de forme lit : le cadre, la lecture, et ce que l'utilisateur fait de la barre. */
export interface BarFormInput {
  frame: ReplayFrame
  /** La lecture tourne (faux = pause). */
  playing: boolean
  /** Le pointeur est sur la barre. */
  hovered: boolean
  /** Un élément de la barre a le focus du clavier. */
  focused: boolean
  /** Un geste est récent : une touche, ou un survol quitté depuis moins de `fineRetenuMs`. */
  recentGesture: boolean
}

/**
 * barForm est LA RÈGLE DE FORME : fine seulement en surimpression, en lecture, sans survol, sans focus clavier et
 * sans geste récent. Toute autre situation rend la barre pleine, et un élément qui a le focus n'est donc jamais
 * dans une barre réduite.
 */
export function barForm(input: BarFormInput): BarForm {
  if (!overlaysTransportBar(input.frame)) return 'pleine'
  const inUse = !input.playing || input.hovered || input.focused || input.recentGesture
  return inUse ? 'pleine' : 'fine'
}
