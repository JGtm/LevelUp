/**
 * timeseriesRoles.logic — LES RÔLES PAR PÉRIODE : une barre à 100 % par période, du plus ancien au
 * plus récent, depuis `roles_over_time` (mêmes périodes que les issues par période).
 *
 * Une période sans match avec film lu n'a pas de barre (le serveur ne la sert pas, et une période
 * servie à temps classé nul est écartée ici) : jamais une barre de zéros.
 */
import type { RolesOverTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'
import { roleStackedPoints, type RoleStackedPoint } from '@/lib/charts/roles/stacked'

export function timeseriesRolesPoints(
  roles: Pick<RolesOverTime, 'points'> | null | undefined,
  labels: RoleLabels,
): RoleStackedPoint[] {
  return roleStackedPoints(
    (roles?.points ?? []).map((p) => ({ category: p.period_label, served: p })),
    labels,
  )
}
