/**
 * ficheScroll.ts — QUAND LE FILET APPARAÎT SOUS LA RANGÉE D'IDENTITÉ : dès que la région qui défile (la colonne du Standard, ou le
 * corps de la fenêtre du Cinéma) a défilé de plus que le seuil de `COTES_FICHE_INSTANT.identite.filetApresPx`. Une seule
 * règle pour les deux conteneurs : elle ne se réécrit pas dans chacun.
 */
import { COTES_FICHE_INSTANT } from './cotesFicheInstant'

export function hasScrolled(el: Pick<HTMLElement, 'scrollTop'>): boolean {
  return el.scrollTop > COTES_FICHE_INSTANT.identite.filetApresPx
}
