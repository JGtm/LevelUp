/**
 * Textes de la carte « Zones touchées » : un fichier par langue sous `i18n/`, chaque langue de
 * `config/locales.toml` y figure, la parité est tenue par le typage `Record<Locale, HitZonesText>`.
 * L'anglais est américain. Les nombres arrivent déjà formatés : les fonctions ne choisissent que
 * le singulier ou le pluriel, sur la valeur brute `n`.
 */
import type { Locale } from '@/lib/i18n/locale'

import type { HitZoneKey } from './spartanShape'
import { EN_HIT_ZONES_TEXT } from './i18n/en'
import { FR_HIT_ZONES_TEXT } from './i18n/fr'

export interface HitZonesText {
  title: string
  /** Aide (i) du titre. */
  info: string
  /** Nom de la liste des armes. */
  weaponList: string
  allWeapons: string
  /** « 11 208 touches » : contexte gris de l'en-tête. */
  hits: (count: string, n: number) => string
  /** Nom accessible de la figure. */
  figureAria: (weapon: string) => string
  unknownMessage: string
  noneLabel: string
  /** Infobulle de « Sans zone » : deux lignes. */
  noneTip: (pct: string, count: string) => string
  frontCaption: string
  rampLabel: string
  /** Infobulle d'une zone : nom, part des touches, touches. */
  zoneTip: (zone: string, pct: string, count: string) => string
  zoneTipUnknown: (zone: string) => string
  /** Légende des paliers : bornes déjà formatées (« 10 % »). */
  stepBelow: (edge: string) => string
  stepBetween: (from: string, to: string) => string
  stepFrom: (edge: string) => string
  zones: Record<HitZoneKey, string>
}

export const HIT_ZONES_TEXT: Record<Locale, HitZonesText> = {
  fr: FR_HIT_ZONES_TEXT,
  en: EN_HIT_ZONES_TEXT,
}
