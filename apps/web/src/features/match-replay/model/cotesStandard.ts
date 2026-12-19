/**
 * cotesStandard.ts — LES COTES DE LA PAGE DU CADRE STANDARD : la marge latérale de la page et l'en-tête
 * en trois cellules (retour et titre à gauche, bandeau de score au centre, commandes à droite), puis la
 * colonne des équipes et du fil.
 *
 * LA PAGE N'A AUCUNE LARGEUR MAXIMALE : elle prend celle de la coquille (gabarit « pleine » de la route), et
 * seule la colonne des équipes et du fil a une largeur fixe ; la carte prend tout le reste.
 *
 * La largeur de la cellule du centre n'est PAS ici : c'est celle du bandeau de score à l'emplacement
 * `entete` (`model/cotesBandeauScore.ts`), qui en reste l'unique source. Le Cinéma
 * ne lit aucune de ces cotes : il prend la largeur du corps.
 */
import { COTES_LIGNE_FIL } from './cotesFeedLine'

export const COTES_PAGE_STANDARD = Object.freeze({
  /** Marge latérale de la page, de chaque côté du contenu (celle que la coquille ajoute vient en plus). */
  margeLateralePx: 24,
  /** Hauteur de l'en-tête, et écart entre ses trois cellules. */
  enteteHauteurPx: 64,
  enteteEcartPx: 16,
} as const)

/**
 * LES COTES DE LA COLONNE du Standard, à droite de la carte (équipes puis fil) : sa largeur fixe, sa marge
 * intérieure (verticale puis latérale), l'écart entre ses deux blocs, et ce que le fil garde TOUJOURS.
 */
export const COTES_COLONNE_STANDARD = Object.freeze({
  /** Largeur de la colonne, filet compris ; la carte prend le reste de la page. */
  largeurPx: 360,
  margeVerticalePx: 12,
  margeLateralePx: 14,
  /** Écart entre le bloc des équipes et celui du fil. */
  ecartBlocsPx: 14,
  /** Nombre de lignes du fil toujours visibles : quand la place manque, ce sont les équipes qui défilent. */
  filLignesMin: 5,
  /**
   * Ce que le fil dépense avant sa première ligne : le titre (menu de filtre : deux fois 4 px de marge et une
   * ligne de 15 px) et la marge de 8 px sous lui. Le fil ne publie pas la hauteur de sa liste ; cette réserve
   * est à relire si l'on change le titre.
   */
  filEnteteReservePx: 23 + 8,
} as const)

/**
 * La hauteur minimale de la cellule du fil : sa réserve de titre, puis `filLignesMin` lignes de la hauteur
 * d'une ligne du fil (`COTES_LIGNE_FIL`, source unique).
 */
export const FIL_STANDARD_HAUTEUR_MIN_PX =
  COTES_COLONNE_STANDARD.filEnteteReservePx + COTES_COLONNE_STANDARD.filLignesMin * COTES_LIGNE_FIL.hauteurPx
