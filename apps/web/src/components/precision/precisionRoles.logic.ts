/**
 * Lignes par rôle d'arme du bloc « Précision », alignées entre N blocs (deux sessions comparées, les joueurs de
 * l'Escouade) : une ligne par rôle (somme de ses armes), dépliable sur ses armes en retrait ; les armes sans rôle
 * servi forment le groupe final « Autres ».
 *
 * L'ordre est COMMUN : celui du premier bloc (la référence) sous le tri choisi, rôles entre eux puis armes à
 * l'intérieur d'un rôle ; ce que le premier bloc n'a pas suit, dans l'ordre du bloc suivant qui l'a. Chaque bloc
 * lit alors les mêmes lignes dans le même ordre ; un rôle ou une arme qu'il n'a pas est une ligne grisée.
 */
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import {
  PRECISION_DETAIL,
  precisionComparator,
  precisionLineRow,
  precisionOffRow,
  shotsLabel,
  sortPrecisionLines,
  weaponsLabel,
  type PrecisionOffReason,
  type PrecisionRow,
  type PrecisionSort,
} from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'
import { comparePrecisionRoles, precisionRoleLabel, precisionRoleOf } from './precisionClass.logic'
import { sumPrecisionLines } from './precisionSum.logic'

/** Rôle interne du groupe « Autres » (armes sans rôle servi) : toujours le dernier. */
const OTHER_ROLE = ''

/** Clé de la ligne d'un rôle (et de son état de dépliage). */
export function precisionRoleKey(role: string): string {
  return `role:${role === OTHER_ROLE ? '__other' : role}`
}

/** L'ensemble des clés dépliées, avec `key` basculée. */
export function toggleExpanded(expanded: ReadonlySet<string>, key: string): ReadonlySet<string> {
  const next = new Set(expanded)
  if (!next.delete(key)) next.add(key)
  return next
}

/** Clé d'une arme dans l'alignement : l'identifiant de l'arme, à défaut son libellé. */
const weaponKey = (line: PrecisionLine): string => line.weapon_id || line.label

const roleOfLine = (line: PrecisionLine): string => precisionRoleOf(line) ?? OTHER_ROLE

export interface PrecisionRoleOptions {
  sort: PrecisionSort
  /** Clés (`precisionRoleKey`) des rôles dépliés. */
  expanded: ReadonlySet<string>
  locale: Locale
  /** Raison du grisé d'un rôle ou d'une arme absent d'un bloc dont le détail par arme est lu. */
  absent: PrecisionOffReason
}

interface CommonOrder {
  roles: string[]
  /** Armes de chaque rôle, dans l'ordre commun. */
  weapons: Map<string, { key: string; label: string }[]>
}

/** Les lignes d'un bloc rangées par rôle : `[rôle, ses armes triées]`, rôles triés sur leurs sommes. */
function blockRoleGroups(block: PrecisionBlock, sort: PrecisionSort): [string, PrecisionLine[]][] {
  const byRole = new Map<string, PrecisionLine[]>()
  for (const line of block.weapons ?? []) {
    byRole.set(roleOfLine(line), [...(byRole.get(roleOfLine(line)) ?? []), line])
  }
  const compare = precisionComparator(sort)
  const sums = new Map([...byRole].map(([role, lines]) => [role, sumPrecisionLines(lines, role)]))
  return [...byRole]
    .map(([role, lines]) => [role, sortPrecisionLines(lines, sort)] as [string, PrecisionLine[]])
    .sort(([a], [b]) => {
      if (a === OTHER_ROLE || b === OTHER_ROLE) return (a === OTHER_ROLE ? 1 : 0) - (b === OTHER_ROLE ? 1 : 0)
      return compare(sums.get(a)!, sums.get(b)!) || comparePrecisionRoles(a, b)
    })
}

function commonOrder(blocks: readonly PrecisionBlock[], sort: PrecisionSort): CommonOrder {
  const known: string[] = []
  const weapons = new Map<string, { key: string; label: string }[]>()
  for (const block of blocks) {
    for (const [role, lines] of blockRoleGroups(block, sort)) {
      if (!weapons.has(role)) {
        known.push(role)
        weapons.set(role, [])
      }
      const seen = weapons.get(role)!
      for (const line of lines) {
        if (!seen.some((w) => w.key === weaponKey(line))) seen.push({ key: weaponKey(line), label: line.label })
      }
    }
  }
  const roles = known.filter((r) => r !== OTHER_ROLE)
  return { roles: known.includes(OTHER_ROLE) ? [...roles, OTHER_ROLE] : roles, weapons }
}

function blockRows(block: PrecisionBlock, order: CommonOrder, opts: PrecisionRoleOptions): PrecisionRow[] {
  const { expanded, locale } = opts
  const absent: PrecisionOffReason = block.detail === PRECISION_DETAIL.available ? opts.absent : 'film_incomplete'
  return order.roles.map((role) => {
    const key = precisionRoleKey(role)
    const label = role === OTHER_ROLE ? PRECISION_TEXT[locale].otherRoles : precisionRoleLabel(role, locale)
    const own = new Map((block.weapons ?? []).filter((l) => roleOfLine(l) === role).map((l) => [weaponKey(l), l]))
    if (own.size === 0) return precisionOffRow(key, label, absent)
    const sum = sumPrecisionLines([...own.values()], label)
    const sub = `${weaponsLabel(own.size, locale)} · ${shotsLabel(sum.shots, locale)}`
    const children = (order.weapons.get(role) ?? []).map(({ key: wKey, label: wLabel }) => {
      const line = own.get(wKey)
      return line
        ? precisionLineRow(line, locale, { key: wKey, indent: true })
        : precisionOffRow(wKey, wLabel, absent, '—', true)
    })
    return { ...precisionLineRow(sum, locale, { key, label, sub }), group: { expanded: expanded.has(key), children } }
  })
}

/** Les lignes de chaque bloc, dans l'ordre commun (celui du premier bloc). Sans bloc : aucune liste. */
export function precisionRoleRows(blocks: readonly PrecisionBlock[], opts: PrecisionRoleOptions): PrecisionRow[][] {
  const order = commonOrder(blocks, opts.sort)
  return blocks.map((block) => blockRows(block, order, opts))
}
