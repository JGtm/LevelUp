/**
 * panelPlacement — OÙ SE POSE LE PANNEAU DES RÉGLAGES, d'après le cadre. LOGIQUE PURE : des rectangles en entrée, une
 * position en sortie (`useReplayPanelPlacement` lit le DOM et rappelle cette fonction).
 *
 *  - EN STANDARD, il se pose AU-DESSUS de la colonne (fiches et fil), le haut aligné sur celui du plan : la carte reste
 *    entièrement visible pendant qu'on règle ;
 *  - AU CINÉMA, il se pose sur le BORD DROIT de la fenêtre, sous le bouton des réglages : la colonne n'existe pas et la carte
 *    occupe toute la largeur.
 *
 * Dans les deux cas le panneau reste dans la fenêtre (bord et marge), et sa hauteur maximale est ce qui reste sous son haut :
 * au-delà, c'est son corps qui défile, jamais la page, et son pied n'est jamais posé sur le contenu.
 */

/** La marge gardée contre chaque bord de la fenêtre, et l'écart sous le bouton au Cinéma. */
const EDGE = 8
/** En dessous, un panneau n'a plus rien à montrer : son corps défile déjà. */
const MIN_HEIGHT = 240

export type PanelFrame = 'standard' | 'cinema'

export interface PanelPlacement {
  left: number
  top: number
  maxHeight: number
}

/** Les rectangles dont la position dépend : le bouton, la colonne (Standard) et le bloc du plan. */
export interface PlacementRects {
  trigger: Pick<DOMRect, 'bottom'>
  column: Pick<DOMRect, 'left'> | null
  block: Pick<DOMRect, 'top'> | null
}

export function panelPlacement(
  frame: PanelFrame,
  rects: PlacementRects,
  viewport: { width: number; height: number },
  width: number,
): PanelPlacement {
  const maxLeft = Math.max(viewport.width - width - EDGE, EDGE)
  const standard = frame === 'standard' && rects.column !== null
  const left = standard ? (rects.column as { left: number }).left : viewport.width - width - EDGE
  const wantedTop = standard && rects.block ? rects.block.top : rects.trigger.bottom + EDGE
  const top = Math.min(Math.max(wantedTop, EDGE), Math.max(viewport.height - MIN_HEIGHT, EDGE))
  return {
    left: Math.min(Math.max(left, EDGE), maxLeft),
    top,
    maxHeight: Math.max(viewport.height - top - EDGE, MIN_HEIGHT),
  }
}
