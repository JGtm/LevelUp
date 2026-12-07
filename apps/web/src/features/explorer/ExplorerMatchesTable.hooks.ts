/**
 * Hooks d'ExplorerMatchesTable : navigation contextuelle vers un match, colonnes du tableau (propres puis
 * celles du consommateur) et état TanStack (tri, pagination, visibilité) local ou tenu par le serveur.
 */
import { useCallback, useMemo, useState } from 'react'
import {
  type ColumnDef,
  type SortingState,
  getCoreRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useReactTable,
} from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { useFieldMappings } from '@/lib/i18n/fieldMappings'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'
import { useNavigateToMatch } from '@/lib/match-nav/useNavigateToMatch'
import { filterContextToMatchFilterSpec } from '@/lib/match-nav/fromFilterContext'
import { labelsOfOptions } from '@/lib/match-nav/navContext'
import { useSoloFilterStore } from '@/stores/soloFilterStore'
import { useProvidesTeamMmr } from '@/lib/damage/effectiveHp'
import { useCapability } from '@/lib/capabilities/capabilities'
import { buildBaseColumns } from './ExplorerMatchesTable.columns'
import { PAGE_SIZE, hasLobbyPlace, mergeColumns, type ExplorerT, type MatchViewT } from './ExplorerMatchesTable.logic'
import type { ExplorerMatchesTableProps } from './ExplorerMatchesTable.types'

/** Ouvre un match avec la navigation contextuelle (liste des matchs du périmètre, filtres, libellé). */
function useGoToMatch({
  rows,
  playerSlug,
  contextDescriptor,
  filterSpecOverride,
}: Pick<ExplorerMatchesTableProps, 'rows' | 'playerSlug' | 'contextDescriptor' | 'filterSpecOverride'>) {
  const navigateToMatch = useNavigateToMatch(playerSlug)
  const filterContext = useSoloFilterStore((s) => s.filterContext)
  // Options du filtre global (clé -> libellé dans la langue de la page) : le descripteur de retour du
  // match affiche le libellé, pas la clé (nom de la langue par défaut).
  const availableOptions = useSoloFilterStore((s) => s.resolvedContext?.available_options)
  const allMatchIds = useMemo(() => rows.map((r) => r.match_id), [rows])
  // useCallback obligatoire : goToMatch est référencé dans le cell renderer du
  // useMemo `columns` ci-dessous. Sans ça, le closure figé au 1er render garde
  // les `allMatchIds` initiaux (pré-filtre) → nav contextuelle hors scope.
  return useCallback(
    (matchId: string) => {
      // Phase 4 : filterSpecOverride (filtres Explorer locaux) prime sur la
      // dérivation soloFilterStore (vide en contexte Explorer).
      const filterSpec =
        filterSpecOverride ??
        filterContextToMatchFilterSpec(filterContext, {
          playlistLabels: labelsOfOptions(availableOptions?.playlists),
          modeLabels: labelsOfOptions(availableOptions?.modes),
        }) ??
        undefined
      navigateToMatch(matchId, {
        source: 'explorer',
        matchIds: allMatchIds,
        filterSpec,
        contextDescriptor,
      })
    },
    [navigateToMatch, allMatchIds, filterContext, availableOptions, contextDescriptor, filterSpecOverride],
  )
}

/** Langue de la page et traductions, lues une fois par le composant racine. */
export interface TableI18n {
  t: ExplorerT
  tMV: MatchViewT
  locale: Locale
  intlLocale: string
}

/** Colonnes du tableau : colonnes propres (mémoïsées sur la langue, les libellés et les préférences), puis
 *  colonnes du consommateur et règle de tri par colonne. */
export function useExplorerMatchesColumns(props: ExplorerMatchesTableProps, { t, tMV, locale, intlLocale }: TableI18n) {
  const { playerSlug, extraColumns, extraColumnsAfterId, leadingColumns, sortable, server, replayLink } = props
  const { data: mappings } = useFieldMappings()
  const mapAssets = mappings?.assets?.['map']
  const playlistAssets = mappings?.assets?.['playlist']
  const labelOfMap = (mapUI: string) => mapAssets?.[mapUI]?.label ?? mapUI
  const labelOfPlaylist = (p?: string | null) => (p ? (playlistAssets?.[p]?.label ?? p) : '-')

  // Title-agnostic : les 3 colonnes MMR n'ont de sens que si le titre courant
  // fournit un MMR par match (gating via capability, jamais via slug). Faux pour
  // Halo 5 → on retire les colonnes MMR équipe / MMR adv. / ΔMMR.
  const providesTeamMmr = useProvidesTeamMmr()
  // KDA NET ((k+a/3)−d) pour les deux titres (valeur API Infinite / FDA Halo 5),
  // potentiellement négatif → échelle divergente autour de 0 (jamais kdScale).
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  const currentTitleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const goToMatch = useGoToMatch(props)

  // Labels outcome (pas de Badge, juste texte coloré comme Squad)
  const outcomeLabels: Record<'win' | 'loss' | 'draw' | 'dnf', string> = {
    win: t('explorer.matches.outcome_win'),
    loss: t('explorer.matches.outcome_loss'),
    draw: t('explorer.matches.outcome_draw'),
    dnf: t('explorer.matches.outcome_dnf'),
  }

  const baseColumns = useMemo<ColumnDef<ExplorerMatchRow>[]>(
    () =>
      buildBaseColumns({
        t,
        tMV,
        locale,
        intlLocale,
        labelOfMap,
        labelOfPlaylist,
        goToMatch,
        playerSlug,
        currentTitleSlug,
        theme,
        replayLink,
        outcomeLabels,
        providesTeamMmr,
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [intlLocale, mapAssets, playlistAssets, locale, goToMatch, providesTeamMmr, playerSlug, theme, currentTitleSlug, replayLink],
  )

  return useMemo<ColumnDef<ExplorerMatchRow>[]>(
    () => mergeColumns(baseColumns, { extraColumns, extraColumnsAfterId, leadingColumns, sortable, server }),
    [baseColumns, extraColumns, extraColumnsAfterId, leadingColumns, sortable, server],
  )
}

/** Instance TanStack du tableau : tri et pagination locaux, ou relayés au serveur quand `server` est posé. */
export function useExplorerMatchesReactTable(
  rows: ExplorerMatchRow[],
  columns: ColumnDef<ExplorerMatchRow>[],
  { defaultSort, defaultPageSize, columnVisibility, server }: ExplorerMatchesTableProps,
) {
  // Colonne « Ouvrir sur Halo Waypoint » (I19) : gating par capability (déclarée
  // par les DEUX titres depuis le 2026-07-24, cf. registry.go CapWaypointMatchURL)
  // ET par préférence LOCALE (Apparence → « Colonne Halo Waypoint sur les listes
  // de matchs », défaut ON).
  const waypointCapability = useCapability('waypoint_match_url')
  // Colonne « Rejeu » : porte de TITRE (cf. en-tête). La porte de LIGNE (`has_replay`)
  // vit dans MatchReplayLink.
  const replayCapability = useCapability('replay')
  const showWaypointColumnPref = useSettingsDraftStore((s) => s.localUiPrefs.showWaypointColumn)

  // Tri CLIENT possédé par le tableau (mode Matchs). Défaut : date descendante —
  // reproduit l'ordre backend (les 10000 plus récents) au 1er rendu. Un
  // consommateur dont l'ordre initial diffère (session ASC, listes curées
  // Carrière) le surcharge via `defaultSort`.
  const [sorting, setSorting] = useState<SortingState>(defaultSort ?? [{ id: 'start_time', desc: true }])

  // Pagination simple : taille de page fixe (defaultPageSize en mode Joueur,
  // sinon PAGE_SIZE=20). La navigation par page suffit pour parcourir tous les
  // matchs — pas d'expander redondant (cf. retour user : 2 contrôles = confusion).
  const [pagination, setPagination] = useState({
    pageIndex: 0,
    pageSize: defaultPageSize ?? PAGE_SIZE,
  })

  // Visibilité de la colonne « Ouvrir sur Halo Waypoint » : capability ET
  // préférence locale. Fusionnée avec `columnVisibility` (prop consommateur),
  // qui garde PRIORITÉ (une vue peut la masquer explicitement par ce prop).
  const internalColumnVisibility = useMemo(
    () => ({
      waypoint: waypointCapability && showWaypointColumnPref,
      replay: replayCapability,
      // « Placement » : seulement quand au moins une ligne porte une place (le serveur ne la sert que pour
      // l'Explorateur et la vue session) ; une colonne vide ne dirait rien.
      lobby_rank: hasLobbyPlace(rows),
    }),
    [waypointCapability, showWaypointColumnPref, replayCapability, rows],
  )

  return useReactTable<ExplorerMatchRow>({
    data: rows,
    columns,
    // columnVisibility piloté par le parent (prop) : pas de toggle interne donc pas
    // de onColumnVisibilityChange. Défaut {} = toutes visibles (sauf `waypoint`,
    // géré par internalColumnVisibility).
    state: {
      pagination: server ? { pageIndex: server.page - 1, pageSize: server.pageSize } : pagination,
      columnVisibility: { ...internalColumnVisibility, ...(columnVisibility ?? {}) },
      sorting: server ? server.sorting : sorting,
    },
    // Serveur : le tableau ne trie ni ne découpe, il rend la page reçue et relaie les demandes.
    manualSorting: server !== undefined,
    manualPagination: server !== undefined,
    pageCount: server ? Math.ceil(server.total / server.pageSize) : undefined,
    onPaginationChange: server
      ? (updater) => {
          const next = typeof updater === 'function' ? updater({ pageIndex: server.page - 1, pageSize: server.pageSize }) : updater
          server.onPageChange(next.pageIndex + 1)
        }
      : setPagination,
    // Tri CLIENT : toutes les lignes du scope sont chargées (cap 10000) et
    // paginées côté client, donc getSortedRowModel trie localement TOUTES les
    // colonnes — instantané. Défaut numérique/date = descendant au 1er clic
    // (colonnes texte : sortDescFirst:false). enableSortingRemoval:false garde un
    // tri toujours actif. Le tri n'est effectif que si des colonnes sont triables
    // (sortable=true) ; sinon getSortedRowModel est un no-op (ordre backend intact).
    onSortingChange: server
      ? (updater) => server.onSortingChange(typeof updater === 'function' ? updater(server.sorting) : updater)
      : setSorting,
    enableSortingRemoval: false,
    sortDescFirst: true,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
  })
}
