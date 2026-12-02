/* eslint-disable max-lines -- 2026-09-06 (revue R1 du lot v2 D, constat C8) : 839 lignes de code pour le tableau de matchs de l'Explorer (colonnes, tri client, filtres, rendu). RETRAIT MESURABLE : la table de colonnes sort dans un `_columns.ts` et le fichier repasse sous 500 — hors perimetre du lot v2 D (modele web du rejeu), qui n'y touche que par le merge du lot C. */
/**
 * ExplorerMatchesTable — tableau historique mode "Matchs" de l'Explorer.
 *
 * Pattern visuel STRICTEMENT aligné sur features/squad/SquadSynergyHistoryTable.tsx :
 *  - thead : `bg-muted border-b`, th `px-3 py-2 text-left whitespace-nowrap
 *    text-xs font-medium text-muted-foreground border-r border-border last:border-r-0`
 *  - tbody : row `transition-colors hover:bg-primary/10` (pas d'onClick ni
 *    role="button" : ouverture du match exclusivement via l'icône de la
 *    1re colonne pour éviter les ouvertures accidentelles).
 *  - td : `px-3 py-2 whitespace-nowrap border-r border-border last:border-r-0`
 *  - outcome rendu en texte coloré via getOutcomeColor (pas de Badge, pas de tinting)
 *  - bouton "Ouvrir" en début de ligne — seul déclencheur de navigation
 *  - formatDate + formatDurationMinSec pour les colonnes formatées
 *  - useFieldMappings pour libellés map/playlist
 *  - Playlist + Mode tronqués à 12 chars (truncateName) avec tooltip natif
 *    sur le label complet via attribut HTML `title`.
 *
 * Colonnes : Ouvrir | Waypoint | Rejeu | Date | Carte | Playlist | Mode | Contexte |
 *            Résultat | Dominance | K | D | A | FDA | Score | Durée |
 *            Perf (color) | ΔPerf | Rang | MMR équipe | MMR adv. | ΔMMR
 *
 * Colonne « Waypoint » (I19) : lien externe vers la page de détail du match sur
 * Halo Waypoint, gatée par la capability `waypoint_match_url` (déclarée par les
 * DEUX titres depuis le 2026-07-24) ET par la préférence locale
 * `localUiPrefs.showWaypointColumn` (Settings → Apparence, défaut ON).
 *
 * Colonne « Rejeu » : lien interne vers la page de rejeu 2D, via le composant partagé
 * `lib/match-nav/MatchReplayLink`. DEUX PORTES depuis le 2026-09-05 (registre L5) : la
 * capability `replay` du TITRE masque la colonne entière (un titre sans décodeur de film
 * n'aura jamais d'artefact — la colonne serait vide à perpétuité), et la donnée
 * `has_replay` décide LIGNE PAR LIGNE si l'icône est rendue.
 */
import { useCallback, useMemo, useState, type ReactNode } from 'react'
import {
  type ColumnDef,
  type SortingState,
  flexRender,
  getCoreRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useReactTable,
} from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import { useFieldMappings } from '@/lib/i18n/fieldMappings'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'
import { localizeTierLabel, skillTierSortValue } from '@/lib/skillTiers'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { asDominance } from '@/components/charts/outcomeSequence'
import { DOMINANCE_COLOR_TOKENS, DOMINANCE_LABEL_KEYS } from '@/lib/narrative/dominance'
import { OVERTIME_COLOR_TOKEN, overtimeLabel, overtimeTooltip } from '@/lib/narrative/overtime'
import { mmrDeltaScale, kdaDivergentScale } from '@/lib/accessibility/scales'
import { formatFda } from '@/lib/fda'
import { INSTANT_COLUMN_IDS } from '@/lib/highlights/instantColumns'
import { getOutcomeColor, outcomeKey } from '@/lib/outcome-color'
import { formatDate, formatDurationMMSS, displayRatingLabel, intlLocale as toIntlLocale } from '@/lib/formatters'
import { useNavigateToMatch } from '@/lib/match-nav/useNavigateToMatch'
import { filterContextToMatchFilterSpec } from '@/lib/match-nav/fromFilterContext'
import { labelsOfOptions, type ContextDescriptor, type MatchNavFilterSpec } from '@/lib/match-nav/navContext'
import { buildWaypointMatchUrl, waypointLogoSrc } from '@/lib/match-nav/waypointUrl'
import { MatchReplayLink } from '@/lib/match-nav/MatchReplayLink'
import { MAP_CELL_HOST_CLASS, MapNameCell } from '@/components/ui/MapNameCell'
import { useSoloFilterStore } from '@/stores/soloFilterStore'
import { useProvidesTeamMmr } from '@/lib/damage/effectiveHp'
import { useCapability } from '@/lib/capabilities/capabilities'
import { formatMessage } from '@/lib/i18n/format'
import { HeaderLabelTooltip } from '@/lib/table/columnMeta'
import { explorerManifest, type ExplorerManifestKey } from '@/lib/i18n/generated/explorer'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import {
  NUMERIC_SORT,
  SORT_ARIA_LABEL_KEYS,
  dateTimeSortingFn,
  localeTextSortingFn,
} from './explorerMatchesClientSort'
import {
  columnHighlightStyle,
  computeColumnDeciles,
  explorerHlExtract,
  isExplorerHighlightKey,
} from './ExplorerMatchesTable.highlight'
import {
  hasPerfPlacementSignal,
  hasPlacementSignal,
  PlacementPendingCell,
} from './ExplorerMatchesTable.placement'

const PAGE_SIZE = 20
const HISTORY_DATE_OPTS: Intl.DateTimeFormatOptions = {
  day: '2-digit',
  month: '2-digit',
  year: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
}

/**
 * Tri et pagination TENUS PAR LE SERVEUR : la liste n'est pas chargée d'un coup (liste des temps forts de
 * Médias, une ligne par moment et plusieurs moments par match). Le tableau rend la page reçue ; un clic sur
 * un en-tête ou sur une flèche de page appelle le consommateur, qui relit une autre page.
 */
export interface ExplorerServerList {
  /** Page affichée, à partir de 1. */
  page: number
  pageSize: number
  /** Nombre total de lignes, toutes pages. */
  total: number
  onPageChange: (page: number) => void
  sorting: SortingState
  onSortingChange: (next: SortingState) => void
  /** Colonnes que le serveur sait trier (ids de colonne) : les autres ont un en-tête passif. */
  sortableColumnIds: readonly string[]
}

/** Bannière d'équipe affichée en 1ère ligne du thead (variant ally/enemy).
 *  Couleur pleine (flat) color-mix sur token team-ally / team-enemy,
 *  configurable par les réglages d'accessibilité du joueur. Utilisé en mode
 *  Joueur pour distinguer les tableaux "matchs où la cible était alliée" vs
 *  "ennemie". */
export interface TeamBanner {
  variant: 'ally' | 'enemy'
  label: string
}

interface Props {
  rows: ExplorerMatchRow[]
  playerSlug: string
  teamBanner?: TeamBanner
  /** Descriptor typé propagé dans le matchNavContext (Phase 2c) — détermine
   *  le label compact "Matchs <ctx> X/Y" affiché dans la nav bar de la page
   *  match-view. Si undefined, pas de label spécifique (fallback Q25 global). */
  contextDescriptor?: ContextDescriptor
  /** filterSpec explicite à propager dans le matchNavContext (Phase 4). Quand
   *  fourni, prime sur la dérivation depuis le soloFilterStore — permet à
   *  l'Explorer de piloter la nav contextuelle depuis SES filtres locaux (et
   *  non le store global, vide en contexte Explorer). Les tables mode Joueur
   *  ne le passent pas → fallback soloFilterStore inchangé. */
  filterSpecOverride?: MatchNavFilterSpec
  /** Forcer l'affichage du bloc pagination même si rows.length ≤ PAGE_SIZE.
   *  Utile en mode Joueur (tableaux ally/enemy) pour rendre la pagination
   *  toujours visible indépendamment du volume de données. */
  alwaysShowPagination?: boolean
  /** Taille de page initiale (par défaut PAGE_SIZE=20). Quand inférieure à
   *  PAGE_SIZE, un bouton "Voir tout" est affiché pour passer au mode plein
   *  (PAGE_SIZE). Mode Joueur Explorer utilise 10 pour réduire la densité. */
  defaultPageSize?: number
  /** Visibilité des colonnes (état TanStack). Clé = id de colonne (accessorKey,
   *  ou 'open' pour la 1re colonne), valeur `false` = masquée. Permet à un
   *  consommateur (ex. vue comparaison session en panneaux 50%) de réduire le set
   *  de colonnes SANS dupliquer le tableau ni changer le style. Défaut : toutes
   *  visibles (aucun impact sur la page Explorer). */
  columnVisibility?: Record<string, boolean>
  /** Colonnes SUPPLÉMENTAIRES injectées par le consommateur, insérées juste après
   *  la colonne d'id `extraColumnsAfterId` (ou en fin si absent/non trouvé). Permet
   *  à la vue session d'ajouter une colonne « Δ rang » SANS l'exposer sur la page
   *  Explorer (qui ne passe pas cette prop). Défaut : aucune. */
  extraColumns?: ColumnDef<ExplorerMatchRow>[]
  extraColumnsAfterId?: string
  /** Colonnes posées AVANT toutes les autres (case à cocher d'une liste de moments). Défaut : aucune. */
  leadingColumns?: ColumnDef<ExplorerMatchRow>[]
  /** Classe ajoutée à la ligne d'une donnée (ligne choisie : fond teinté). Défaut : aucune. */
  rowClassName?: (row: ExplorerMatchRow) => string | undefined
  /** Active le tri CLIENT par clic sur les en-tetes, sur TOUTES les colonnes
   *  (getSortedRowModel TanStack). Le tableau possede son propre etat de tri
   *  (defaut : date descendante, comme l'ordre backend — surchargeable via
   *  `defaultSort`). Chaque colonne trie sur sa valeur SOUS-JACENTE (numerique /
   *  timestamp / alpha / champ brut), jamais le libelle formate. Toutes les lignes
   *  du scope doivent etre chargees d'un coup (cap 10000 en mode Matchs) — le tri
   *  est purement client. Cas extreme : si un scope depasse 10000 matchs, seules
   *  les 10000 plus recentes sont chargees donc triees (le compteur affiche le
   *  vrai total) — aucune regression vs l'existant, non corrige.
   *  (I16) Activé par TOUS les consommateurs actuels (mode Matchs, mode Joueur
   *  ally/ennemi, vue session, onglet Progression, Carrière « Matchs marquants »).
   *  Absent/false → en-tetes statiques, aucun tri (comportement legacy conservé
   *  pour tout futur consommateur qui ne le passerait pas explicitement). */
  sortable?: boolean
  /** État de tri INITIAL quand `sortable` est actif (défaut : date descendante,
   *  cf. `sortable`). Permet à un consommateur dont les lignes ne sont PAS
   *  triées date-desc côté backend de préserver son ordre initial une fois le
   *  tri client activé : `[]` conserve l'ordre serveur tel quel (ex. Carrière
   *  "Matchs marquants" — listes best/worst curées par score, pas par date) ;
   *  `[{ id: 'start_time', desc: false }]` reproduit un ordre chronologique
   *  ASC déjà appliqué en amont (ex. vue session). Sans effet si `sortable`
   *  est absent/false (aucune colonne triable → getSortedRowModel no-op). */
  defaultSort?: SortingState
  /** Contenu injecté à GAUCHE du pied de tableau, à la place du compteur
   *  « N matchs trouvés » (fallback). Quand fourni : le pied devient visible même
   *  sans pagination (permet à l'Explorer d'y ancrer le bouton Export CSV, visible
   *  aussi pour les scopes ≤ PAGE_SIZE). Les autres consommateurs (mode Joueur
   *  ally/ennemi, vue session) ne le passent pas → compteur conservé, pied visible
   *  ssi pagination (rendu inchangé). */
  footerLeadingSlot?: ReactNode
  /** Tri et pagination du serveur (cf. `ExplorerServerList`). Absent : tri et pagination clients. Avec lui,
   *  `rows` est la page reçue, `sortable` reste à passer, et les surlignages de décile sont éteints : un
   *  décile calculé sur une page ne dit rien du périmètre. */
  server?: ExplorerServerList
  /** Fait de l'icône « Rejeu » le lien d'un INSTANT du match (liste de moments) : `search` rend l'instant où
   *  ouvrir le rejeu pour cette ligne, `label` le nom du lien. Absent : le lien ouvre le rejeu au début. */
  replayLink?: {
    label: string
    search: (row: ExplorerMatchRow) => { t: string; clock: 'match' | 'film' } | undefined
  }
}

/** Classe des cellules d'en-tete (partagee entre en-tetes statiques et triables).
 *  SANS `text-align` : l'alignement est appliqué PAR COLONNE via `alignClass`
 *  (numériques à droite, texte à gauche — DEC-ALIGN). */
const HEADER_TH_CLASS =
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
function alignClass(colId: string): string {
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
function widthClass(colId: string): string {
  return ICON_COLUMN_WIDTHS[colId] ?? ''
}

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

/** id d'une colonne TanStack (accessorKey ou id explicite type 'open'). */
function columnIdOf(c: ColumnDef<ExplorerMatchRow>): string | undefined {
  return (c as { id?: string }).id ?? (c as { accessorKey?: string }).accessorKey
}

function fmtMmr(v: number | null | undefined, intlTag: string): string {
  if (v === undefined || v === null) return '-'
  return Math.round(v).toLocaleString(intlTag)
}

function fmtDeltaMMR(v: number | null | undefined): ReactNode {
  if (v === undefined || v === null) return '-'
  const sign = v >= 0 ? '+' : ''
  return (
    <span
      className="font-mono tabular-nums"
      style={{ color: tokenCssVar(mmrDeltaScale(v)) }}
    >
      {sign}
      {Math.round(v)}
    </span>
  )
}

/** Split sur le 1er espace pour rendre l'en-tête sur 2 lignes (utile quand
 *  plusieurs mots dans le label, ex: "MMR équipe" → "MMR" + "équipe"). */
function renderTwoLineHeader(label: string): ReactNode {
  const idx = label.indexOf(' ')
  if (idx === -1) return label
  return (
    <span className="leading-tight">
      {label.slice(0, idx)}
      <br />
      {label.slice(idx + 1)}
    </span>
  )
}

// Mappings flag DominanceFlag (Go canonical.DominanceFlag) → clé i18n / token
// couleur : table CANONIQUE partagée avec le marqueur de la bande de résultats
// (lib/narrative/dominance). 0/undefined = pas de badge → "-" en cellule.

/**
 * NarrativePill — pastille narrative de la colonne Dominance : rendu UNIQUE
 * partagé par le badge de dominance et le badge de prolongation (les deux
 * peuvent coexister sur une même ligne). Couleur via token sémantique
 * uniquement (CLAUDE.md §12), jamais de hex.
 */
function NarrativePill({
  label,
  colorToken,
  title,
  testId,
}: {
  label: string
  colorToken: SemanticToken
  title?: string
  testId?: string
}): ReactNode {
  const color = tokenCssVar(colorToken)
  return (
    <span
      className="inline-flex items-center rounded-full border px-2 py-0.5 text-2xs font-bold uppercase tracking-wider leading-none whitespace-nowrap"
      style={{
        backgroundColor: `color-mix(in oklab, ${color} 18%, transparent)`,
        borderColor: `color-mix(in oklab, ${color} 55%, transparent)`,
        color,
      }}
      title={title}
      data-testid={testId}
    >
      {label}
    </span>
  )
}

const NAME_TRUNCATE_MAX = 12

// Tronque un libellé à NAME_TRUNCATE_MAX caractères en remplaçant le dernier
// par "..." (3 points). Si le libellé est plus court ou vide, retourne tel quel.
function truncateName(s: string | null | undefined): string {
  if (!s) return '-'
  if (s.length <= NAME_TRUNCATE_MAX) return s
  return s.slice(0, NAME_TRUNCATE_MAX - 1) + '...'
}

export function ExplorerMatchesTable({ rows, playerSlug, teamBanner, contextDescriptor, filterSpecOverride, alwaysShowPagination, defaultPageSize, columnVisibility, extraColumns, extraColumnsAfterId, leadingColumns, rowClassName, sortable, defaultSort, footerLeadingSlot, server, replayLink }: Props) {
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: ExplorerManifestKey, values?: Record<string, string | number>) =>
    formatMessage(explorerManifest, key, locale, values)
  const tMV = (key: MatchViewManifestKey, values?: Record<string, string | number>) =>
    formatMessage(matchViewManifest, key, locale, values)
  const intlLocale = toIntlLocale(locale)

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

  // Colonne « Ouvrir sur Halo Waypoint » (I19) : gating par capability (déclarée
  // par les DEUX titres depuis le 2026-07-24, cf. registry.go CapWaypointMatchURL)
  // ET par préférence LOCALE (Apparence → « Colonne Halo Waypoint sur les listes
  // de matchs », défaut ON).
  const waypointCapability = useCapability('waypoint_match_url')
  // Colonne « Rejeu » : porte de TITRE (cf. en-tête). La porte de LIGNE (`has_replay`)
  // vit dans MatchReplayLink.
  const replayCapability = useCapability('replay')
  const showWaypointColumnPref = useSettingsDraftStore((s) => s.localUiPrefs.showWaypointColumn)
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  const currentTitleSlug = useAppShellStore((s) => s.currentTitleSlug)

  const navigateToMatch = useNavigateToMatch(playerSlug)
  const filterContext = useSoloFilterStore((s) => s.filterContext)
  // Options du filtre global (clé -> libellé dans la langue de la page) : le descripteur de retour du
  // match affiche le libellé, pas la clé (nom de la langue par défaut).
  const availableOptions = useSoloFilterStore((s) => s.resolvedContext?.available_options)
  const allMatchIds = useMemo(() => rows.map((r) => r.match_id), [rows])
  // Seuils de décile (p10/p90) MVP/LVP par colonne, calculés sur TOUT le scope
  // chargé (`rows`, pas la page visible) → indépendants du tri et de la
  // pagination (DEC-DECILE). Mémoïsés.
  const highlightDeciles = useMemo(() => computeColumnDeciles(server ? [] : rows), [rows, server])
  // useCallback obligatoire : goToMatch est référencé dans le cell renderer du
  // useMemo `columns` ci-dessous. Sans ça, le closure figé au 1er render garde
  // les `allMatchIds` initiaux (pré-filtre) → nav contextuelle hors scope.
  const goToMatch = useCallback(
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

  // Labels outcome (pas de Badge, juste texte coloré comme Squad)
  const outcomeLabels: Record<'win' | 'loss' | 'draw' | 'dnf', string> = {
    win: t('explorer.matches.outcome_win'),
    loss: t('explorer.matches.outcome_loss'),
    draw: t('explorer.matches.outcome_draw'),
    dnf: t('explorer.matches.outcome_dnf'),
  }

  const baseColumns = useMemo<ColumnDef<ExplorerMatchRow>[]>(
    () => [
      {
        id: 'open',
        header: '',
        cell: (ctx) => (
          <button
            type="button"
            className="group flex items-center justify-center text-muted-foreground hover:text-foreground transition-colors"
            onClick={() => goToMatch(ctx.row.original.match_id)}
            aria-label={t('explorer.matches.col_open')}
          >
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" className="h-3.5 w-3.5 opacity-50 group-hover:opacity-100 transition-opacity" aria-hidden="true">
              <path d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z" />
              <path d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z" />
            </svg>
          </button>
        ),
      },
      {
        id: 'waypoint',
        // En-tête « HW » (retour utilisateur 2026-09-09) : abrégé de Halo Waypoint —
        // la colonne ne fait qu'une icône de large. Même traitement que sa voisine
        // « Rejeu » : une colonne d'icône se nomme quand même.
        header: t('explorer.matches.col_waypoint'),
        cell: (ctx) => (
          <a
            href={buildWaypointMatchUrl(playerSlug, ctx.row.original.match_id, currentTitleSlug)}
            target="_blank"
            rel="noopener noreferrer"
            onClick={(e) => e.stopPropagation()}
            aria-label={t('explorer.matches.col_waypoint_aria')}
            title={t('explorer.matches.col_waypoint_aria')}
            // Boîte de taille FIXE, et non un flex qui négocie sa taille avec la
            // cellule : voir le commentaire de l'image ci-dessous.
            className="group inline-flex h-4 w-5 shrink-0 items-center justify-center text-muted-foreground hover:text-foreground transition-colors"
          >
            <img
              src={waypointLogoSrc(theme)}
              alt=""
              aria-hidden
              // Attributs width/height HTML en PLUS des classes : ils donnent au
              // moteur une taille INTRINSÈQUE. Sans eux, une image dans un flex
              // à l'intérieur d'une cellule de tableau en largeur automatique est
              // dimensionnée différemment selon le moteur — Firefox l'écrasait
              // jusqu'à l'invisibilité alors que Chrome la rendait correctement
              // (constaté 2026-07-26). La taille fixe du <a> ci-dessus retire
              // toute négociation.
              width={20}
              height={16}
              // object-contain : le fichier est un LOGOTYPE 360x160 (ratio 2.25).
              // Sans lui, le `fill` par défaut l'écrasait dans un carré — déformé
              // sur TOUS les navigateurs, y compris ceux où il s'affichait.
              className="h-full w-full shrink-0 object-contain opacity-60 group-hover:opacity-100 transition-opacity"
            />
          </a>
        ),
      },
      {
        id: 'replay',
        // En-tête « Rejeu » / « Replay » (retour utilisateur 2026-09-09) : la colonne
        // était la seule anonyme du tableau — l'icône seule ne se nomme pas.
        header: t('explorer.matches.col_replay'),
        // Lien INTERNE vers la page de rejeu 2D — composant partagé avec le tableau
        // Synergies (lib/match-nav/MatchReplayLink), qui porte la règle d'affichage :
        // rien n'est rendu sans artefact.
        //
        // JAMAIS TRIABLE, comme sa jumelle de SquadSynergyHistoryTable : la colonne n'a
        // pas de valeur d'accès, donc un tri n'ordonnerait rien.
        enableSorting: false,
        cell: (ctx) => (
          <MatchReplayLink
            available={!!ctx.row.original.has_replay}
            available3D={!!ctx.row.original.has_replay_3d}
            matchId={ctx.row.original.match_id}
            playerSlug={playerSlug}
            label={replayLink?.label ?? t('explorer.matches.col_replay_aria')}
            search={replayLink?.search(ctx.row.original)}
          />
        ),
      },
      {
        accessorKey: 'start_time',
        header: t('explorer.matches.col_date'),
        // Tri chronologique sur le timestamp brut (pas le libelle formate).
        sortingFn: dateTimeSortingFn,
        cell: (ctx) => (
          <span className="text-muted-foreground">
            {formatDate(ctx.getValue<string>(), intlLocale, HISTORY_DATE_OPTS)}
          </span>
        ),
      },
      {
        accessorKey: 'map_ui',
        header: t('explorer.filters.map'),
        // Colonnes texte : tri alpha locale-aware, ascendant au 1er clic.
        sortingFn: localeTextSortingFn,
        sortDescFirst: false,
        // Tronquée comme playlist/mode (V73-L2 2.4b) : c'était la seule colonne
        // texte à s'étaler sur toute la longueur du nom de carte. Le nom complet
        // reste au survol.
        cell: (ctx) => {
          const full = labelOfMap(ctx.getValue<string>())
          return <MapNameCell name={truncateName(full)} title={full} thumbUrl={ctx.row.original.map_thumb_url} density="dense" />
        },
      },
      {
        accessorKey: 'playlist_label',
        header: t('explorer.filters.playlist'),
        sortingFn: localeTextSortingFn,
        sortDescFirst: false,
        cell: (ctx) => {
          const full = labelOfPlaylist(ctx.getValue<string | null | undefined>())
          return (
            <span className="text-muted-foreground" title={full}>
              {truncateName(full)}
            </span>
          )
        },
      },
      {
        accessorKey: 'mode_ui',
        header: t('explorer.filters.mode'),
        sortingFn: localeTextSortingFn,
        sortDescFirst: false,
        cell: (ctx) => {
          const full = ctx.getValue<string | null | undefined>() ?? '-'
          return (
            <span className="text-muted-foreground" title={full}>
              {truncateName(full)}
            </span>
          )
        },
      },
      {
        accessorKey: 'is_with_friends',
        header: t('explorer.matches.col_squad'),
        meta: { headerTooltip: t('explorer.matches.col_squad_tooltip') },
        // Contexte Solo/Escouade : tri booleen naturel (Solo puis Escouade en asc).
        sortingFn: 'basic',
        // Pastille reprise du style match-card.tsx (tuiles match home).
        // Les couleurs hex sont autorisées car identifiants UX
        // génériques de catégorie, pas de palette accessibility.
        // Pill "bot" affichée en plus quand had_bot_teammate=true (Career
        // best_matches uniquement, cf. backend asymétrie WIN/LOSS) — couleur
        // amber tolérée car badge d'état système, pas signification métier.
        cell: (ctx) => {
          const row = ctx.row.original
          const isSquad = ctx.getValue<boolean>()
          return (
            <span className="inline-flex items-center gap-1">
              <span
                className="rounded-full px-2 py-0.5 text-2xs font-bold uppercase tracking-wider leading-none"
                style={
                  isSquad
                    ? { backgroundColor: 'rgba(56,189,248,0.15)', color: '#38bdf8' } // color-allow(hex, fonction-couleur): bleu sky pour pill "Escouade"
                    : { backgroundColor: 'rgba(168,85,247,0.15)', color: '#a855f7' } // color-allow(hex, fonction-couleur): violet pour pill "Solo"
                }
              >
                {isSquad
                  ? t('explorer.matches.squad_party')
                  : t('explorer.matches.squad_solo')}
              </span>
              {row.had_bot_teammate && (
                <span
                  className="rounded-full px-2 py-0.5 text-2xs font-bold lowercase tracking-wider leading-none"
                  style={{ backgroundColor: 'rgba(245,158,11,0.15)', color: '#f59e0b' }} // color-allow(hex, fonction-couleur): amber pour badge d'état système
                  title={t('explorer.matches.bot_pill_tooltip')}
                >
                  {t('explorer.matches.bot_pill')}
                </span>
              )}
            </span>
          )
        },
      },
      {
        accessorKey: 'outcome_code',
        header: t('explorer.matches.col_outcome'),
        // Tri sur le code brut (2=V, 3=D, 1=N, 4=DNF), jamais le libelle traduit.
        sortingFn: 'basic',
        cell: (ctx) => {
          const o = ctx.getValue<number>()
          const key = outcomeKey(o)
          return (
            <span style={{ color: getOutcomeColor(o), fontWeight: 600 }}>
              {outcomeLabels[key]}
            </span>
          )
        },
      },
      {
        // Tri sur le flag brut (0..5). Les matchs sans badge (0 ou absent) sont
        // coalesces en `undefined` → toujours ranges en bas (sortUndefined:'last').
        accessorFn: (r) => r.dominance_flag || undefined,
        id: 'dominance_flag',
        header: t('explorer.matches.col_dominance'),
        meta: { headerTooltip: t('explorer.matches.col_dominance_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const flag = asDominance(ctx.getValue<number | null | undefined>())
          const labelKey = flag ? DOMINANCE_LABEL_KEYS[flag] : undefined
          const colorToken = flag ? DOMINANCE_COLOR_TOKENS[flag] : undefined
          // La prolongation est INDÉPENDANTE de la dominance : un match peut
          // porter les deux pastilles, l'une des deux, ou aucune.
          const row = ctx.row.original
          const isOvertime = row.is_overtime === true
          if ((!labelKey || !colorToken) && !isOvertime) {
            return <span className="text-muted-foreground">-</span>
          }
          return (
            <div className="flex flex-wrap items-center gap-1">
              {labelKey && colorToken && (
                <NarrativePill label={tMV(labelKey)} colorToken={colorToken} />
              )}
              {isOvertime && (
                <NarrativePill
                  label={overtimeLabel(locale)}
                  colorToken={OVERTIME_COLOR_TOKEN}
                  title={overtimeTooltip(locale, row.overtime_seconds)}
                  testId="explorer-overtime-pill"
                />
              )}
            </div>
          )
        },
      },
      {
        accessorFn: (r) => r.kills ?? undefined,
        id: 'kills',
        header: t('explorer.matches.col_kills'),
        meta: { headerTooltip: t('explorer.matches.col_kills_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => (
          <span className="font-mono tabular-nums">
            {ctx.getValue<number | null | undefined>() ?? '-'}
          </span>
        ),
      },
      {
        accessorFn: (r) => r.deaths ?? undefined,
        id: 'deaths',
        header: t('explorer.matches.col_deaths'),
        meta: { headerTooltip: t('explorer.matches.col_deaths_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => (
          <span className="font-mono tabular-nums">
            {ctx.getValue<number | null | undefined>() ?? '-'}
          </span>
        ),
      },
      {
        accessorFn: (r) => r.assists ?? undefined,
        id: 'assists',
        header: t('explorer.matches.col_assists'),
        meta: { headerTooltip: t('explorer.matches.col_assists_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => (
          <span className="font-mono tabular-nums">
            {ctx.getValue<number | null | undefined>() ?? '-'}
          </span>
        ),
      },
      {
        accessorFn: (r) => r.kda ?? undefined,
        id: 'kda',
        // KDA net signé (peut être négatif) pour les deux titres → tooltip formule.
        header: t('explorer.matches.col_kda'),
        meta: { headerTooltip: t('explorer.matches.col_kda_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const v = ctx.getValue<number | null | undefined>()
          if (v == null) return '-'
          // KDA net signé (les deux titres) → échelle divergente autour de 0.
          const colorToken = kdaDivergentScale(v)
          return (
            <span
              className="font-mono tabular-nums font-semibold"
              style={{ color: tokenCssVar(colorToken) }}
            >
              {formatFda(v)}
            </span>
          )
        },
      },
      {
        accessorKey: 'score_label',
        header: t('explorer.matches.col_score'),
        // Aide ajoutée avec la colonne « Score personnel » voisine (V73-L2 2.5) :
        // deux colonnes portent le mot « score », l'aide lève l'ambiguïté.
        meta: { headerTooltip: t('explorer.matches.col_score_tooltip') },
        // Score « 50-30 » : tri alphanumerique naturel (compare 50 vs 100 en
        // nombres) sur la valeur brute — gere aussi les scores mono-valeur.
        sortingFn: 'alphanumeric',
        cell: (ctx) => (
          <span className="text-muted-foreground font-mono">
            {ctx.getValue<string | undefined>() || '-'}
          </span>
        ),
      },
      {
        // Score PERSONNEL du joueur — distinct du score d'équipe ci-dessus.
        // En-tête sur 2 lignes : « Score personnel » / « Personal score » est le
        // libellé le plus long du tableau, il doublerait sinon la largeur de la
        // colonne pour un contenu de 3-4 chiffres.
        accessorFn: (r) => r.personal_score ?? undefined,
        id: 'personal_score',
        header: () => renderTwoLineHeader(t('explorer.matches.col_personal_score')),
        meta: { headerTooltip: t('explorer.matches.col_personal_score_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const v = ctx.getValue<number | null | undefined>()
          return (
            <span className="font-mono tabular-nums">
              {v == null ? '-' : v.toLocaleString(intlLocale)}
            </span>
          )
        },
      },
      {
        accessorFn: (r) => r.duration_seconds ?? undefined,
        id: 'duration_seconds',
        header: t('explorer.matches.col_duration'),
        ...NUMERIC_SORT,
        cell: (ctx) => (
          <span className="text-muted-foreground font-mono tabular-nums">
            {formatDurationMMSS(ctx.getValue<number | null | undefined>() ?? undefined)}
          </span>
        ),
      },
      {
        accessorFn: (r) => r.perf_score ?? undefined,
        id: 'perf_score',
        header: t('explorer.matches.col_perf'),
        meta: { headerTooltip: t('explorer.matches.col_perf_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const r = ctx.row.original
          if (r.perf_score == null || !r.perf_tier) {
            // V72-34 : perf manquante PARCE QUE la CHAÎNE DE PERFORMANCE du match
            // est encore en calibration (< 10 matchs éligibles dans sa chaîne) →
            // badge explicite plutôt qu'un vide qui se lit comme "cassé". Signal
            // DÉDIÉ (perf_placement_*), indépendant du placement LUSR/CSR : un
            // match peut avoir une Note établie et une chaîne perf trop jeune.
            // Sans ce signal (chaîne calibrée / retard de sync) → "-" inchangé.
            return hasPerfPlacementSignal(r) ? (
              <PlacementPendingCell row={r} locale={locale} variant="perf" />
            ) : (
              '-'
            )
          }
          return (
            <span
              className="font-semibold tabular-nums"
              style={{ color: tokenCssVar(`perf-tier-${r.perf_tier}` as SemanticToken) }}
            >
              {r.perf_score}
            </span>
          )
        },
      },
      {
        accessorFn: (r) => r.delta_perf ?? undefined,
        id: 'delta_perf',
        header: t('explorer.matches.col_delta_perf'),
        meta: { headerTooltip: t('explorer.matches.col_delta_perf_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const v = ctx.getValue<number | null | undefined>()
          if (v == null) {
            // V72-34 : même badge de placement PERF que la colonne Perf (ΔPerf en
            // dérive directement — jamais l'un sans l'autre).
            const r = ctx.row.original
            return hasPerfPlacementSignal(r) ? (
              <PlacementPendingCell row={r} locale={locale} variant="perf" />
            ) : (
              '-'
            )
          }
          const color =
            v > 0
              ? tokenCssVar('perf-tier-1' as SemanticToken)
              : v < 0
                ? tokenCssVar('perf-tier-5' as SemanticToken)
                : undefined
          return (
            <span className="font-mono tabular-nums" style={{ color }}>
              {v >= 0 ? '+' : ''}
              {v}
            </span>
          )
        },
      },
      {
        // Famille de note (« CSR » / « LUSR ») : tri alpha sur la valeur brute,
        // nuls (PvE/Custom) coalesces en undefined → en bas.
        accessorFn: (r) => r.rating_type ?? undefined,
        id: 'rating_type',
        header: t('explorer.matches.col_rating'),
        meta: { headerTooltip: t('explorer.matches.col_rating_tooltip') },
        sortingFn: localeTextSortingFn,
        sortUndefined: 'last',
        sortDescFirst: false,
        cell: (ctx) => {
          // Normalisé : la famille LUSR (dont la row d'audit 'LUSR_V2') s'affiche
          // 'LUSR' — la v2 est transparente pour l'utilisateur (cf. displayRatingLabel).
          const v = displayRatingLabel(ctx.getValue<string | null | undefined>())
          if (v == null) {
            // V72-32 : rating_type est nil PENDANT la phase de placement (par
            // construction, cf. applyLUSRPlacements/applyCSRPlacements) → même
            // badge que Perf/ΔPerf plutôt qu'un "-" qui lit "aucun classement
            // ne s'applique ici" (faux pour un match en placement).
            const r = ctx.row.original
            return hasPlacementSignal(r) ? (
              <PlacementPendingCell row={r} locale={locale} />
            ) : (
              <span className="font-mono">-</span>
            )
          }
          return <span className="font-mono">{v}</span>
        },
      },
      {
        // Rang : aucun entier de palier dans ExplorerMatchRow → on trie sur un
        // ordinal derive du libelle (Bronze < … < Onyx < Champion), pas l'alpha.
        // Placement en cours / palier inconnu → undefined → en bas. La cellule lit
        // row.original (l'accessor renvoie un nombre, plus le libelle).
        accessorFn: (r) => skillTierSortValue(r.skill_tier_label),
        id: 'skill_tier_label',
        header: t('explorer.matches.col_rank'),
        meta: { headerTooltip: t('explorer.matches.col_rank_tooltip') },
        ...NUMERIC_SORT,
        cell: (ctx) => {
          const r = ctx.row.original
          if (hasPlacementSignal(r)) {
            // Même badge unranked_N que la colonne Note (JGtm) : cette cellule EST
            // une cellule de rang, un « 3/10 » en texte nu y était le même
            // contresens que dans la colonne Note. PlacementPendingCell (variant
            // "rating" par défaut) lit déjà row.placement_done/placement_total.
            return <PlacementPendingCell row={r} locale={locale} />
          }
          const label = localizeTierLabel(r.skill_tier_label, locale)
          // Badge servi par le BACKEND (adaptateur d'assets du titre) — jamais une
          // URL construite ici. Absent (titre sans badge, palier inconnu) → on
          // retombe sur le texte localisé : aucune image cassée à l'écran.
          if (r.skill_rank_image_url) {
            return (
              <img
                src={r.skill_rank_image_url}
                // Le badge PORTE l'information : son alternative textuelle est le
                // libellé du palier, pas un texte décoratif.
                alt={label ?? t('explorer.matches.col_rank')}
                title={label ?? undefined}
                // Dimensions intrinsèques en plus des classes : sans elles, une
                // image dans une cellule en largeur automatique est dimensionnée
                // différemment selon le moteur (cf. colonne Waypoint ci-dessus).
                width={20}
                height={20}
                loading="lazy"
                className="h-5 w-5 shrink-0 object-contain"
              />
            )
          }
          return label ?? '-'
        },
      },
      // Colonnes MMR (équipe / adverse / Δ) : incluses uniquement si le titre
      // courant fournit le MMR par match (Halo 5 → masquées).
      ...(providesTeamMmr
        ? [
            {
              accessorFn: (r) => r.team_mmr ?? undefined,
              id: 'team_mmr',
              header: () => renderTwoLineHeader(t('explorer.matches.col_team_mmr')),
              meta: { headerTooltip: t('explorer.matches.col_team_mmr_tooltip') },
              ...NUMERIC_SORT,
              cell: (ctx) => (
                <span className="text-muted-foreground font-mono tabular-nums">
                  {fmtMmr(ctx.getValue<number | null | undefined>(), intlLocale)}
                </span>
              ),
            } as ColumnDef<ExplorerMatchRow>,
            {
              accessorFn: (r) => r.enemy_mmr ?? undefined,
              id: 'enemy_mmr',
              header: () => renderTwoLineHeader(t('explorer.matches.col_enemy_mmr')),
              meta: { headerTooltip: t('explorer.matches.col_enemy_mmr_tooltip') },
              ...NUMERIC_SORT,
              cell: (ctx) => (
                <span className="text-muted-foreground font-mono tabular-nums">
                  {fmtMmr(ctx.getValue<number | null | undefined>(), intlLocale)}
                </span>
              ),
            } as ColumnDef<ExplorerMatchRow>,
            {
              accessorFn: (r) => r.delta_mmr ?? undefined,
              id: 'delta_mmr',
              header: t('explorer.matches.col_delta_mmr'),
              meta: { headerTooltip: t('explorer.matches.col_delta_mmr_tooltip') },
              ...NUMERIC_SORT,
              cell: (ctx) => fmtDeltaMMR(ctx.getValue<number | null | undefined>()),
            } as ColumnDef<ExplorerMatchRow>,
          ]
        : []),
    ],
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [intlLocale, mapAssets, playlistAssets, locale, goToMatch, providesTeamMmr, playerSlug, theme, currentTitleSlug, replayLink],
  )

  // Tri CLIENT possédé par le tableau (mode Matchs). Défaut : date descendante —
  // reproduit l'ordre backend (les 10000 plus récents) au 1er rendu. Un
  // consommateur dont l'ordre initial diffère (session ASC, listes curées
  // Carrière) le surcharge via `defaultSort`.
  const [sorting, setSorting] = useState<SortingState>(defaultSort ?? [{ id: 'start_time', desc: true }])

  // Insère les colonnes injectées par le consommateur après `extraColumnsAfterId`
  // (ou en fin), puis active le tri sur TOUTES les colonnes de données quand
  // `sortable` (mode Matchs) ; la colonne d'ouverture reste non triable. Les
  // autres consommateurs (mode Joueur ally/ennemi, vue session) ne passent pas
  // `sortable` → colonnes non triables, en-têtes statiques (comportement inchangé).
  // Une colonne injectée (`extraColumns`) SANS accessorKey/accessorFn (ex. « Δ rang »
  // de SessionMatchesTable) n'a pas de valeur triable — un `enableSorting: false`
  // explicite posé par le consommateur est RESPECTÉ (pas écrasé) pour éviter un
  // en-tête faussement triable (clic sans effet, cf. SessionMatchesTable.tsx).
  const columns = useMemo<ColumnDef<ExplorerMatchRow>[]>(() => {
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
  }, [baseColumns, extraColumns, extraColumnsAfterId, leadingColumns, sortable, server])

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
    }),
    [waypointCapability, showWaypointColumnPref, replayCapability],
  )

  const table = useReactTable<ExplorerMatchRow>({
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

  if (rows.length === 0) {
    return (
      <div className="rounded-md border border-border bg-card px-4 py-8 text-center text-muted-foreground">
        {t('explorer.matches.empty_row')}
      </div>
    )
  }

  const pageIndex = table.getState().pagination.pageIndex
  const pageCount = table.getPageCount()
  const showPagination = server
    ? server.total > server.pageSize
    : (alwaysShowPagination && rows.length > 0) || rows.length > PAGE_SIZE

  // Bannière d'équipe (variant ally/enemy) : couleur pleine (flat) sur token
  // team-ally/team-enemy, configurable via réglages accessibilité.
  const bannerColCount = table.getVisibleLeafColumns().length
  const bannerStyle = teamBanner
    ? (() => {
        const teamColor = tokenCssVar(teamBanner.variant === 'ally' ? 'team-ally' : 'team-enemy')
        return {
          background: `color-mix(in oklab, ${teamColor} 35%, transparent)`,
          borderBottom: `2px solid color-mix(in oklab, ${teamColor} 55%, transparent)`,
          color: `color-mix(in oklab, ${teamColor} 80%, var(--foreground))`,
        }
      })()
    : null

  return (
    <div className="space-y-2" data-testid="explorer-matches-table">
      <div className="overflow-x-auto rounded-md border border-border">
        <table className="w-full text-xs">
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
                {hg.headers.map((h) => {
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
                      <th key={h.id} className={`${HEADER_TH_CLASS} ${alignClass(h.column.id)} ${widthClass(h.column.id)}`}>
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
                    <th key={h.id} className={`${HEADER_TH_CLASS} ${alignClass(h.column.id)} ${widthClass(h.column.id)}`} aria-sort={ariaSort}>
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
                })}
              </tr>
            ))}
          </thead>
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
        </table>
      </div>

      {/* Pied de tableau. GAUCHE : `footerLeadingSlot` injecté par le consommateur
          (Explorer → bouton Export CSV) ou, à défaut, le compteur « N matchs trouvés ».
          DROITE : contrôles de pagination, uniquement si pagination requise. Le pied
          s'affiche dès qu'il y a de la pagination OU un slot à rendre (le CSV reste
          donc visible même sans pagination, scopes ≤ PAGE_SIZE). */}
      {(showPagination || footerLeadingSlot != null) && (
        <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
          {footerLeadingSlot ?? <span>{t('explorer.matches.count_label', { n: rows.length })}</span>}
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
      )}

    </div>
  )
}
