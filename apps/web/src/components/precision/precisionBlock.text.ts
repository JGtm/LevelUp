/**
 * Textes du bloc « Précision » : un fichier par langue sous `i18n/`, chaque langue de `config/locales.toml` figure ici, la parité est tenue
 * par le typage `Record<Locale, PrecisionText>`. Les textes de l'aide (i) et des infobulles sont ceux
 * du plan de l'affichage de la précision (4.1 et 4.8) ; l'anglais est américain.
 *
 * Les nombres arrivent déjà formatés (`count`, `pct`) : les fonctions ne choisissent que le singulier
 * ou le pluriel, sur la valeur brute `n`.
 */
import type { Locale } from '@/lib/i18n/locale'
import { EN_PRECISION_TEXT } from './i18n/en'
import { FR_PRECISION_TEXT } from './i18n/fr'

export interface PrecisionText {
  title: string
  allWeapons: string
  /** Aide (i) : titre qui fournit la tête (Halo Infinite), titre qui ne la fournit pas (Halo 5). */
  infoHeadCapable: string
  infoNoHead: string
  shots: (count: string, n: number) => string
  hits: (count: string, n: number) => string
  matches: (count: string, n: number) => string
  /** Légende. */
  legendHead: string
  legendBody: string
  legendMiss: string
  legendUnknown: string
  legendApprox: string
  legendHit: string
  /** Petit texte sous la valeur. */
  captionHeadShare: (pct: string) => string
  captionNoHead: string
  captionHeadUnknown: string
  /** Infobulle d'une ligne. */
  tipAccuracy: (pct: string, hits: string, approximate: boolean) => string
  tipHeadWeapon: (pct: string, headHits: string) => string
  tipHeadTotal: (pct: string, headHits: string) => string
  tipNoHead: string
  tipHeadUnknown: string
  /** Ligne grisée : à la place de la barre. */
  offNotInSession: string
  offWeaponUnused: string
  offFilmIncomplete: string
  /** Commande de tri. */
  sortBy: string
  sortShots: string
  sortAccuracy: string
  sortDescAria: string
  sortAscAria: string
  sortDescTitle: string
  sortAscTitle: string
  /** Cadre pointillé d'un match sans détail par arme (4.2). */
  noticeIncomplete: string
  noticeUnread: string
}

export const PRECISION_TEXT: Record<Locale, PrecisionText> = {
  fr: FR_PRECISION_TEXT,
  en: EN_PRECISION_TEXT,
}
