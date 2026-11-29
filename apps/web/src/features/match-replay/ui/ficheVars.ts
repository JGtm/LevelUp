/**
 * ficheVars — LES COTES D'UNE FICHE, posées en variables CSS sur sa boîte.
 *
 * La feuille `styles/replay-card.css` écrit la mise en page de la fiche une seule fois pour les trois formes et lit
 * ces variables : les nombres restent dans `model/cardGabarit.ts`, la feuille n'en recopie aucun. Une variable
 * est posée par cote ; la couleur du camp (`--rc-camp`) est posée à part, par la fiche.
 */
import type { CSSProperties } from 'react'

import { COTES_FICHE_OUVERTE } from '../model/cotesFenetreFiche'
import {
  COTES_KIT,
  GABARIT_FICHE,
  LARGEUR_KIT_PX,
  PASTILLE_CAMP_PX,
  type FicheForme,
  type FicheGabarit,
} from '../model/cardGabarit'

/** Un style qui porte des variables CSS : TypeScript ne connaît pas leurs noms. */
export type StyleAvecVariables = CSSProperties & Record<`--${string}`, string | number | undefined>

const px = (n: number): string => `${n}px`

function varsOf(g: FicheGabarit): StyleAvecVariables {
  return {
    '--rc-minw': px(g.minW),
    '--rc-h': px(g.heightPx),
    '--rc-actw': px(g.actionsColW),
    '--rc-cg': px(g.colGapPx),
    '--rc-rg': px(g.rowGapPx),
    '--rc-pt': px(g.padTop),
    '--rc-pr': px(g.padRight),
    '--rc-pb': px(g.padBottom),
    '--rc-pl': px(g.padLeft),
    '--rc-nmw': px(g.nameColW),
    '--rc-kitw': px(LARGEUR_KIT_PX),
    '--rc-kdaw': px(g.kdaColW),
    '--rc-nmh': px(g.nameRowPx),
    '--rc-kith': px(g.kitRowPx),
    '--rc-bh': px(g.barsPx),
    '--rc-shh': px(g.shieldPx),
    '--rc-hph': px(g.healthPx),
    '--rc-nmf': px(g.namePx),
    '--rc-kdaf': px(g.kdaPx),
    '--rc-rspf': px(g.respawnPx),
    '--rc-seatf': px(g.seatTextPx),
    '--rc-abs': px(g.actionBtnPx),
    '--rc-abi': px(g.actionIconPx),
    '--rc-abg': px(g.actionGapPx),
    '--rc-abm': px(g.actionsMarginPx),
    '--rc-dot': px(PASTILLE_CAMP_PX),
    '--rc-w1': px(COTES_KIT.mainW),
    '--rc-w2': px(COTES_KIT.secondeW),
    '--rc-w2o': COTES_KIT.secondeOpacite,
    '--rc-grw': px(COTES_KIT.grenadeW),
    '--rc-eqw': px(COTES_KIT.equipementW),
    '--rc-obw': px(COTES_KIT.objectifW),
    '--rc-kg': px(COTES_KIT.ecartPx),
    '--rc-nbf': px(COTES_KIT.nombrePx),
    '--rc-sel-pct': `${COTES_FICHE_OUVERTE.fondPct}%`,
  }
}

/** Les variables de chaque forme, construites une fois. */
const VARS: Readonly<Record<FicheForme, StyleAvecVariables>> = Object.freeze({
  ligne: varsOf(GABARIT_FICHE.ligne),
  tuile: varsOf(GABARIT_FICHE.tuile),
  mini: varsOf(GABARIT_FICHE.mini),
})

/** Le style d'une fiche : les cotes de sa forme et la couleur de son camp (`--rc-camp`). */
export function ficheStyle(forme: FicheForme, camp: string): StyleAvecVariables {
  return { ...VARS[forme], '--rc-camp': camp }
}
