/**
 * HighlightsTable — le tableau de l'Explorer (`ExplorerMatchesTable`) allégé pour une liste de moments : les
 * colonnes du match qui parlent d'un moment (Rejeu, Date, Carte, Mode, Résultat, F, D, A, FDA, Perf, Rang), les
 * colonnes du moment (Moment, Type, Joueur, Clip), et le lien « Voir dans le rejeu » à l'instant de la ligne. Avec les clips :
 * une case à cocher par moment avant « Rejeu » et la colonne « État » avant « Joueur » (`clipColumns`).
 *
 * Tri et pagination sont ceux du serveur : le tableau rend la page reçue. « Rang » s'affiche mais ne se trie
 * pas (le serveur n'a pas de tri par rang). Pagination et compteur au format de l'Explorer.
 */
import { useMemo, type ReactNode } from 'react'
import type { SortingState } from '@tanstack/react-table'

import { useClipSupport } from '@/features/_shared/clips/useClips'
import { ExplorerMatchesTable, type ExplorerServerList } from '@/features/explorer/ExplorerMatchesTable'
import type { ExplorerMatchRow } from '@/lib/api/types'
import { useInstantLabels } from '@/lib/highlights/useInstantLabels'
import { useAppShellStore } from '@/stores/appShellStore'

import { buildClipLeadingColumns, buildClipStateColumns, clipRowClassName, pickedMomentOf } from './clipColumns'
import { buildHighlightColumns, HIGHLIGHT_COLUMNS_AFTER, HIGHLIGHT_HIDDEN_COLUMNS } from './highlightColumns'
import { HIGHLIGHTS_PAGE_SIZE, momentOf, momentReplaySearch } from './highlightsLogic'
import type { HighlightsText } from './i18n'

export interface HighlightsTableProps {
  playerSlug: string
  t: HighlightsText
  rows: ExplorerMatchRow[]
  /** Nombre total de moments, toutes pages. */
  total: number
  page: number
  onPageChange: (page: number) => void
  sorting: SortingState
  onSortingChange: (next: SortingState) => void
  /** Champs de tri que le serveur annonce ; ils portent les ids des colonnes. */
  sortFields: readonly string[]
  /** Pied de tableau, à gauche : le compteur de moments. */
  footer: ReactNode
}

export function HighlightsTable({
  playerSlug,
  t,
  rows,
  total,
  page,
  onPageChange,
  sorting,
  onSortingChange,
  sortFields,
  footer,
}: HighlightsTableProps) {
  const clips = useClipSupport()
  const { available, canGenerate, t: clipsText } = clips
  const locale = useAppShellStore((s) => s.locale)
  const instantLabels = useInstantLabels()
  const columns = useMemo(
    () => buildHighlightColumns(t, locale, instantLabels, buildClipStateColumns(available, clipsText)),
    [t, locale, instantLabels, available, clipsText],
  )
  const pageMoments = useMemo(() => rows.flatMap((r) => pickedMomentOf(r) ?? []), [rows])
  const leadingColumns = useMemo(() => buildClipLeadingColumns(canGenerate, pageMoments), [canGenerate, pageMoments])
  const rowClassName = useMemo(() => clipRowClassName(clips), [clips])
  // Mémoïsé : le tableau en dépend pour dessiner la colonne « Rejeu ».
  const replayLink = useMemo(
    () => ({
      label: t.columns.viewInReplay,
      search: (row: ExplorerMatchRow) => {
        const moment = momentOf(row)
        return moment ? momentReplaySearch(moment) : undefined
      },
    }),
    [t],
  )
  const server = useMemo<ExplorerServerList>(
    () => ({
      page,
      pageSize: HIGHLIGHTS_PAGE_SIZE,
      total,
      onPageChange,
      sorting,
      onSortingChange,
      sortableColumnIds: sortFields,
    }),
    [page, total, onPageChange, sorting, onSortingChange, sortFields],
  )
  return (
    <ExplorerMatchesTable
      rows={rows}
      playerSlug={playerSlug}
      sortable
      server={server}
      columnVisibility={HIGHLIGHT_HIDDEN_COLUMNS}
      extraColumns={columns}
      leadingColumns={leadingColumns}
      rowClassName={rowClassName}
      extraColumnsAfterId={HIGHLIGHT_COLUMNS_AFTER}
      replayLink={replayLink}
      footerLeadingSlot={footer}
    />
  )
}
