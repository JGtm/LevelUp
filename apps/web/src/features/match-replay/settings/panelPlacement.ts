/**
 * panelPlacement — OÙ SE POSE LE PANNEAU DES RÉGLAGES, d'après le cadre. LOGIQUE PURE : des rectangles en entrée, une
 * position en sortie (`useReplayPanelPlacement` lit le DOM et rappelle cette fonction).
 *
 *  - EN STANDARD, il se pose AU-DESSUS de la colonne (fiches et fil), le haut aligné sur celui du plan : la carte reste
 *    entièrement visible pendant qu'on règle ;
 *  - AU CINÉMA, il se pose sur le BORD DROIT du bloc, sous le bouton des réglages : la colonne n'existe pas et la carte
 *    occupe toute la largeur.
 *
 * Dans les deux cas le panneau reste DANS LE BLOC de la page (la grille du rejeu) et dans la fenêtre ; il ne recouvre
 * jamais son bouton (s'il le croise en largeur, il passe dessous) ni la barre de lecture : sa hauteur maximale est ce
 * qui reste entre son haut et le haut de la barre (ou le bas de la fenêtre), et au-delà c'est son corps qui défile,
 * jamais la page.
 */

/** La marge gardée contre chaque bord, et l'écart sous le bouton. */
const EDGE = 8
/** En dessous, un panneau n'a plus rien à montrer : son corps défile déjà. Plancher de la borne « fenêtre ». */
const MIN_HEIGHT = 240
/** Plancher quand la barre de lecture borne le panneau : plus bas, la barre serait recouverte au lieu d'être respectée. */
const MIN_HEIGHT_ABOVE_BAR = 120

export type PanelFrame = 'standard' | 'cinema'

export interface PanelPlacement {
  left: number
  top: number
  maxHeight: number
}

/**
 * Les rectangles dont la position dépend : le bouton entier, la colonne (Standard), le bloc du plan, la grille du
 * rejeu (le bloc de la page, dont le panneau ne sort pas) et l'emplacement de la barre de lecture.
 */
export interface PlacementRects {
  trigger: Pick<DOMRect, 'left' | 'right' | 'bottom'>
  column: Pick<DOMRect, 'left'> | null
  block: Pick<DOMRect, 'top'> | null
  grid: Pick<DOMRect, 'left' | 'right'> | null
  bar: Pick<DOMRect, 'top'> | null
}

export function panelPlacement(
  frame: PanelFrame,
  rects: PlacementRects,
  viewport: { width: number; height: number },
  width: number,
): PanelPlacement {
  const minLeft = Math.max(rects.grid?.left ?? 0, EDGE)
  const maxLeft = Math.max(Math.min(viewport.width - EDGE, rects.grid?.right ?? viewport.width) - width, minLeft)
  const standard = frame === 'standard' && rects.column !== null
  const wanted = standard ? (rects.column as { left: number }).left : viewport.width - width - EDGE
  const left = Math.min(Math.max(wanted, minLeft), maxLeft)
  const underButton = rects.trigger.bottom + EDGE
  const crossesButton = left < rects.trigger.right && left + width > rects.trigger.left
  const wantedTop = standard && rects.block && !crossesButton ? rects.block.top : underButton
  const limit = rects.bar?.top ?? viewport.height
  const floor = rects.bar ? MIN_HEIGHT_ABOVE_BAR : MIN_HEIGHT
  const top = Math.min(Math.max(wantedTop, EDGE), Math.max(limit - floor - EDGE, EDGE))
  return { left, top, maxHeight: Math.max(limit - top - EDGE, floor) }
}
