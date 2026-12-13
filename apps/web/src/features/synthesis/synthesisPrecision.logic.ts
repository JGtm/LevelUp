/**
 * Logique du bloc « Précision » de la Synthèse et de la recherche d'un joueur, qui monte la même page (plan de
 * l'affichage de la précision, 4.4) : vingt armes au plus, le tri choisi, la période choisie en contexte.
 */
import {
  precisionRowsFromBlock,
  sortPrecisionLines,
  type PrecisionLineRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import { periodContextLabel } from '@/components/shell/_filter_pills/periodLabel'
import type { PeriodInput, PrecisionBlock } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

/** Nombre d'armes montrées au plus : celui des deux graphes d'armes de la page (`synthesisWeaponChartTopN` côté Go). */
export const SYNTHESIS_PRECISION_MAX_WEAPONS = 20

/** Contexte d'en-tête : le libellé de la période choisie dans la barre de filtres de la page. */
export function synthesisPrecisionContext(period: PeriodInput | undefined, locale: Locale): string {
  return periodContextLabel(period, locale)
}

export interface SynthesisPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionLineRow[]
}

/**
 * « Toutes armes » puis les vingt armes les plus tirées, rangées par le tri choisi : le tri ne change pas quelles
 * armes sont montrées, seulement leur ordre.
 */
export function synthesisPrecisionView(block: PrecisionBlock, sort: PrecisionSort, locale: Locale): SynthesisPrecisionView {
  const mostFired = sortPrecisionLines(block.weapons ?? [], { key: 'shots', dir: 'desc' }).slice(0, SYNTHESIS_PRECISION_MAX_WEAPONS)
  return precisionRowsFromBlock({ ...block, weapons: mostFired }, sort, locale)
}
