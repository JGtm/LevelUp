/**
 * Textes de la carte « Précision » des Séries temporelles (plan de l'affichage de la précision, 4.6).
 * Chaque langue de `config/locales.toml` figure ici : la parité est tenue par le typage. Les textes de
 * l'infobulle d'un point sont ceux du bloc « Précision » (`PRECISION_TEXT`). L'anglais est américain.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface PrecisionSeriesText {
  /** Nom accessible de la liste d'armes. */
  weaponList: string
  /** Légende : la courbe de la part des têtes (la précision reprend le titre du bloc). */
  legendHeadShare: string
  /** Arme jamais utilisée sur la période : pas de courbe. */
  weaponUnused: string
  /** Arme sans tir à la tête : texte sous le graphique. */
  noHeadShare: string
  /** La série de l'arme choisie n'a pas pu être chargée. */
  loadError: string
}

export const PRECISION_SERIES_TEXT: Record<Locale, PrecisionSeriesText> = {
  fr: {
    weaponList: 'Arme',
    legendHeadShare: 'Part des têtes',
    weaponUnused: 'Arme non utilisée sur la période.',
    noHeadShare: 'Pas de part des têtes avec cette arme.',
    loadError: 'La précision de cette arme n’a pas pu être chargée.',
  },
  en: {
    weaponList: 'Weapon',
    legendHeadShare: 'Head share',
    weaponUnused: 'Weapon not used in this period.',
    noHeadShare: 'No head share with this weapon.',
    loadError: 'Accuracy for this weapon could not be loaded.',
  },
}
