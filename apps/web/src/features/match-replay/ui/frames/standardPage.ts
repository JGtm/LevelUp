/**
 * standardPage — LA BOÎTE DU CADRE STANDARD, posée à l'identique sur son en-tête et sur son corps : même
 * marge latérale, donc les deux bords tombent l'un sur l'autre. Elle prend toute la largeur que la coquille
 * donne à la page (gabarit « pleine » de la route) : aucune largeur maximale, aucun centrage. Le Cinéma n'en
 * lit rien.
 */
import type { CSSProperties } from 'react'

import { COTES_PAGE_STANDARD } from '../../model/cotesStandard'

/** `w-full` : toute la largeur de la coquille. */
export const STANDARD_PAGE_CLASS = 'w-full'

export const STANDARD_PAGE_STYLE: CSSProperties = Object.freeze({
  paddingInline: COTES_PAGE_STANDARD.margeLateralePx,
})
