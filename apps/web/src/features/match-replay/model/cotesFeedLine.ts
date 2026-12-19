/**
 * cotesFeedLine.ts — LES COTES DE LA LIGNE DU FIL : la hauteur d'une ligne, ses colonnes et les tailles de
 * ce qu'elles portent. Source unique : le rendu (grille de la ligne d'élimination, gouttière d'instant des
 * autres formes, pictogrammes) et la classe de rangée (`feedRow.ts`, dont un test tient l'accord) les lisent
 * ici, jamais un nombre répété dans le JSX.
 *
 * L'ordre des colonnes d'une ligne d'élimination est : instant, lieu de la victime, tueur, arme (suivie des
 * marques de tir à la tête et de frag parfait), victime, puis les médailles. La colonne du lieu n'existe que
 * si la carte a des zones nommées ; celle des médailles que si une ligne du match en porte. Instant, lieu,
 * arme et médailles ont une largeur fixe ; le tueur et la victime se partagent le reste, au prorata du plus
 * long nom de chacun dans le match (`feedGridShape.ts`) : un nom n'est tronqué que si la place manque.
 */

export const COTES_LIGNE_FIL = Object.freeze({
  /** Hauteur d'une ligne, quelle que soit sa forme. */
  hauteurPx: 28,
  /** Écart entre deux colonnes (et entre deux éléments d'une ligne d'une autre forme). */
  ecartPx: 5,
  /** Corps du texte secondaire : instant et lieu. */
  tailleSecondairePx: 11.5,
  colonnes: Object.freeze({
    instantPx: 30,
    lieuPx: 70,
    armePx: 18,
  }),
  /** Le partage du reste entre le tueur et la victime : leur poids est le plus long nom du match, borné à ces nombres de caractères. */
  noms: Object.freeze({ caracteresMin: 6, caracteresMax: 20 }),
  /** Gabarit du pictogramme d'une arme dans sa colonne. */
  arme: Object.freeze({
    largeurPx: 18,
    hauteurPx: 9,
    /** Écart entre l'icône de l'arme et chaque marque qui la suit. */
    marquesEcartPx: 2,
  }),
  medailles: Object.freeze({
    /** Côté d'un pictogramme de médaille (et d'une marque de tir à la tête ou de frag parfait). */
    pictoPx: 13,
    /** Au-delà, un « +N » dit le nombre de médailles de plus ; leurs noms sont en infobulle. */
    pictosMax: 2,
    ecartPx: 3,
    /** Corps du « +N ». */
    tailleResteDemiPx: 10,
    /** Largeur réservée au « +N » : le signe et deux chiffres au corps `tailleResteDemiPx`. */
    resteLargeurPx: 20,
    /** Largeur d'une médaille sans visuel : son texte est tronqué à cette largeur. */
    texteMaxPx: 36,
    /** Bordure et marges intérieures de la pastille d'une médaille sans visuel, de part et d'autre de son texte. */
    textePastillePx: 10,
  }),
})

/** La largeur de la colonne d'arme : l'icône, puis `marques` pictogrammes de marque (0, 1 ou 2). */
export function armeColumnPx(marques: number): number {
  const { arme, medailles } = COTES_LIGNE_FIL
  return arme.largeurPx + marques * (arme.marquesEcartPx + medailles.pictoPx)
}

/**
 * La largeur de la colonne des médailles pour une ligne qui en porte au plus `max` : deux emplacements, puis « +N » au-delà.
 * Un emplacement est un pictogramme, ou la pastille de texte d'une médaille sans visuel quand le fil en a une
 * (`sansVisuel`) : la colonne est alors assez large pour la pastille, jamais rognée.
 */
export function medailleColumnPx(max: number, sansVisuel = false): number {
  const m = COTES_LIGNE_FIL.medailles
  const shown = Math.min(max, m.pictosMax)
  const slot = sansVisuel ? m.texteMaxPx + m.textePastillePx : m.pictoPx
  const pictos = shown * slot + Math.max(shown - 1, 0) * m.ecartPx
  return max > m.pictosMax ? pictos + m.ecartPx + m.resteLargeurPx : pictos
}
