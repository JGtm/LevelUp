/**
 * Classes et rôles des armes du bloc « Précision » : libellés (manifeste `frags.toml`), ordre fixe des rôles, classes
 * présentes dans les lignes affichées (rangée « classes » de la légende). La couleur d'une classe vient de
 * `fragClassCssVar`, la source unique.
 */
import { roleLabel } from '@/components/charts/weaponRangeRoles'
import { FRAG_CLASS_ORDER, type FragClassKey } from '@/lib/accessibility/scales/fragClass'
import type { PrecisionLine } from '@/lib/api/types'
import { fragsManifest } from '@/lib/i18n/generated/frags'
import { formatMessage } from '@/lib/i18n/format'
import type { Locale } from '@/lib/i18n/locale'

import type { PrecisionRow } from './precisionBlock.logic'

/** Libellé d'une classe d'arme. */
export function precisionClassLabel(key: FragClassKey, locale: Locale): string {
  return formatMessage(fragsManifest, `frags.class.${key}` as never, locale)
}

/** Libellé d'un rôle d'arme ; une clé hors manifeste se rend nue, jamais en clé `frags.*`. */
export function precisionRoleLabel(role: string, locale: Locale): string {
  return roleLabel(role, (k) => formatMessage(fragsManifest, k as never, locale))
}

/** Ordre fixe des rôles (celui du manifeste) ; les autres rôles suivent, par clé. */
export const PRECISION_ROLE_ORDER: readonly string[] = [
  'precision',
  'automatic',
  'sniper',
  'shotgun',
  'sidearm',
  'power',
  'special',
]

export function comparePrecisionRoles(a: string, b: string): number {
  const rank = (r: string) => {
    const i = PRECISION_ROLE_ORDER.indexOf(r)
    return i === -1 ? PRECISION_ROLE_ORDER.length : i
  }
  return rank(a) - rank(b) || (a < b ? -1 : a > b ? 1 : 0)
}

/** Le rôle servi d'une ligne, ou `undefined` quand il est absent ou vide. */
export function precisionRoleOf(line: PrecisionLine): string | undefined {
  const role = line.weapon_role?.trim()
  return role ? role : undefined
}

/** Les rôles présents dans `lines`, dans l'ordre fixe. */
export function precisionRolesPresent(lines: readonly PrecisionLine[]): string[] {
  const roles = new Set<string>()
  for (const l of lines) {
    const role = precisionRoleOf(l)
    if (role) roles.add(role)
  }
  return [...roles].sort(comparePrecisionRoles)
}

function collectClasses(rows: readonly PrecisionRow[], into: Set<FragClassKey>): void {
  for (const row of rows) {
    if (row.off) continue
    if (row.weaponClass) into.add(row.weaponClass)
    if (row.group?.expanded) collectClasses(row.group.children, into)
  }
}

/** Les classes des lignes affichées (un groupe replié ne montre pas ses armes), dans l'ordre de `FRAG_CLASS_ORDER`. */
export function precisionClassKeys(rows: readonly PrecisionRow[]): FragClassKey[] {
  const seen = new Set<FragClassKey>()
  collectClasses(rows, seen)
  return FRAG_CLASS_ORDER.filter((k) => seen.has(k))
}
