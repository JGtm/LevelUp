/**
 * pleinCadre.logic — LA MISE EN PAGE DU PLEIN CADRE, en nombres : ce que la page réserve au plan, au rail du bouton de repli et à la
 * colonne d'analyse. Pur : aucun React, aucun DOM. Les composants lisent les MÊMES constantes pour poser leurs largeurs, et le test de
 * non-chevauchement (`pleinCadre.logic.test.ts`) lit les boîtes que cette fonction calcule : un seul endroit dit où tient chaque chose.
 *
 * LA DISPOSITION, de gauche à droite dans le cadre (qui prend toute la fenêtre, marge comprise) :
 *   - le PLAN prend ce qui reste ; il porte, dans son bandeau, le bouton des réglages et ceux du plein cadre, et, sur son fond, la
 *     légende de la chaleur (bord droit), le pavé de zoom (angle bas droit) et l'indicateur « Mise à jour… » (angle haut gauche) ;
 *   - le RAIL est une bande réservée de largeur fixe, à la frontière entre le plan et la colonne : il n'appartient ni à l'un ni à
 *     l'autre, et porte seul le bouton de repli de la colonne. Il reste en place colonne ouverte comme repliée ;
 *   - la COLONNE d'analyse (zone, rejeux, bilan, séquence), de largeur fixe, quand elle est ouverte. Elle POUSSE le plan.
 */
import { RAMPE_HAUTEUR_PX } from './cockpit.logic'

/** La largeur de la colonne d'analyse ouverte, en px. */
export const LARGEUR_COLONNE_PX = 360
/** La largeur du rail réservé au bouton de repli, en px : colonne ouverte ou repliée. */
export const LARGEUR_RAIL_PX = 24
/** La hauteur du bouton de repli, en px. */
export const HAUTEUR_POIGNEE_PX = 44
/** Le retrait du bouton de repli sous le haut du cadre, en px : il se tient à la hauteur du bandeau du plan. */
export const RETRAIT_POIGNEE_PX = 8
/** La marge du cadre contre les bords de la fenêtre (`p-3`), en px. */
export const MARGE_CADRE_PX = 12

/** Une boîte, en px, dans le repère de la fenêtre. */
export interface Boite {
  left: number
  top: number
  width: number
  height: number
}

/** Ce qui se pose SUR le plan et ne doit jamais toucher le bouton de repli : leurs boîtes, dans le repère de la fenêtre. */
export interface SurimpressionsDuPlan {
  /** La légende de la chaleur, au bord droit de la zone du plan. */
  legende: Boite
  /** Le pavé de zoom, dans l'angle bas droit du cadre du fond. */
  zoom: Boite
  /** Le bouton des réglages, à droite du bandeau du plan. */
  reglages: Boite
}

export interface DispositionDuPleinCadre {
  plan: Boite
  rail: Boite
  /** Le bouton de repli, posé dans le rail. */
  poignee: Boite
  /** La colonne d'analyse ; `null` quand elle est repliée. */
  colonne: Boite | null
  surimpressions: SurimpressionsDuPlan
}

/** Les mesures des surimpressions que le plan pose (légende, pavé de zoom, bouton des réglages), en px. */
const LEGENDE_LARGEUR_PX = 82
const ZOOM_LARGEUR_PX = 88
const ZOOM_HAUTEUR_PX = 64
const ZOOM_RETRAIT_PX = 12
const REGLAGES_COTE_PX = 32
const BANDEAU_HAUTEUR_PX = 48
const ZONE_MARGE_PX = 12
const ZONE_MARGE_LEGENDE_PX = 90

/**
 * boitesDuPleinCadre : où tiennent le plan, le rail, le bouton de repli, la colonne et les surimpressions du plan, pour une fenêtre
 * de `fenetre` px, colonne ouverte ou repliée.
 */
export function boitesDuPleinCadre(fenetre: { largeur: number; hauteur: number }, colonneOuverte: boolean): DispositionDuPleinCadre {
  const interieur: Boite = {
    left: MARGE_CADRE_PX,
    top: MARGE_CADRE_PX,
    width: Math.max(fenetre.largeur - 2 * MARGE_CADRE_PX, 0),
    height: Math.max(fenetre.hauteur - 2 * MARGE_CADRE_PX, 0),
  }
  const largeurColonne = colonneOuverte ? LARGEUR_COLONNE_PX : 0
  const droite = interieur.left + interieur.width
  const rail: Boite = { left: droite - largeurColonne - LARGEUR_RAIL_PX, top: interieur.top, width: LARGEUR_RAIL_PX, height: interieur.height }
  const plan: Boite = { left: interieur.left, top: interieur.top, width: Math.max(rail.left - interieur.left, 0), height: interieur.height }
  const colonne = colonneOuverte ? { left: droite - largeurColonne, top: interieur.top, width: largeurColonne, height: interieur.height } : null
  const poignee: Boite = { left: rail.left, top: rail.top + RETRAIT_POIGNEE_PX, width: LARGEUR_RAIL_PX, height: HAUTEUR_POIGNEE_PX }

  const zoneDroite = plan.left + plan.width - ZONE_MARGE_PX
  const milieu = plan.top + BANDEAU_HAUTEUR_PX + (plan.height - BANDEAU_HAUTEUR_PX) / 2
  const cadreDroite = zoneDroite - ZONE_MARGE_LEGENDE_PX
  const surimpressions: SurimpressionsDuPlan = {
    legende: { left: zoneDroite - LEGENDE_LARGEUR_PX, top: milieu - RAMPE_HAUTEUR_PX / 2, width: LEGENDE_LARGEUR_PX, height: RAMPE_HAUTEUR_PX },
    zoom: {
      left: cadreDroite - ZOOM_RETRAIT_PX - ZOOM_LARGEUR_PX,
      top: plan.top + plan.height - ZOOM_RETRAIT_PX - ZOOM_HAUTEUR_PX,
      width: ZOOM_LARGEUR_PX,
      height: ZOOM_HAUTEUR_PX,
    },
    reglages: {
      left: plan.left + plan.width - ZONE_MARGE_PX - REGLAGES_COTE_PX,
      top: plan.top + (BANDEAU_HAUTEUR_PX - REGLAGES_COTE_PX) / 2,
      width: REGLAGES_COTE_PX,
      height: REGLAGES_COTE_PX,
    },
  }
  return { plan, rail, poignee, colonne, surimpressions }
}
