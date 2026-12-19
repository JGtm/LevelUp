/**
 * Sections rendues d'ExplorerMatchesTable : en-tête (bannière d'équipe, en-têtes triables ou passifs), corps
 * (cellules et surlignage de décile) et pied (compteur ou contenu du consommateur, pagination).
 */
import type { ReactNode } from 'react'
import { flexRender, type Header, type Table } from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import { MAP_CELL_HOST_CLASS } from '@/components/ui/MapNameCell'
import { HeaderLabelTooltip } from '@/lib/table/columnMeta'
import { SORT_ARIA_LABEL_KEYS } from './explorerMatchesClientSort'
import {
  columnHighlightStyle,
  explorerHlExtract,
  isExplorerHighlightKey,
  type ExplorerColumnDeciles,
} from './ExplorerMatchesTable.highlight'
import { HEADER_TH_CLASS, alignClass, teamBannerStyle, widthClass, type ExplorerT } from './ExplorerMatchesTable.logic'
import type { TeamBanner } from './ExplorerMatchesTable.types'

/** Indicateur de tri de la colonne active : ▲ ascendant / ▼ descendant. Rien sur
 *  les colonnes inactives (l'affordance clic vient du <button> + hover). Tokens
 *  semantiques uniquement, aucune couleur. */
function SortIndicator({ dir }: { dir: false | 'asc' | 'desc' }) {
  if (!dir) return null
  return (
    <span aria-hidden="true" className="text-2xs leading-none">
      {dir === 'asc' ? '▲' : '▼'}
    </span>
  )
}

function HeaderCell({ h, t }: { h: Header<ExplorerMatchRow, unknown>; t: ExplorerT }) {
  const content = h.isPlaceholder
    ? null
    : flexRender(h.column.columnDef.header, h.getContext())
  // Aide facultative (V72-04) : portée par le LIBELLÉ lui-même
  // depuis V73-L2 2.4c — plus d'icône ⓘ dans les en-têtes.
  const tip = h.column.columnDef.meta?.headerTooltip
  // Colonne non triable (tableau sans `sortable`, ou colonne
  // d'ouverture) : en-tête statique → libellé passif, donc rendu
  // focusable pour rester atteignable au clavier.
  if (!h.column.getCanSort()) {
    return (
      <th className={`${HEADER_TH_CLASS} ${alignClass(h.column.id)} ${widthClass(h.column.id)}`}>
        <HeaderLabelTooltip text={tip} focusable>
          {content}
        </HeaderLabelTooltip>
      </th>
    )
  }
  const sortDir = h.column.getIsSorted() // false | 'asc' | 'desc'
  const ariaSort =
    sortDir === 'asc' ? 'ascending' : sortDir === 'desc' ? 'descending' : 'none'
  const labelKey = SORT_ARIA_LABEL_KEYS[h.column.id]
  return (
    <th className={`${HEADER_TH_CLASS} ${alignClass(h.column.id)} ${widthClass(h.column.id)}`} aria-sort={ariaSort}>
      {/* Le <th> porte déjà l'alignement (text-right/left). L'aide
          ENVELOPPE le bouton de tri (span sans onClick) : le clic
          trie, le survol/focus du libellé ouvre l'aide. */}
      <HeaderLabelTooltip text={tip}>
        <button
          type="button"
          onClick={h.column.getToggleSortingHandler()}
          aria-label={labelKey ? t('explorer.matches.sort_by', { col: t(labelKey) }) : undefined}
          className={
            'group inline-flex items-center gap-1' +
            ' whitespace-nowrap transition-colors hover:text-foreground' +
            (sortDir ? ' text-foreground' : '')
          }
        >
          {content}
          <SortIndicator dir={sortDir} />
        </button>
      </HeaderLabelTooltip>
    </th>
  )
}

export function MatchesTableHead({
  table,
  teamBanner,
  t,
}: {
  table: Table<ExplorerMatchRow>
  teamBanner: TeamBanner | undefined
  t: ExplorerT
}) {
  const bannerColCount = table.getVisibleLeafColumns().length
  const bannerStyle = teamBannerStyle(teamBanner)
  return (
    <thead className="bg-muted border-b">
      {teamBanner && (
        <tr>
          <th
            colSpan={bannerColCount}
            className="px-3 py-2 text-left text-sm font-bold uppercase tracking-wider"
            style={bannerStyle ?? undefined}
            aria-label={teamBanner.label}
          >
            {teamBanner.label}
          </th>
        </tr>
      )}
      {table.getHeaderGroups().map((hg) => (
        <tr key={hg.id}>
          {hg.headers.map((h) => (
            <HeaderCell key={h.id} h={h} t={t} />
          ))}
        </tr>
      ))}
    </thead>
  )
}

export function MatchesTableBody({
  table,
  rowClassName,
  highlightDeciles,
}: {
  table: Table<ExplorerMatchRow>
  rowClassName: ((row: ExplorerMatchRow) => string | undefined) | undefined
  highlightDeciles: ExplorerColumnDeciles
}) {
  return (
    <tbody className="divide-y divide-border">
      {table.getRowModel().rows.map((row) => (
        <tr key={row.id} className={`group/row transition-colors hover:bg-primary/10 ${rowClassName?.(row.original) ?? ''}`.trim()}>
          {row.getVisibleCells().map((cell) => {
            // MVP/LVP : bande de décile (top 10 % / pire 10 %) par colonne
            // clé surlignée sur tout le scope (style best/worst IMPORTÉ de
            // MatchScoreboard.logic via le sibling highlight, teinte douce).
            // Colonnes non clés / hors bande / neutres → {} (no-op).
            const colId = cell.column.id
            const hlStyle = isExplorerHighlightKey(colId)
              ? columnHighlightStyle(colId, explorerHlExtract[colId](row.original), highlightDeciles)
              : undefined
            return (
              <td
                key={cell.id}
                className={`px-1.5 py-1 whitespace-nowrap border-r border-border last:border-r-0 ${alignClass(colId)} ${widthClass(colId)} ${colId === 'map_ui' ? MAP_CELL_HOST_CLASS : ''}`}
                style={hlStyle}
              >
                {flexRender(cell.column.columnDef.cell, cell.getContext())}
              </td>
            )
          })}
        </tr>
      ))}
    </tbody>
  )
}

/* Pied de tableau. GAUCHE : `footerLeadingSlot` injecté par le consommateur
   (Explorer → bouton Export CSV) ou, à défaut, le compteur « N matchs trouvés ».
   DROITE : contrôles de pagination, uniquement si pagination requise. Le pied
   s'affiche dès qu'il y a de la pagination OU un slot à rendre (le CSV reste
   donc visible même sans pagination, scopes ≤ PAGE_SIZE). */
export function MatchesTableFooter({
  table,
  rowCount,
  showPagination,
  footerLeadingSlot,
  t,
}: {
  table: Table<ExplorerMatchRow>
  rowCount: number
  showPagination: boolean | undefined
  footerLeadingSlot: ReactNode
  t: ExplorerT
}) {
  const pageIndex = table.getState().pagination.pageIndex
  const pageCount = table.getPageCount()
  return (
    <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
      {footerLeadingSlot ?? <span>{t('explorer.matches.count_label', { n: rowCount })}</span>}
      {showPagination && (
        <div className="flex items-center gap-2">
          <button
            type="button"
            className="rounded border border-input px-2 py-1 hover:bg-muted disabled:opacity-50"
            onClick={() => table.previousPage()}
            disabled={!table.getCanPreviousPage()}
          >
            {t('explorer.player.prev_page')}
          </button>
          <span>
            {t('explorer.player.page_info', {
              page: pageIndex + 1,
              total: Math.max(pageCount, 1),
            })}
          </span>
          <button
            type="button"
            className="rounded border border-input px-2 py-1 hover:bg-muted disabled:opacity-50"
            onClick={() => table.nextPage()}
            disabled={!table.getCanNextPage()}
          >
            {t('explorer.player.next_page')}
          </button>
        </div>
      )}
    </div>
  )
}
