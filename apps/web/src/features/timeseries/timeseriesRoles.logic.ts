/**
 * timeseriesRoles.logic — LES RÔLES PAR SESSION : une barre à 100 % par période, de la plus ancienne
 * à la plus récente, depuis `roles_over_time`. Le serveur sert tout l'historique solo du joueur, par
 * session, puis par semaine ou par mois quand les sessions sont trop nombreuses (l'échelle de
 * « Performance solo »).
 *
 * Une période sans match avec film lu n'a pas de barre (le serveur ne la sert pas, et une période
 * servie à temps classé nul est écartée ici) : jamais une barre de zéros.
 */
import type { RolePeriodPoint, RolesOverTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'
import { roleStackedPoints, type RoleStackedPoint } from '@/lib/charts/roles/stacked'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import { formatMonthShort } from './timeseriesLeadShare.logic'

export type RolesGranularity = RolesOverTime['granularity']

/** La largeur servie ; sans série, la session (celle du titre de l'état vide). */
export function rolesGranularity(roles: Partial<RolesOverTime> | null | undefined): RolesGranularity {
  return roles?.granularity ?? 'session'
}

/**
 * L'étiquette d'une période, celle de « Performance solo » : le jour de la session, la semaine ISO
 * ou le mois, puis le nombre de matchs mesurés entre parenthèses.
 */
function periodCategory(p: RolePeriodPoint, granularity: RolesGranularity, locale: Locale): string {
  const count = `\n(${p.matches})`
  switch (granularity) {
    case 'week':
      return `${p.period_label}${count}`
    case 'month':
      return `${formatMonthShort(p.started_at_utc.slice(0, 10), locale)}${count}`
    default:
      return `${new Date(p.started_at_utc).toLocaleDateString(intlLocale(locale), { day: '2-digit', month: '2-digit' })}${count}`
  }
}

export function timeseriesRolesPoints(
  roles: Partial<RolesOverTime> | null | undefined,
  labels: RoleLabels,
  locale: Locale,
): RoleStackedPoint[] {
  const granularity = rolesGranularity(roles)
  return roleStackedPoints(
    (roles?.points ?? []).map((p) => ({ category: periodCategory(p, granularity, locale), served: p })),
    labels,
  )
}
