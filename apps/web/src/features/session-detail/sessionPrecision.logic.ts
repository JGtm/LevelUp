/**
 * Logique du bloc « Précision » de la page Sessions (plan de l'affichage de la précision, 4.3) : contexte d'en-tête,
 * note des films incomplets et lignes d'une colonne, seule ou comparée. `SessionPrecisionCard` n'en fait que le rendu.
 */
import {
  DEFAULT_PRECISION_SORT,
  precisionRowsFromBlock,
  type PrecisionLineRow,
  type PrecisionRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import { PRECISION_TEXT } from '@/components/precision/precisionBlock.text'
import type { PrecisionBlock } from '@/lib/api/types'
import { formatDate } from '@/lib/formatters/date'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { commonWeaponOrder, precisionRowsInOrder } from './precisionCompare.logic'
import { SESSION_PRECISION_TEXT } from './sessionPrecisionText'

/** Au plus ce nombre de cartes nommées dans la note des films incomplets ; au-delà, un compte de matchs. */
export const MAX_INCOMPLETE_MAP_NAMES = 3

/** Contexte d'en-tête : « session du 10 décembre » ; vide si la session n'a pas de date lisible. */
export function sessionPrecisionContext(startTime: string | null | undefined, locale: Locale): string {
  const date = formatDate(startTime, intlLocale(locale), { day: 'numeric', month: 'long' }, '')
  return date ? SESSION_PRECISION_TEXT[locale].context(date) : ''
}

/**
 * Note sous les lignes quand des matchs de la session n'ont pas de film complet : leurs cartes (trois au plus, chacune
 * une fois), puis un compte de matchs. `null` quand tous les films sont lus.
 */
export function sessionPrecisionNote(block: PrecisionBlock, locale: Locale): string | null {
  const refs = block.incomplete_matches ?? []
  if (refs.length === 0) return null
  const text = SESSION_PRECISION_TEXT[locale]
  const allWeapons = PRECISION_TEXT[locale].allWeapons
  if (refs.length > MAX_INCOMPLETE_MAP_NAMES) return text.noteCount(refs.length, allWeapons)
  const names = [...new Set(refs.map((r) => r.map_label))]
  return text.noteNames(names.join(', '), allWeapons)
}

/**
 * Ce que la page donne à la carte d'une colonne : le tri (état tenu par `SessionDetailPage`), la commande de tri
 * (colonne principale seulement : sans `onSortChange`, pas de commande) et le bloc de l'autre session en comparaison.
 */
export interface SessionPrecisionBinding {
  sort: PrecisionSort
  onSortChange?: (next: PrecisionSort) => void
  counterpart?: PrecisionBlock | null
  isMain: boolean
}

/** Sans binding (colonne montée hors de la page) : tri par défaut, pas de commande, session seule. */
export const DEFAULT_SESSION_PRECISION_BINDING: SessionPrecisionBinding = {
  sort: DEFAULT_PRECISION_SORT,
  isMain: true,
}

export interface SessionPrecisionInput {
  block: PrecisionBlock
  /** Le bloc de l'autre session en comparaison ; absent ou nul hors comparaison. */
  counterpart?: PrecisionBlock | null
  /** Colonne principale (à gauche) : sa commande de tri range les deux colonnes. */
  isMain: boolean
  sort: PrecisionSort
}

export interface SessionPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionRow[]
}

/**
 * Les lignes d'une colonne. En comparaison : l'ordre commun des deux sessions (la principale et la comparée sont
 * toujours passées dans le même ordre à `commonWeaponOrder`, quelle que soit la colonne qui demande), les armes que
 * la session n'a pas utilisées grisées. Sinon : les armes de la session rangées par le tri.
 */
export function sessionPrecisionView(input: SessionPrecisionInput, locale: Locale): SessionPrecisionView {
  const { block, counterpart, isMain, sort } = input
  const { total, rows } = precisionRowsFromBlock(block, sort, locale, { totalWithMatches: true })
  if (counterpart == null) return { total, rows }
  const order = isMain ? commonWeaponOrder(block, counterpart, sort) : commonWeaponOrder(counterpart, block, sort)
  return { total, rows: precisionRowsInOrder(block, order, locale) }
}
