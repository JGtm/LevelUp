/**
 * Logique du bloc « Précision » d'Escouade (plan de l'affichage de la précision, 4.5) : une fiche par joueur,
 * rangée dans l'ordre de l'escouade ; les lignes par rôle sont alignées entre les fiches.
 */
import { periodContextLabel } from '@/components/shell/_filter_pills/periodLabel'
import type { Locale } from '@/lib/i18n/locale'
import type { SquadPrecision, SquadPrecisionPlayer } from '@/lib/api/types'
import {
  precisionRowsFromBlock,
  type PrecisionLineRow,
  type PrecisionRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import { precisionRoleRows } from '@/components/precision/precisionRoles.logic'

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

export interface SquadPrecisionColumn {
  gamertag: string
  /** « Toutes armes » du joueur, « N matchs · X tirs » dessous. */
  total: PrecisionLineRow
  /** Les lignes par rôle, alignées avec celles des autres joueurs. */
  rows: PrecisionRow[]
}

/**
 * Une fiche par joueur, dans l'ordre de l'escouade : « Toutes armes » puis les lignes par rôle d'arme, les mêmes rôles
 * et les mêmes armes sur la même ligne de chaque fiche (ordre du premier joueur sous le tri choisi), grisées là où un
 * joueur n'a pas utilisé le rôle ou l'arme (« film incomplet » si son détail par arme n'est pas lu).
 */
export function squadPrecisionColumns(
  precision: SquadPrecision | null | undefined,
  order: readonly string[],
  options: { sort: PrecisionSort; expanded: ReadonlySet<string>; locale: Locale },
): SquadPrecisionColumn[] {
  const players = orderSquadPrecisionPlayers(precision?.players, order)
  const { sort, expanded, locale } = options
  const rows = precisionRoleRows(
    players.map((p) => p.block),
    { sort, expanded, locale, absent: 'weapon_unused' },
  )
  return players.map((player, i) => ({
    gamertag: player.gamertag,
    total: precisionRowsFromBlock(player.block, sort, locale, { totalWithMatches: true }).total,
    rows: rows[i],
  }))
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
