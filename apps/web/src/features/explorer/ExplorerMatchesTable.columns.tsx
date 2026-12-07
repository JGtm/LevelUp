/**
 * Définitions des colonnes propres d'ExplorerMatchesTable, dans l'ordre d'affichage :
 * Ouvrir | Waypoint | Rejeu | Date | Carte | Playlist | Mode | Contexte | Résultat | Placement | Dominance | K | D | A |
 * FDA | Score | Score personnel | Durée | Perf | ΔPerf | Note | Rang | MMR équipe | MMR adv. | ΔMMR.
 * Chaque colonne trie sur sa valeur SOUS-JACENTE, jamais sur le libellé formaté.
 */
import type { ColumnDef } from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import type { UiTheme } from '@/stores/settingsDraftStore'
import { skillTierSortValue } from '@/lib/skillTiers'
import { getOutcomeColor, outcomeKey } from '@/lib/outcome-color'
import { formatDate, formatDurationMMSS } from '@/lib/formatters'
import { MatchReplayLink } from '@/lib/match-nav/MatchReplayLink'
import { MapNameCell } from '@/components/ui/MapNameCell'
import { NUMERIC_SORT, dateTimeSortingFn, localeTextSortingFn } from './explorerMatchesClientSort'
import {
  DeltaMmrValue,
  DeltaPerfCell,
  DominanceCell,
  KdaValue,
  OpenMatchButton,
  PerfCell,
  RankCell,
  RatingCell,
  SquadContextCell,
  TwoLineHeader,
  WaypointLink,
} from './ExplorerMatchesTable.cells'
import { PlaceCell } from './ExplorerMatchesTable.place'
import { HISTORY_DATE_OPTS, fmtMmr, truncateName, type ExplorerT, type MatchViewT } from './ExplorerMatchesTable.logic'
import type { ExplorerReplayLink } from './ExplorerMatchesTable.types'

type Col = ColumnDef<ExplorerMatchRow>

/** Ce que les colonnes lisent du rendu du tableau (langue, libellés, navigation, préférences). */
export interface ColumnBuildContext {
  t: ExplorerT
  tMV: MatchViewT
  locale: Locale
  intlLocale: string
  labelOfMap: (mapUI: string) => string
  labelOfPlaylist: (p?: string | null) => string
  goToMatch: (matchId: string) => void
  playerSlug: string
  currentTitleSlug: string
  theme: UiTheme
  replayLink: ExplorerReplayLink | undefined
  outcomeLabels: Record<'win' | 'loss' | 'draw' | 'dnf', string>
  providesTeamMmr: boolean
}

/** Colonnes de liens : ouverture du match, Halo Waypoint, rejeu. */
function linkColumns({ t, goToMatch, playerSlug, currentTitleSlug, theme, replayLink }: ColumnBuildContext): Col[] {
  return [
    {
      id: 'open',
      header: '',
      cell: (ctx) => <OpenMatchButton onOpen={() => goToMatch(ctx.row.original.match_id)} t={t} />,
    },
    {
      id: 'waypoint',
      // En-tête « HW » (retour utilisateur 2026-09-09) : abrégé de Halo Waypoint —
      // la colonne ne fait qu'une icône de large. Même traitement que sa voisine
      // « Rejeu » : une colonne d'icône se nomme quand même.
      header: t('explorer.matches.col_waypoint'),
      cell: (ctx) => (
        <WaypointLink
          playerSlug={playerSlug}
          matchId={ctx.row.original.match_id}
          titleSlug={currentTitleSlug}
          theme={theme}
          t={t}
        />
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
  ]
}

/** Colonnes de description du match : date, carte, playlist, mode. */
function matchColumns({ t, intlLocale, labelOfMap, labelOfPlaylist }: ColumnBuildContext): Col[] {
  return [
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
  ]
}

/** Colonnes d'issue : contexte Solo/Escouade, résultat, place au tableau des scores, dominance. */
function outcomeColumns({ t, tMV, locale, outcomeLabels }: ColumnBuildContext): Col[] {
  return [
    {
      accessorKey: 'is_with_friends',
      header: t('explorer.matches.col_squad'),
      meta: { headerTooltip: t('explorer.matches.col_squad_tooltip') },
      // Contexte Solo/Escouade : tri booleen naturel (Solo puis Escouade en asc).
      sortingFn: 'basic',
      cell: (ctx) => <SquadContextCell row={ctx.row.original} isSquad={ctx.getValue<boolean>()} t={t} />,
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
      // Place au tableau des scores + titre de fin de match. Tri sur le rang (1 = premier, première place
      // d'abord au 1er clic) ; une ligne sans place est coalescée en `undefined` → toujours en bas. Le serveur
      // ne sert la place que pour les lignes de la page lue : en pagination serveur la colonne n'est pas
      // dans `sortableColumnIds`, son en-tête reste passif.
      accessorFn: (r) => r.lobby_rank ?? undefined,
      id: 'lobby_rank',
      header: t('explorer.matches.col_place'),
      meta: { headerTooltip: t('explorer.matches.col_place_tooltip') },
      ...NUMERIC_SORT,
      sortDescFirst: false,
      cell: (ctx) => (
        <PlaceCell rank={ctx.row.original.lobby_rank} size={ctx.row.original.lobby_size} role={ctx.row.original.final_role} />
      ),
    },
    {
      // Tri sur le flag brut (0..5). Les matchs sans badge (0 ou absent) sont
      // coalesces en `undefined` → toujours ranges en bas (sortUndefined:'last').
      accessorFn: (r) => r.dominance_flag || undefined,
      id: 'dominance_flag',
      header: t('explorer.matches.col_dominance'),
      meta: { headerTooltip: t('explorer.matches.col_dominance_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => (
        <DominanceCell
          flagValue={ctx.getValue<number | null | undefined>()}
          row={ctx.row.original}
          locale={locale}
          tMV={tMV}
        />
      ),
    },
  ]
}

/** Colonnes K / D / A : un entier, « - » quand absent. */
function countColumns({ t }: ColumnBuildContext): Col[] {
  const countCell: Col['cell'] = (ctx) => (
    <span className="font-mono tabular-nums">
      {ctx.getValue<number | null | undefined>() ?? '-'}
    </span>
  )
  return [
    {
      accessorFn: (r) => r.kills ?? undefined,
      id: 'kills',
      header: t('explorer.matches.col_kills'),
      meta: { headerTooltip: t('explorer.matches.col_kills_tooltip') },
      ...NUMERIC_SORT,
      cell: countCell,
    },
    {
      accessorFn: (r) => r.deaths ?? undefined,
      id: 'deaths',
      header: t('explorer.matches.col_deaths'),
      meta: { headerTooltip: t('explorer.matches.col_deaths_tooltip') },
      ...NUMERIC_SORT,
      cell: countCell,
    },
    {
      accessorFn: (r) => r.assists ?? undefined,
      id: 'assists',
      header: t('explorer.matches.col_assists'),
      meta: { headerTooltip: t('explorer.matches.col_assists_tooltip') },
      ...NUMERIC_SORT,
      cell: countCell,
    },
  ]
}

/** Colonnes de score : FDA, score d'équipe, score personnel, durée. */
function scoreColumns({ t, intlLocale }: ColumnBuildContext): Col[] {
  return [
    {
      accessorFn: (r) => r.kda ?? undefined,
      id: 'kda',
      // KDA net signé (peut être négatif) pour les deux titres → tooltip formule.
      header: t('explorer.matches.col_kda'),
      meta: { headerTooltip: t('explorer.matches.col_kda_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => <KdaValue v={ctx.getValue<number | null | undefined>()} />,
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
      header: () => <TwoLineHeader label={t('explorer.matches.col_personal_score')} />,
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
  ]
}

/** Colonnes de performance et de classement : Perf, ΔPerf, Note, Rang. */
function ratingColumns({ t, locale }: ColumnBuildContext): Col[] {
  return [
    {
      accessorFn: (r) => r.perf_score ?? undefined,
      id: 'perf_score',
      header: t('explorer.matches.col_perf'),
      meta: { headerTooltip: t('explorer.matches.col_perf_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => <PerfCell row={ctx.row.original} locale={locale} />,
    },
    {
      accessorFn: (r) => r.delta_perf ?? undefined,
      id: 'delta_perf',
      header: t('explorer.matches.col_delta_perf'),
      meta: { headerTooltip: t('explorer.matches.col_delta_perf_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => (
        <DeltaPerfCell v={ctx.getValue<number | null | undefined>()} row={ctx.row.original} locale={locale} />
      ),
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
      cell: (ctx) => (
        <RatingCell ratingType={ctx.getValue<string | null | undefined>()} row={ctx.row.original} locale={locale} />
      ),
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
      cell: (ctx) => <RankCell row={ctx.row.original} locale={locale} t={t} />,
    },
  ]
}

// Colonnes MMR (équipe / adverse / Δ) : incluses uniquement si le titre
// courant fournit le MMR par match (Halo 5 → masquées).
function mmrColumns({ t, intlLocale, providesTeamMmr }: ColumnBuildContext): Col[] {
  if (!providesTeamMmr) return []
  return [
    {
      accessorFn: (r) => r.team_mmr ?? undefined,
      id: 'team_mmr',
      header: () => <TwoLineHeader label={t('explorer.matches.col_team_mmr')} />,
      meta: { headerTooltip: t('explorer.matches.col_team_mmr_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => (
        <span className="text-muted-foreground font-mono tabular-nums">
          {fmtMmr(ctx.getValue<number | null | undefined>(), intlLocale)}
        </span>
      ),
    } as Col,
    {
      accessorFn: (r) => r.enemy_mmr ?? undefined,
      id: 'enemy_mmr',
      header: () => <TwoLineHeader label={t('explorer.matches.col_enemy_mmr')} />,
      meta: { headerTooltip: t('explorer.matches.col_enemy_mmr_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => (
        <span className="text-muted-foreground font-mono tabular-nums">
          {fmtMmr(ctx.getValue<number | null | undefined>(), intlLocale)}
        </span>
      ),
    } as Col,
    {
      accessorFn: (r) => r.delta_mmr ?? undefined,
      id: 'delta_mmr',
      header: t('explorer.matches.col_delta_mmr'),
      meta: { headerTooltip: t('explorer.matches.col_delta_mmr_tooltip') },
      ...NUMERIC_SORT,
      cell: (ctx) => <DeltaMmrValue v={ctx.getValue<number | null | undefined>()} />,
    } as Col,
  ]
}

/** Colonnes propres du tableau, avant l'insertion des colonnes du consommateur. */
export function buildBaseColumns(ctx: ColumnBuildContext): Col[] {
  return [
    ...linkColumns(ctx),
    ...matchColumns(ctx),
    ...outcomeColumns(ctx),
    ...countColumns(ctx),
    ...scoreColumns(ctx),
    ...ratingColumns(ctx),
    ...mmrColumns(ctx),
  ]
}
