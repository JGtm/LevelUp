/**
 * Textes de la carte « Précision » des Séries temporelles (plan de l'affichage de la précision, 4.6).
 * Chaque langue de `config/locales.toml` figure ici : la parité est tenue par le typage. Les textes de
 * l'infobulle d'un point sont ceux du bloc « Précision » (`PRECISION_TEXT`). L'anglais est américain.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface PrecisionSeriesText {
  /** Nom accessible de la liste d'armes. */
  weaponList: string
  /** Premier choix de la liste d'armes : aucune arme choisie (la ligne est « Toutes armes » ou un rôle). */
  weaponPlaceholder: string
  /** Nom accessible de la rangée de puces « Toutes armes » et rôles. */
  roleChips: string
  /** Légende : la courbe de la part des têtes (la précision reprend le titre du bloc). */
  legendHeadShare: string
  /** Arme jamais utilisée sur la période : pas de courbe. */
  weaponUnused: string
  /** Rôle sans aucun tir sur la période : pas de courbe. */
  roleUnused: string
  /** La série de l'arme ou du rôle choisi n'a pas pu être chargée. */
  loadError: string
}

export const PRECISION_SERIES_TEXT: Record<Locale, PrecisionSeriesText> = {
  fr: {
    weaponList: 'Arme',
    weaponPlaceholder: 'Une arme…',
    roleChips: 'Rôle',
    legendHeadShare: 'Part des têtes',
    weaponUnused: 'Arme non utilisée sur la période.',
    roleUnused: 'Aucun tir de ce rôle sur la période.',
    loadError: 'Cette série de précision n’a pas pu être chargée.',
  },
  en: {
    weaponList: 'Weapon',
    weaponPlaceholder: 'A weapon…',
    roleChips: 'Role',
    legendHeadShare: 'Head share',
    weaponUnused: 'Weapon not used in this period.',
    roleUnused: 'No shots with this role in this period.',
    loadError: 'This accuracy series could not be loaded.',
  },
}
