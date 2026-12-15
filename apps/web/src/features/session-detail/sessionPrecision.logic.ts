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
import { precisionRoleRows } from '@/components/precision/precisionRoles.logic'
import type { PrecisionBlock } from '@/lib/api/types'
import { formatDate } from '@/lib/formatters/date'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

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
  const allWeapons = block.total.label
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
  /** Clés des rôles dépliés et bascule d'un rôle (état tenu par la page, pour que la comparaison déplie les deux colonnes) ; absents : la carte tient son propre état. */
  expanded?: ReadonlySet<string>
  onToggleRole?: (key: string) => void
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
  /** Clés des rôles dépliés. */
  expanded: ReadonlySet<string>
}

export interface SessionPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionRow[]
}

/**
 * Les lignes d'une colonne : « Toutes armes » puis une ligne par rôle d'arme, dépliable sur ses armes
 * (`precisionRoleRows`). En comparaison, rôles et armes suivent l'ordre de la session principale, les absents
 * grisés.
 */
export function sessionPrecisionView(input: SessionPrecisionInput, locale: Locale): SessionPrecisionView {
  const { total } = precisionRowsFromBlock(input.block, input.sort, locale, { totalWithMatches: true })
  const { block, counterpart, isMain, sort, expanded } = input
  const blocks = counterpart == null ? [block] : isMain ? [block, counterpart] : [counterpart, block]
  const mine = counterpart != null && !isMain ? 1 : 0
  const rows = precisionRoleRows(blocks, { sort, expanded, locale, absent: 'not_in_session' })[mine]
  return { total, rows }
}
