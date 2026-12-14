/**
 * Textes du bloc « Précision » : un fichier par langue sous `i18n/`, chaque langue de `config/locales.toml` figure ici, la parité est tenue
 * par le typage `Record<Locale, PrecisionText>`. Les textes de l'aide (i) et des infobulles sont ceux
 * du plan de l'affichage de la précision (4.1 et 4.8) ; l'anglais est américain.
 *
 * Les nombres arrivent déjà formatés (`count`, `pct`) : les fonctions ne choisissent que le singulier
 * ou le pluriel, sur la valeur brute `n`.
 */
import type { Locale } from '@/lib/i18n/locale'
import type { PrecisionZoneKey } from './precisionZones.types'
import { EN_PRECISION_TEXT } from './i18n/en'
import { FR_PRECISION_TEXT } from './i18n/fr'

export interface PrecisionText {
  title: string
  /** Aide (i) : titre qui fournit les zones (Halo Infinite), titre qui ne les fournit pas (Halo 5). */
  infoZones: string
  infoNoZones: string
  shots: (count: string, n: number) => string
  hits: (count: string, n: number) => string
  matches: (count: string, n: number) => string
  weapons: (count: string, n: number) => string
  /** Groupe des armes sans rôle servi (Sessions). */
  otherRoles: string
  /** Filtre de rôle (Synthèse) : « Tous » et le nom du groupe de puces. */
  filterAll: string
  filterLabel: string
  /** Nom de la rangée « classes » de la légende. */
  classesLegend: string
  /** Nom de chaque zone (légende, infobulle de segment) ; `none` est « Sans zone ». */
  zones: Record<PrecisionZoneKey, string>
  /** Légende : « Manqué », « ≈ estimé » et « Touché » (titre sans zones) ; les zones ont `zones`. */
  legendMiss: string
  legendApprox: string
  legendHit: string
  /** Petit texte sous la valeur. */
  captionHeadShare: (pct: string) => string
  captionHeadUnknown: string
  captionNoZone: string
  /** Infobulle d'une ligne. */
  tipAccuracy: (pct: string, hits: string, approximate: boolean) => string
  tipHead: (pct: string, headHits: string) => string
  tipHeadUnknown: string
  /** Ligne des têtes d'une arme dont toutes les touches sont « sans zone » : la tête n'est pas mesurable. */
  tipHeadNoZone: string
  /** Infobulle d'un segment de la barre : titre « BR75 · Tête », puis le détail. */
  /** Nom accessible de la barre : la liste des zones et de leur part des touches. */
  ariaZones: (list: string) => string
  tipSegmentTitle: (label: string, zone: string) => string
  tipSegmentBody: (hits: string, pctOfHits: string, pctOfShots: string) => string
  /** Infobulle de la piste (manqué) : titre = libellé de la ligne. */
  tipMiss: (count: string, n: number, pctOfShots: string) => string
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
