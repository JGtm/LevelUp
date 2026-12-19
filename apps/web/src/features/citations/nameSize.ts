/** Longueur (en caractères) à partir de laquelle un nom de citation ne tient plus sur deux lignes à 12 px. */
const LONG_NAME_MIN_LENGTH = 28

/**
 * Classe de taille du nom d'une citation : 12 px, ou un cran de moins (11 px) pour un nom long, afin qu'il
 * tienne sur deux lignes au plus dans la largeur d'une tuile.
 */
export function citationNameSizeClass(name: string): 'text-[12px]' | 'text-3xs' {
  return name.length >= LONG_NAME_MIN_LENGTH ? 'text-3xs' : 'text-[12px]'
}
