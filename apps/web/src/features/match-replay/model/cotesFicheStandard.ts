/**
 * cotesFicheStandard.ts — LES COTES DE LA FICHE DU JOUEUR DANS LA COLONNE DU STANDARD : la zone qui défile
 * (retour, rangée d'identité collée avec son sélecteur de joueurs, actions, sections) et le pied « Éliminations » fixé sous elle.
 *
 * La fiche remplace toute la colonne : elle reprend la marge intérieure de la colonne
 * (`COTES_COLONNE_STANDARD`, source unique) et ne redéfinit que ce qui lui est propre. La hauteur d'une
 * ligne de l'extrait est celle d'une ligne du fil (`COTES_LIGNE_FIL`, source unique).
 */

export const COTES_FICHE_STANDARD = Object.freeze({
  /** Écart entre les blocs de la zone qui défile. */
  ecartBlocsPx: 14,
  /** Marge à droite de la zone qui défile : la barre de défilement ne mord pas sur le contenu. */
  margeBarrePx: 6,
  /**
   * Marge à gauche de la zone qui défile : elle rogne ce qui dépasse son bord, donc le contour de focus du
   * nom du joueur y tient ; la marge négative égale la reprend pour que rien ne bouge.
   */
  margeFocusPx: 4,
  retour: Object.freeze({
    /** Hauteur du bouton de retour, écart entre son chevron et son texte, marge intérieure de gauche et de droite. */
    hauteurPx: 26,
    ecartPx: 6,
    margeGauchePx: 4,
    margeDroitePx: 8,
    chevronPx: 14,
    taillePx: 12,
  }),
  pied: Object.freeze({
    /** Marge intérieure au-dessus du titre (sous le filet), écart sous le titre, nombre de lignes de l'extrait. */
    margeHautePx: 10,
    ecartTitrePx: 4,
    lignes: 2,
    /** Corps du lien « Fil complet ». */
    tailleLienPx: 11,
  }),
})
