/**
 * Logique du bloc « Précision » de la Synthèse et de la recherche d'un joueur, qui monte la même page (plan de
 * l'affichage de la précision, 4.4) : « Toutes armes », une ligne par rôle comme sur la page Sessions, le tri choisi,
 * la période choisie en contexte.
 */
import {
  precisionRowsFromBlock,
  type PrecisionLineRow,
  type PrecisionRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import { precisionRoleRows } from '@/components/precision/precisionRoles.logic'
import { periodContextLabel } from '@/components/shell/_filter_pills/periodLabel'
import type { PeriodInput, PrecisionBlock } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

/** Contexte d'en-tête : le libellé de la période choisie dans la barre de filtres de la page. */
export function synthesisPrecisionContext(period: PeriodInput | undefined, locale: Locale): string {
  return periodContextLabel(period, locale)
}

export interface SynthesisPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionRow[]
}

/** « Toutes armes » puis une ligne par rôle d'arme, dépliable sur toutes ses armes (`precisionRoleRows`). */
export function synthesisPrecisionView(
  block: PrecisionBlock,
  sort: PrecisionSort,
  locale: Locale,
  expanded: ReadonlySet<string>,
): SynthesisPrecisionView {
  const { total } = precisionRowsFromBlock(block, sort, locale)
  const [rows] = precisionRoleRows([block], { sort, expanded, locale, absent: 'weapon_unused' })
  return { total, rows }
}
