/**
 * cotesFilPlan.ts — LES COTES DU FIL DES ÉLIMINATIONS POSÉ SUR LE PLAN (Cinéma, 2D et 3D) : son nombre de
 * lignes, sa largeur, sa marge gauche, la hauteur de ses lignes, sa couche et l'estompage de ses lignes les plus
 * anciennes. Source unique : le rendu (`ReplayFeedOverlay`), la règle d'estompage (`planFeed.ts`) et la règle de
 * place (`stageOverlayLayout.ts`) les lisent ici, jamais un nombre répété. Les colonnes sont celles de la ligne
 * du fil (`cotesFeedLine.ts`).
 *
 * L'INTERLIGNE EST LA MOITIÉ DE CELUI DE LA COLONNE. Une ligne de la colonne fait 28 px pour 16 px de texte : 12 px
 * de vide entre deux textes. Sur le plan le vide est de 6 px, donc une ligne de 22 px.
 */
import { COTES_LIGNE_FIL } from './cotesFeedLine'

/** La hauteur du texte d'une ligne : l'interligne d'un corps `text-xs` (1 rem). */
const TEXTE_LIGNE_PX = 16
/** Le vide entre deux textes dans la colonne du fil. */
const INTERLIGNE_COLONNE_PX = COTES_LIGNE_FIL.hauteurPx - TEXTE_LIGNE_PX
/** Le vide entre deux textes sur le plan : la moitié. */
const INTERLIGNE_PLAN_PX = INTERLIGNE_COLONNE_PX / 2
const LIGNES = 5
const LIGNE_HAUTEUR_PX = TEXTE_LIGNE_PX + INTERLIGNE_PLAN_PX

export const COTES_FIL_PLAN = Object.freeze({
  /** Nombre de lignes affichées au plus : les dernières éliminations passées. */
  lignes: LIGNES,
  /** Largeur du fil, bord à bord. */
  largeurPx: 350,
  /** Distance du bord gauche de la boîte du plan (la toile en 2D, la scène en 3D). */
  margeGauchePx: 16,
  /** Vide entre deux lignes. */
  interlignePx: INTERLIGNE_PLAN_PX,
  /** Hauteur d'une ligne posée sur le plan. */
  ligneHauteurPx: LIGNE_HAUTEUR_PX,
  /** Hauteur du fil plein : c'est la plus grande qu'il prenne. */
  hauteurMaxPx: LIGNES * LIGNE_HAUTEUR_PX,
  /**
   * Couche du fil : sous les surcouches de la carte (écran de fin, message inter-manche, compte à rebours de
   * la bombe, toutes à la couche 10) et au-dessus de la toile.
   */
  couche: 2,
  /**
   * Opacité des deux lignes les plus anciennes quand le fil est plein, de la plus ancienne à la suivante. Un
   * fil de moins de `lignes` lignes n'estompe rien : aucune ligne n'est encore sur le point de sortir.
   */
  estompage: Object.freeze([0.7, 0.85]),
})
