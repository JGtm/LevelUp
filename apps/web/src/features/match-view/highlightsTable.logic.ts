/**
 * highlightsTable.logic — LES COLONNES DU TABLEAU DES TEMPS FORTS D'UN MATCH, hors de tout composant : leur ordre,
 * leur tri, et l'emplacement des colonnes qu'un autre lot y ajoute.
 *
 * LE TABLEAU EST CELUI DE L'EXPLORER, ALLÉGÉ : pas de colonne du match (c'en est un seul). Colonnes : « Rejeu »,
 * « Moment » (le chrono du match au début du moment), « Type », « Joueur » et « Clip » (la durée proposée), puis les colonnes
 * « à l'instant » (état du match au début du moment : Score, Dominance, F, D, A, FDA ; `lib/highlights/instantColumns`).
 *
 * L'EMPLACEMENT DES COLONNES À VENIR. La génération des clips (case à cocher, état du clip, « Ignorer ») s'ajoute par
 * `extraColumns`, chacune posée APRÈS une colonne de base (`after`) ou en tête (`'start'`) : le tableau n'est pas à
 * refaire, comme le tableau de l'Explorer reçoit les colonnes de la vue de session (`extraColumnsAfterId`). Une
 * colonne ajoutée ne se trie pas ; son en-tête et ses cellules sont celles de l'appelant.
 */
import type { ReactNode } from 'react'

import type { HighlightMoment } from '@/lib/api/types'
import { clipSecondsOf } from '@/lib/highlights/clipDuration'
import { buildInstantColumns } from '@/lib/highlights/instantColumns'
import type { InstantLabels } from '@/lib/highlights/useInstantLabels'
import type { Locale } from '@/lib/i18n/locale'
import { momentClockMs } from '@/lib/highlights/highlightsLogic'
import type { SortColumn } from '@/lib/table/useColumnSort'

/** Les colonnes de base, dans l'ordre du tableau. */
export const HIGHLIGHT_BASE_COLUMNS = ['replay', 'moment', 'kind', 'player', 'clip'] as const
export type HighlightColumnId = (typeof HIGHLIGHT_BASE_COLUMNS)[number]

/** Les colonnes qui se trient : toutes sauf « Rejeu ». */
export type HighlightSortKey = Exclude<HighlightColumnId, 'replay'>

export const HIGHLIGHT_SORT_COLUMNS: Readonly<Record<HighlightSortKey, SortColumn<HighlightMoment>>> = {
  moment: { value: momentClockMs, firstDir: 'asc' },
  kind: { value: (m) => m.kind_label, firstDir: 'asc' },
  // Un joueur sans nom passe en dernier dans les deux sens (`useColumnSort`).
  player: { value: (m) => m.gamertag ?? null, firstDir: 'asc' },
  clip: { value: clipSecondsOf, firstDir: 'desc' },
}

/** Une colonne ajoutée par l'appelant, hors des cinq de base. */
export interface HighlightExtraColumn {
  id: string
  header: ReactNode
  cell: (moment: HighlightMoment) => ReactNode
  /** Posée après cette colonne de base ; `'start'` la met en tête. */
  after: HighlightColumnId | 'start'
  /** Colonne de chiffres : en-tête et cellules alignés à droite, comme les colonnes de base qui en sont. */
  numeric?: boolean
  /** Aide de l'en-tête, affichée au survol. */
  help?: string
}

/** Une colonne du tableau rendu : une de base, ou une ajoutée. */
export type HighlightColumn =
  | { kind: 'base'; id: HighlightColumnId }
  | { kind: 'extra'; extra: HighlightExtraColumn }

/** Les colonnes « à l'instant » de l'onglet Médias (même module), posées après « Clip ». */
export function instantExtraColumns(locale: Locale, labels: InstantLabels): HighlightExtraColumn[] {
  return buildInstantColumns(locale, labels).map((c) => ({
    id: c.id, header: c.header, help: c.help, cell: c.cell, after: 'clip', numeric: c.numeric,
  }))
}

/** orderedColumns range les colonnes de base et les colonnes ajoutées, dans l'ordre du tableau. */
export function orderedColumns(extras: readonly HighlightExtraColumn[] = []): HighlightColumn[] {
  const at = (after: HighlightExtraColumn['after']): HighlightColumn[] =>
    extras.filter((e) => e.after === after).map((extra) => ({ kind: 'extra', extra }))
  return [
    ...at('start'),
    ...HIGHLIGHT_BASE_COLUMNS.flatMap((id): HighlightColumn[] => [{ kind: 'base', id }, ...at(id)]),
  ]
}
