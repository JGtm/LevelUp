/**
 * model.ts — LE MODÈLE PUR DES RÔLES « MVP / LVP / AUCUN DES DEUX », commun à toutes les surfaces.
 *
 * Une surface reçoit du serveur trois durées (secondes) : le temps passé MVP, LVP et ni l'un ni
 * l'autre. Ce module en tire des parts 0..1 (ADR 0006) qui somment à 1, l'ordre de lecture et
 * d'empilement des rôles, leur jeton de couleur et un nom accessible.
 *
 * `null` veut dire NON MESURÉ, jamais zéro : un film absent ou illisible n'a pas de part. Une
 * durée à zéro MESURÉE est une vraie part (0 %). Un jeu de durées incomplet, négatif ou nul au
 * total n'est pas mesuré non plus.
 */
import { formatDurationHMS, formatDurationMMSS } from '@/lib/formatters/duration'
import { formatPercent } from '@/lib/formatters/percent'
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'

export type RoleKey = 'mvp' | 'none' | 'lvp'

/** Ordre de lecture : légende, totaux, noms accessibles. */
export const ROLE_KEYS: readonly RoleKey[] = ['mvp', 'none', 'lvp']

/** Ordre d'empilement des barres, de la base vers le haut : LVP, aucun, MVP. */
export const ROLE_STACK_ORDER: readonly RoleKey[] = ['lvp', 'none', 'mvp']

/** Jeton de couleur de chaque rôle : MVP est « victoire », LVP « défaite », le reste est gris. */
export const ROLE_TOKENS: Readonly<Record<RoleKey, SemanticToken>> = {
  mvp: 'outcome-win',
  none: 'role-none',
  lvp: 'outcome-loss',
}

/** Durées en secondes, telles que le serveur les sert ; une clé absente ou null = non mesuré. */
export type RoleDurations = Partial<Record<RoleKey, number | null>>

/** Parts 0..1 par rôle, sommant à 1. */
export type RoleShares = Record<RoleKey, number>

/** Libellé de chaque rôle, déjà résolu dans la langue. */
export type RoleLabels = Record<RoleKey, string>

const isMeasured = (v: number | null | undefined): v is number =>
  typeof v === 'number' && Number.isFinite(v) && v >= 0

/** Les trois durées valides d'un jeu complet, ou null. */
function completeDurations(d: RoleDurations | null | undefined): Record<RoleKey, number> | null {
  if (!d || !isMeasured(d.mvp) || !isMeasured(d.none) || !isMeasured(d.lvp)) return null
  return { mvp: d.mvp, none: d.none, lvp: d.lvp }
}

/** Les parts de chaque rôle, ou null quand rien n'est mesuré (jamais trois zéros). */
export function roleShares(d: RoleDurations | null | undefined): RoleShares | null {
  const c = completeDurations(d)
  if (!c) return null
  const total = c.mvp + c.none + c.lvp
  if (total <= 0) return null
  return { mvp: c.mvp / total, none: c.none / total, lvp: c.lvp / total }
}

/**
 * Somme des durées de plusieurs matchs : seuls les matchs mesurés comptent, et `measured` dit
 * combien. Aucun match mesuré : null. La part d'un total est la part du temps, pas la moyenne
 * des parts de chaque match.
 */
export function sumRoleDurations(
  items: readonly (RoleDurations | null | undefined)[],
): { durations: Record<RoleKey, number>; measured: number } | null {
  const durations: Record<RoleKey, number> = { mvp: 0, none: 0, lvp: 0 }
  let measured = 0
  for (const item of items) {
    const c = completeDurations(item)
    if (!c) continue
    for (const k of ROLE_KEYS) durations[k] += c[k]
    measured += 1
  }
  return measured === 0 ? null : { durations, measured }
}

/** Pourcentages entiers qui somment à 100 (plus grand reste), pour des parts qui somment à 1. */
export function rolePercents(shares: RoleShares): Record<RoleKey, number> {
  const floors = ROLE_KEYS.map((k) => {
    const exact = shares[k] * 100
    return { k, floor: Math.floor(exact), rest: exact - Math.floor(exact) }
  })
  let missing = 100 - floors.reduce((n, f) => n + f.floor, 0)
  const byRest = [...floors].sort((a, b) => b.rest - a.rest)
  for (const f of byRest) {
    if (missing <= 0) break
    f.floor += 1
    missing -= 1
  }
  const out = { mvp: 0, none: 0, lvp: 0 }
  for (const f of floors) out[f.k] = f.floor
  return out
}

/** Durée affichée : M:SS sous une heure, H:MM:SS au-delà ; absente = tiret. */
export function formatRoleDuration(seconds: number | null | undefined): string {
  if (seconds == null || !Number.isFinite(seconds)) return '—'
  if (seconds <= 0) return '0:00'
  return seconds >= 3600 ? formatDurationHMS(seconds) : formatDurationMMSS(seconds)
}

/**
 * Nom accessible d'un ensemble de rôles : « MVP 20 %, Aucun des deux 50 %, LVP 30 % » dans
 * l'ordre de lecture ; sans mesure, les seuls libellés.
 */
export function roleAccessibleName(labels: RoleLabels, shares: RoleShares | null): string {
  if (!shares) return ROLE_KEYS.map((k) => labels[k]).join(', ')
  const percents = rolePercents(shares)
  return ROLE_KEYS.map((k) => `${labels[k]} ${formatPercent(percents[k] / 100, 0)}`).join(', ')
}
