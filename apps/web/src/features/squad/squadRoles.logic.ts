/**
 * squadRoles.logic — LES RÔLES PAR MEMBRE : une barre à 100 % par membre (le joueur de la page et
 * les membres choisis), depuis `role_time_by_member`, sur les matchs du périmètre.
 *
 * Un membre sans match avec film lu n'a pas de barre. L'axe des catégories d'une barre horizontale
 * se lit de bas en haut : la liste est renversée pour que le premier membre soit en haut.
 */
import type { SquadMemberRoleTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'
import { roleStackedPoints, type RoleStackedPoint } from '@/lib/charts/roles/stacked'

/** Hauteur de la carte : un minimum, puis un pas par membre (barres lisibles, carte sans blanc). */
export function squadRolesHeight(members: number): number {
  return Math.max(180, 56 * members + 70)
}

export function squadRolesPoints(
  members: readonly SquadMemberRoleTime[] | null | undefined,
  labels: RoleLabels,
): RoleStackedPoint[] {
  return roleStackedPoints(
    (members ?? []).map((m) => ({ category: m.gamertag, served: m })),
    labels,
  ).reverse()
}
