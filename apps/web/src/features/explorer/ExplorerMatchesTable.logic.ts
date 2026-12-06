/**
 * Logique pure d'ExplorerMatchesTable : constantes de mise en page, alignement et largeur par colonne,
 * formatage des valeurs, assemblage des colonnes et décisions d'affichage du pied et de la bannière.
 */
import type { CSSProperties } from 'react'
import type { ColumnDef } from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import { tokenCssVar } from '@/lib/accessibility'
import { INSTANT_COLUMN_IDS } from '@/lib/highlights/instantColumns'
import type { ExplorerManifestKey } from '@/lib/i18n/generated/explorer'
import type { MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import type { ExplorerServerList, TeamBanner } from './ExplorerMatchesTable.types'

/** Traduction d'une clé du manifeste de l'Explorer dans la langue de la page. */
export type ExplorerT = (key: ExplorerManifestKey, values?: Record<string, string | number>) => string
/** Traduction d'une clé du manifeste de la vue de match dans la langue de la page. */
export type MatchViewT = (key: MatchViewManifestKey, values?: Record<string, string | number>) => string

export const PAGE_SIZE = 20

/** Grille de la cellule « Placement » : place, puis case du badge. Même valeur pour toutes les lignes. */
export const PLACE_CELL_COLUMNS = '2.75rem 2.25rem'

/** Une ligne au moins porte une place : sert à masquer la colonne « Placement » quand aucune n'en a. */
export function hasLobbyPlace(rows: readonly Pick<ExplorerMatchRow, 'lobby_rank'>[]): boolean {
  return rows.some((r) => r.lobby_rank != null)
}
export const HISTORY_DATE_OPTS: Intl.DateTimeFormatOptions = {
  day: '2-digit',
  month: '2-digit',
  year: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
}

/** Classe des cellules d'en-tete (partagee entre en-tetes statiques et triables).
 *  SANS `text-align` : l'alignement est appliqué PAR COLONNE via `alignClass`
 *  (numériques à droite, texte à gauche — DEC-ALIGN). */
export const HEADER_TH_CLASS =
  'px-1.5 py-1 whitespace-nowrap text-3xs font-medium text-muted-foreground border-r border-border last:border-r-0'

/** Colonnes NUMÉRIQUES (par id TanStack) alignées à DROITE (en-tête ET cellules).
 *  Les autres colonnes (texte : date, carte, playlist, mode, contexte, résultat,
 *  dominance, rang, note) restent à gauche. Jamais centré (DEC-ALIGN). */
const RIGHT_ALIGNED_COLUMNS = new Set<string>([
  'kills',
  'deaths',
  'assists',
  'kda',
  'score_label',
  'personal_score',
  'duration_seconds',
  'perf_score',
  'delta_perf',
  'team_mmr',
  'enemy_mmr',
  'delta_mmr',
  // Colonnes injectées par la liste des temps forts (chrono du moment, durée du clip).
  'moment',
  'clip_duration',
  // Les colonnes « à l'instant » de cette liste ; la dominance, du texte, reste à gauche.
  ...INSTANT_COLUMN_IDS.filter((id) => id !== 'instant_dominance'),
])

/** Colonnes dont le contenu est UNE icône plus étroite que leur en-tête : en-tête ET
 *  cellules sont centrés (l'icône « Rejeu » restait collée à gauche d'une colonne que
 *  le mot « Rejeu » élargit). Exception à DEC-ALIGN, qui ne vise que les nombres. */
const CENTERED_COLUMNS = new Set<string>(['replay'])

/** Classe d'alignement horizontal d'une colonne selon son id (droite si
 *  numérique, centré pour une colonne d'icône large, gauche sinon). */
export function alignClass(colId: string): string {
  if (CENTERED_COLUMNS.has(colId)) return 'text-center'
  return RIGHT_ALIGNED_COLUMNS.has(colId) ? 'text-right' : 'text-left'
}

/** Colonnes ICÔNE (en-tête vide, contenu = une seule icône de 16 px).
 *
 *  Elles ont besoin d'une largeur RÉSERVÉE. Le tableau est en `w-full` avec une
 *  largeur automatique : quand la place manque, le navigateur comprime en priorité
 *  les colonnes sans contenu textuel. Le lien/bouton étant un conteneur `flex`,
 *  l'icône est un élément flexible et se laissait écraser jusqu'à disparaître —
 *  colonne présente dans le DOM, logo invisible à l'écran (constaté 2026-07-26 sur
 *  l'Explorer, mode sombre). Le `<svg>` inline de la colonne « ouvrir » y résistait
 *  mieux qu'un `<img>`, d'où un symptôme sur une seule des deux colonnes.
 *
 *  `w-8` = 32 px : couvre le plus large des deux contenus (le logotype de 20 px)
 *  plus les 2×6 px de `px-1.5` du gabarit commun. On réserve la largeur ICI plutôt
 *  que d'élargir le rembourrage global, qui décollerait tout le reste du tableau de
 *  ses bordures. (Passé de `w-9` à `w-8` avec le resserrage du padding — V73-L2 2.4b.) */
const ICON_COLUMN_WIDTHS: Record<string, string> = {
  // Icône carrée 14 px (<svg> inline) + les 2x6 px de px-1.5.
  open: 'w-8',
  // Logotype 20x16 (ratio natif 2.25 respecté via object-contain) + px-1.5.
  waypoint: 'w-8',
}

/** Classe de largeur d'une colonne : réservée pour les colonnes icône, libre sinon. */
export function widthClass(colId: string): string {
  return ICON_COLUMN_WIDTHS[colId] ?? ''
}

/** id d'une colonne TanStack (accessorKey ou id explicite type 'open'). */
export function columnIdOf(c: ColumnDef<ExplorerMatchRow>): string | undefined {
  return (c as { id?: string }).id ?? (c as { accessorKey?: string }).accessorKey
}

export function fmtMmr(v: number | null | undefined, intlTag: string): string {
  if (v === undefined || v === null) return '-'
  return Math.round(v).toLocaleString(intlTag)
}

const NAME_TRUNCATE_MAX = 12

// Tronque un libellé à NAME_TRUNCATE_MAX caractères en remplaçant le dernier
// par "..." (3 points). Si le libellé est plus court ou vide, retourne tel quel.
export function truncateName(s: string | null | undefined): string {
  if (!s) return '-'
  if (s.length <= NAME_TRUNCATE_MAX) return s
  return s.slice(0, NAME_TRUNCATE_MAX - 1) + '...'
}

/** Options d'assemblage des colonnes fournies par le consommateur du tableau. */
export interface ColumnMergeOptions {
  extraColumns?: ColumnDef<ExplorerMatchRow>[]
  extraColumnsAfterId?: string
  leadingColumns?: ColumnDef<ExplorerMatchRow>[]
  sortable?: boolean
  server?: ExplorerServerList
}

// Insère les colonnes injectées par le consommateur après `extraColumnsAfterId`
// (ou en fin), puis active le tri sur TOUTES les colonnes de données quand
// `sortable` (mode Matchs) ; la colonne d'ouverture reste non triable. Les
// autres consommateurs (mode Joueur ally/ennemi, vue session) ne passent pas
// `sortable` → colonnes non triables, en-têtes statiques (comportement inchangé).
// Une colonne injectée (`extraColumns`) SANS accessorKey/accessorFn (ex. « Δ rang »
// de SessionMatchesTable) n'a pas de valeur triable — un `enableSorting: false`
// explicite posé par le consommateur est RESPECTÉ (pas écrasé) pour éviter un
// en-tête faussement triable (clic sans effet, cf. SessionMatchesTable.tsx).
export function mergeColumns(
  baseColumns: ColumnDef<ExplorerMatchRow>[],
  { extraColumns, extraColumnsAfterId, leadingColumns, sortable, server }: ColumnMergeOptions,
): ColumnDef<ExplorerMatchRow>[] {
  const merged = [...(leadingColumns ?? []), ...(() => {
    if (!extraColumns?.length) return baseColumns
    const idx = extraColumnsAfterId
      ? baseColumns.findIndex((c) => columnIdOf(c) === extraColumnsAfterId)
      : -1
    if (idx === -1) return [...baseColumns, ...extraColumns]
    return [...baseColumns.slice(0, idx + 1), ...extraColumns, ...baseColumns.slice(idx + 1)]
  })()]
  return merged.map((c) => {
    const explicitlyDisabled = (c as { enableSorting?: boolean }).enableSorting === false
    return {
      ...c,
      enableSorting:
        sortable === true &&
        columnIdOf(c) !== 'open' &&
        columnIdOf(c) !== 'waypoint' &&
        !explicitlyDisabled &&
        (server === undefined || server.sortableColumnIds.includes(columnIdOf(c) ?? '')),
    }
  })
}

/** Le pied porte la pagination : liste du serveur plus longue qu'une page, ou tableau local forcé ou plus long
 *  que PAGE_SIZE. */
export function shouldShowPagination(
  rowCount: number,
  alwaysShowPagination: boolean | undefined,
  server: ExplorerServerList | undefined,
): boolean | undefined {
  return server
    ? server.total > server.pageSize
    : (alwaysShowPagination && rowCount > 0) || rowCount > PAGE_SIZE
}

// Bannière d'équipe (variant ally/enemy) : couleur pleine (flat) sur token
// team-ally/team-enemy, configurable via réglages accessibilité.
export function teamBannerStyle(teamBanner: TeamBanner | undefined): CSSProperties | null {
  return teamBanner
    ? (() => {
        const teamColor = tokenCssVar(teamBanner.variant === 'ally' ? 'team-ally' : 'team-enemy')
        return {
          background: `color-mix(in oklab, ${teamColor} 35%, transparent)`,
          borderBottom: `2px solid color-mix(in oklab, ${teamColor} 55%, transparent)`,
          color: `color-mix(in oklab, ${teamColor} 80%, var(--foreground))`,
        }
      })()
    : null
}
