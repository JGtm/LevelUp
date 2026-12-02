/**
 * highlightColumns — les colonnes du MOMENT que la liste des temps forts ajoute à celles du match du
 * tableau de l'Explorer, et les colonnes du match qu'elle masque pour rester lisible.
 *
 * Ordre à l'écran (maquette) : [case] | Rejeu | Moment | Type | [État] | Joueur | Clip | Date | Carte | Mode | Résultat | F | D |
 * A | FDA | Perf | Rang. Les colonnes du moment sont insérées juste après « Rejeu » (extraColumnsAfterId). Les colonnes des
 * clips (case à cocher avant « Rejeu », « État » avant « Joueur ») viennent de clipColumns ; sans clips elles n'existent pas.
 */
import type { ColumnDef } from '@tanstack/react-table'

import type { ExplorerMatchRow, HighlightMoment } from '@/lib/api/types'
import { clipSecondsOf } from '@/lib/highlights/clipDuration'
import { formatClock } from '@/lib/replay/replayLogic'

import type { HighlightsText } from './i18n'
import { momentClockMs, momentOf } from './highlightsLogic'

/** Colonnes du tableau de l'Explorer qui n'ont pas leur place dans une liste de moments. */
export const HIGHLIGHT_HIDDEN_COLUMNS: Readonly<Record<string, false>> = {
  open: false,
  waypoint: false,
  playlist_label: false,
  is_with_friends: false,
  dominance_flag: false,
  score_label: false,
  personal_score: false,
  duration_seconds: false,
  delta_perf: false,
  rating_type: false,
  team_mmr: false,
  enemy_mmr: false,
  delta_mmr: false,
}

/** La colonne d'Explorer après laquelle s'insèrent les colonnes du moment. */
export const HIGHLIGHT_COLUMNS_AFTER = 'replay'

/** Rendu d'une cellule du moment : « - » quand la ligne n'en porte pas. */
function cellule(row: ExplorerMatchRow, rendu: (m: HighlightMoment) => string | null): string {
  const m = momentOf(row)
  return (m && rendu(m)) ?? '-'
}

/**
 * Les colonnes du moment. Chaque colonne porte une valeur d'accès : le tableau ne peut trier que ce qu'il
 * sait lire, même si le tri lui-même est celui du serveur (`manualSorting`).
 */
export function buildHighlightColumns(
  t: HighlightsText,
  stateColumns: readonly ColumnDef<ExplorerMatchRow>[] = [],
): ColumnDef<ExplorerMatchRow>[] {
  return [
    {
      id: 'moment',
      accessorFn: (r) => {
        const m = momentOf(r)
        return m ? momentClockMs(m) : null
      },
      header: t.columns.moment,
      meta: { headerTooltip: t.columns.momentHelp },
      sortDescFirst: false,
      cell: (ctx) => (
        <span className="font-mono tabular-nums">
          {cellule(ctx.row.original, (m) => {
            const ms = momentClockMs(m)
            return ms === null ? null : formatClock(ms)
          })}
        </span>
      ),
    },
    {
      id: 'kind',
      accessorFn: (r) => momentOf(r)?.kind_label,
      header: t.columns.kind,
      sortDescFirst: false,
      cell: (ctx) => cellule(ctx.row.original, (m) => m.kind_label),
    },
    ...stateColumns,
    {
      id: 'player',
      accessorFn: (r) => momentOf(r)?.gamertag,
      header: t.columns.player,
      sortDescFirst: false,
      cell: (ctx) => cellule(ctx.row.original, (m) => m.gamertag ?? null),
    },
    {
      id: 'clip_duration',
      accessorFn: (r) => {
        const m = momentOf(r)
        return m ? clipSecondsOf(m) : undefined
      },
      header: t.columns.clip,
      meta: { headerTooltip: t.columns.clipHelp },
      cell: (ctx) => (
        <span className="font-mono tabular-nums">{cellule(ctx.row.original, (m) => `${clipSecondsOf(m)} s`)}</span>
      ),
    },
  ]
}
