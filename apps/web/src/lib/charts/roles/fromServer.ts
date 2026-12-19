/**
 * fromServer.ts — DES DURÉES SERVIES AU MODÈLE DES RÔLES.
 *
 * Le serveur sert, par surface, trois cumuls en millisecondes : le temps MVP, le temps LVP et le
 * temps passé dans le classement (`ranked_ms`, le dénominateur des parts). Le modèle (`model.ts`)
 * lit des secondes par rôle, avec « aucun des deux » en plus : ce module fait la conversion, une
 * seule fois pour toutes les surfaces.
 *
 * Un cumul absent, non fini, négatif ou nul au total n'est pas mesuré : `null`, jamais trois zéros.
 */
import type { RoleKey } from './model'

/** Les cumuls tels que le serveur les sert (`RoleTime`, `RolePeriodPoint`, `SquadMemberRoleTime`). */
export interface ServedRoleTime {
  mvp_ms?: number | null
  lvp_ms?: number | null
  ranked_ms?: number | null
  matches?: number | null
}

const isDuration = (v: number | null | undefined): v is number =>
  typeof v === 'number' && Number.isFinite(v) && v >= 0

/**
 * Les trois durées en secondes, ou `null` quand rien n'est mesuré. « Aucun des deux » est le reste
 * du temps classé ; il ne descend jamais sous zéro.
 */
export function roleDurationsFromServed(
  served: ServedRoleTime | null | undefined,
): Record<RoleKey, number> | null {
  if (!served || !isDuration(served.mvp_ms) || !isDuration(served.lvp_ms) || !isDuration(served.ranked_ms)) {
    return null
  }
  if (served.ranked_ms <= 0) return null
  const none = Math.max(0, served.ranked_ms - served.mvp_ms - served.lvp_ms)
  return { mvp: served.mvp_ms / 1000, none: none / 1000, lvp: served.lvp_ms / 1000 }
}
