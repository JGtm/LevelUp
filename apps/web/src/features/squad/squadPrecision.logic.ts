/**
 * Logique du bloc « Précision » d'Escouade (plan de l'affichage de la précision, 4.5) : une ligne par
 * joueur, rangée dans l'ordre de l'escouade ; l'arme choisie dans la liste décide de la ligne de chacun.
 *
 * Aucune ligne « Toutes armes » ici : chaque joueur porte la sienne (`block.total`) quand le choix est
 * « Toutes armes ». Pour une arme choisie, un joueur sans cette arme est grisé : « film incomplet » si
 * son détail par arme n'est pas lu en entier, « arme non utilisée » sinon.
 */
import { periodContextLabel } from '@/components/shell/_filter_pills/periodLabel'
import type { Locale } from '@/lib/i18n/locale'
import type { SquadPrecision, SquadPrecisionPlayer } from '@/lib/api/types'
import {
  matchesLabel,
  precisionLineRow,
  precisionOffRow,
  type PrecisionRow,
} from '@/components/precision/precisionBlock.logic'

/** Valeur de la liste « Arme » pour « Toutes armes » (identifiant vide de l'API). */
export const ALL_WEAPONS_ID = ''

export interface SquadWeaponOption {
  id: string
  label: string
}

/** Les choix de la liste « Arme » : « Toutes armes » d'abord, puis les armes dans l'ordre de l'API (tirs). */
export function squadWeaponOptions(precision: SquadPrecision | null | undefined): SquadWeaponOption[] {
  const options = (precision?.weapons ?? []).map((w) => ({ id: w.weapon_id ?? ALL_WEAPONS_ID, label: w.label }))
  const seen = new Set<string>()
  return options.filter((o) => (seen.has(o.id) ? false : (seen.add(o.id), true)))
}

/** Le choix existe encore dans la liste ; sinon retour sur « Toutes armes » (l'escouade ou la période a changé). */
export function resolveWeaponChoice(options: readonly SquadWeaponOption[], choice: string): string {
  return options.some((o) => o.id === choice) ? choice : ALL_WEAPONS_ID
}

const sameName = (a: string, b: string) => a.toLowerCase() === b.toLowerCase()

/** Joueurs de l'escouade d'abord (dans `order`), ceux que `order` ne nomme pas ensuite, dans l'ordre servi. */
export function orderSquadPrecisionPlayers(
  players: readonly SquadPrecisionPlayer[] | null | undefined,
  order: readonly string[],
): SquadPrecisionPlayer[] {
  const all = players ?? []
  const rank = (p: SquadPrecisionPlayer) => {
    const i = order.findIndex((g) => sameName(g, p.gamertag))
    return i === -1 ? order.length : i
  }
  return all
    .map((p, i) => ({ p, i }))
    .sort((a, b) => rank(a.p) - rank(b.p) || a.i - b.i)
    .map(({ p }) => p)
}

/** Les lignes du bloc : une par joueur. */
export function squadPrecisionRows(
  precision: SquadPrecision | null | undefined,
  weaponId: string,
  order: readonly string[],
  locale: Locale,
): PrecisionRow[] {
  return orderSquadPrecisionPlayers(precision?.players, order).map((player) => {
    const block = player.block
    const sub = matchesLabel(player.match_count, locale)
    const opts = { key: player.gamertag, label: player.gamertag, sub }
    if (weaponId === ALL_WEAPONS_ID) return precisionLineRow(block.total, locale, opts)
    const line = (block.weapons ?? []).find((w) => (w.weapon_id ?? ALL_WEAPONS_ID) === weaponId)
    if (line) return precisionLineRow(line, locale, opts)
    const reason = block.detail === 'available' ? 'weapon_unused' : 'film_incomplete'
    return precisionOffRow(player.gamertag, player.gamertag, reason, sub)
  })
}

/** La part des têtes existe pour le titre : au moins un joueur la porte (Halo Infinite). */
export function squadPrecisionZonesCapable(precision: SquadPrecision | null | undefined): boolean {
  return (precision?.players ?? []).some((p) => p.block.zones_capable)
}

export interface SquadPrecisionFilters {
  period?: { start_date?: string | null; end_date?: string | null } | null
  sessions?: { picked_sessions?: readonly string[] | null } | null
}

/** Contexte de l'en-tête : le libellé de la période (ou des sessions) des filtres de l'Escouade. */
export function squadPrecisionContext(filters: SquadPrecisionFilters | null | undefined, locale: Locale): string {
  return periodContextLabel(filters?.period, locale, {
    sessions: filters?.sessions?.picked_sessions,
    boundedAsDates: true,
  })
}
