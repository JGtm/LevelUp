/**
 * Seuils d'affichage de la barre repliée du match, lus sur la largeur de la page (conteneur `page`) et non
 * sur celle de la fenêtre : la barre n'a qu'une ligne, ses éléments se retirent dans l'ordre où ils servent
 * le moins quand la place manque, au lieu de se recouvrir.
 *
 * Mesures (barre avec navigation, français) : navigation, boutons et marges prennent environ 390 px ; résultat,
 * performance et mainmise, 422 px, jamais masqués ; le rang sans jauge, 155 px ; séparateurs et jauge, 34 et
 * 60 px ; le titre, tout ce qui reste au-delà. Les seuils sont en rem (Tailwind ordonne ses requêtes de
 * conteneur par valeur numérique, une seconde unité les classerait de travers).
 */

/** Rang : à partir de 62 rem (992 px), sinon il passerait sous les boutons. */
export const FOLDED_BAR_RANK_CLASS = 'hidden @min-[62rem]/page:flex'

/** Séparateurs et jauge du rang : à partir de 68 rem (1 088 px). */
export const FOLDED_BAR_SEPARATOR_CLASS = 'hidden @min-[68rem]/page:block'
export const FOLDED_BAR_GAUGE_CLASS = 'hidden @min-[68rem]/page:flex'

/** Titre et rappel : à partir de 75 rem (1 200 px), où il garde de quoi s'écrire. */
export const FOLDED_BAR_TITLE_CLASS = 'hidden @min-[75rem]/page:flex'
