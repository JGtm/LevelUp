/**
 * Logique du bloc « Précision » de la Synthèse et de la recherche d'un joueur, qui monte la même page (plan de
 * l'affichage de la précision, 4.4) : toutes les armes, le tri choisi, le filtre de rôle, la période choisie en
 * contexte.
 */
import {
  precisionLineRow,
  precisionRowsFromBlock,
  shotsLabel,
  sortPrecisionLines,
  type PrecisionLineRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import { PRECISION_TEXT } from '@/components/precision/precisionBlock.text'
import {
  precisionRoleLabel,
  precisionRoleOf,
  precisionRolesPresent,
} from '@/components/precision/precisionClass.logic'
import { sumPrecisionLines } from '@/components/precision/precisionSum.logic'
import { periodContextLabel } from '@/components/shell/_filter_pills/periodLabel'
import type { PeriodInput, PrecisionBlock } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

/** Valeur du filtre « Tous » : aucun rôle choisi. */
export const SYNTHESIS_ROLE_ALL = ''

/** Contexte d'en-tête : le libellé de la période choisie dans la barre de filtres de la page. */
export function synthesisPrecisionContext(period: PeriodInput | undefined, locale: Locale): string {
  return periodContextLabel(period, locale)
}

export interface SynthesisPrecisionView {
  total: PrecisionLineRow
  rows: PrecisionLineRow[]
}

export interface SynthesisRoleOption {
  value: string
  label: string
}

/** Les puces du filtre : « Tous », puis les rôles présents dans les armes servies, dans l'ordre fixe. */
export function synthesisRoleOptions(block: PrecisionBlock, locale: Locale): SynthesisRoleOption[] {
  const roles = precisionRolesPresent(block.weapons ?? [])
  return [
    { value: SYNTHESIS_ROLE_ALL, label: PRECISION_TEXT[locale].filterAll },
    ...roles.map((r) => ({ value: r, label: precisionRoleLabel(r, locale) })),
  ]
}

/** Le rôle choisi existe encore dans le bloc (autre période, autre joueur) ; sinon « Tous ». */
export function resolveSynthesisRole(block: PrecisionBlock, role: string): string {
  return precisionRolesPresent(block.weapons ?? []).includes(role) ? role : SYNTHESIS_ROLE_ALL
}

/**
 * « Toutes armes » puis toutes les armes, rangées par le tri choisi, chacune avec son rôle et ses tirs sous le nom.
 * Avec un rôle choisi : seules les armes de ce rôle, et la ligne de tête est leur somme, nommée du rôle.
 */
export function synthesisPrecisionView(
  block: PrecisionBlock,
  sort: PrecisionSort,
  locale: Locale,
  role: string = SYNTHESIS_ROLE_ALL,
): SynthesisPrecisionView {
  const { total } = precisionRowsFromBlock(block, sort, locale)
  const chosen = role === SYNTHESIS_ROLE_ALL ? null : role
  const weapons = (block.weapons ?? []).filter((w) => chosen === null || precisionRoleOf(w) === chosen)
  const rows = sortPrecisionLines(weapons, sort).map((w) => {
    const weaponRole = precisionRoleOf(w)
    const shots = shotsLabel(w.shots, locale)
    return precisionLineRow(w, locale, { sub: weaponRole ? `${precisionRoleLabel(weaponRole, locale)} · ${shots}` : shots })
  })
  if (chosen === null) return { total, rows }
  const label = precisionRoleLabel(chosen, locale)
  const line = sumPrecisionLines(weapons, label)
  return { total: precisionLineRow(line, locale, { key: total.key, sub: shotsLabel(line.shots, locale) }), rows }
}
