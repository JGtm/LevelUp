/**
 * Textes du réglage « profondeur de l'historique » (Réglages › Synchronisation, et première
 * synchronisation) — FR et EN.
 *
 * Dictionnaire de feature : chaque langue de `config/locales.toml` figure ici (parité par typage :
 * `Record<Locale, HistoryLimitText>`). Le libellé de la limite courante arrive résolu du serveur.
 */
import type { Locale } from '@/lib/i18n/locale'

import type { HistoryLimitIssue } from './historyLimit.logic'

export interface HistoryLimitText {
  /** Étiquette de la rangée de l'état de l'historique. */
  rowLimit: string
  /** Légende du groupe de choix. */
  groupLabel: string
  optionAll: string
  optionSince: string
  optionLast: string
  sinceLabel: string
  matchesLabel: string
  matchesUnit: string
  /** Ce que resserrer et élargir font, dit une fois sous le choix. */
  hint: string
  save: string
  saving: string
  saved: string
  saveFailed: string
  issues: Record<HistoryLimitIssue, string>
  /** Onboarding : intitulé du bloc, au-dessus du choix de chaque titre. */
  setupTitle: string
  setupHint: string
}

const FR: HistoryLimitText = {
  rowLimit: 'Profondeur',
  groupLabel: 'Profondeur de l’historique',
  optionAll: 'Tout l’historique',
  optionSince: 'Depuis le…',
  optionLast: 'Les … derniers matchs',
  sinceLabel: 'Date de début',
  matchesLabel: 'Nombre de matchs',
  matchesUnit: 'matchs',
  hint: 'Resserrer la limite ne supprime aucun match déjà enregistré. L’élargir reprend le rattrapage à la synchronisation suivante.',
  save: 'Enregistrer',
  saving: 'Enregistrement…',
  saved: 'Profondeur de l’historique enregistrée.',
  saveFailed: 'La profondeur de l’historique n’a pas pu être enregistrée.',
  issues: {
    since_missing: 'Choisir une date de début.',
    since_invalid: 'La date de début n’est pas valide.',
    since_future: 'La date de début ne peut pas être postérieure à aujourd’hui.',
    matches_invalid: 'Le nombre de matchs doit être un entier de 1 à 50 000.',
  },
  setupTitle: 'Profondeur de l’historique',
  setupHint: 'Tout l’historique est repris par défaut. Une limite peut être réglée ici, puis changée plus tard dans les réglages.',
}

const EN: HistoryLimitText = {
  rowLimit: 'Depth',
  groupLabel: 'History depth',
  optionAll: 'Full history',
  optionSince: 'Since…',
  optionLast: 'The last … matches',
  sinceLabel: 'Start date',
  matchesLabel: 'Number of matches',
  matchesUnit: 'matches',
  hint: 'Tightening the limit deletes no match already recorded. Widening it resumes the catch-up at the next sync.',
  save: 'Save',
  saving: 'Saving…',
  saved: 'History depth saved.',
  saveFailed: 'The history depth could not be saved.',
  issues: {
    since_missing: 'Pick a start date.',
    since_invalid: 'The start date is not valid.',
    since_future: 'The start date cannot be after today.',
    matches_invalid: 'The number of matches must be a whole number from 1 to 50,000.',
  },
  setupTitle: 'History depth',
  setupHint: 'The full history is imported by default. A limit can be set here, then changed later in the settings.',
}

const TEXT: Record<Locale, HistoryLimitText> = { fr: FR, en: EN }

export function getHistoryLimitText(locale: Locale): HistoryLimitText {
  return TEXT[locale]
}
