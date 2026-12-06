/**
 * sessionRoles.logic — L'ANNEAU DES RÔLES D'UNE SESSION : le temps passé MVP, LVP ou ni l'un ni
 * l'autre, sommé par le serveur sur les matchs de la session dont le film est lu (`role_time`).
 *
 * `role_time` absent = rien de mesuré (aucun film lu) : pas d'anneau, jamais un anneau de zéros.
 * Le centre porte la part de temps passée MVP.
 */
import { roleDurationsFromServed, type ServedRoleTime } from '@/lib/charts/roles/fromServer'
import { ROLE_KEYS, ROLE_TOKENS, roleShares, type RoleKey, type RoleLabels } from '@/lib/charts/roles/model'
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'
import { formatPercent } from '@/lib/formatters/percent'

export interface SessionRoleSlice {
  role: RoleKey
  name: string
  /** Secondes passées dans ce rôle. */
  value: number
}

export interface SessionRolesModel {
  /** Les tranches non vides, dans l'ordre de lecture (MVP, aucun, LVP). */
  slices: SessionRoleSlice[]
  /** Nom de tranche -> jeton de couleur. */
  sliceColors: Record<string, SemanticToken>
  /** Part MVP au centre : « 24 % ». */
  centerValue: string
  /** Nombre de matchs mesurés. */
  matches: number
}

/** Le modèle de l'anneau, ou `null` quand la session n'a aucun match mesuré. */
export function sessionRolesModel(
  roleTime: ServedRoleTime | null | undefined,
  labels: RoleLabels,
): SessionRolesModel | null {
  const durations = roleDurationsFromServed(roleTime)
  const shares = roleShares(durations)
  if (!durations || !shares) return null
  const slices = ROLE_KEYS.filter((k) => durations[k] > 0).map((role) => ({
    role,
    name: labels[role],
    value: durations[role],
  }))
  const sliceColors: Record<string, SemanticToken> = {}
  for (const s of slices) sliceColors[s.name] = ROLE_TOKENS[s.role]
  return {
    slices,
    sliceColors,
    centerValue: formatPercent(shares.mvp, 0),
    matches: roleTime?.matches ?? 0,
  }
}
