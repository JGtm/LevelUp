/**
 * ExplorerBriefingModules — modules du bandeau de briefing (Lot C), rendus sous le
 * socle, y compris en échantillon faible (le backend n'y émet alors ni dimensions ni
 * « Par contexte » : seuls les blocs qui ne comparent rien arrivent).
 *
 *   - Dimensions (par carte / mode / playlist) : top/flop avec note (palier 1..5).
 *     Une dimension `insufficient` (au moins 2 valeurs dans le filtre, moins de 2
 *     groupes au seuil) garde sa carte (titre + (i)) et affiche un état vide expliqué.
 *   - « Par contexte » (solo/escouade) ET Classement par chaîne (RankedBlock, gaté
 *     capability 'ranked') : blocs SIBLINGS de la grille « Par… » (DP-3 — plus de 4e
 *     colonne empilée ; chacun est une cellule de la grille adaptative). « Par
 *     contexte » `insufficient` : état vide qui donne les deux comptes.
 *   - Moments forts (dominance) : bande nue.
 *
 * Les Séries restent une tuile du socle (ExplorerBriefingTiles). Un bloc
 * backend nil n'a rien à comparer (axe filtré, valeur unique, contexte à zéro match)
 * et n'est pas rendu ; un bloc qui aurait de quoi comparer sans atteindre le seuil est
 * toujours rendu en état vide (jamais d'omission silencieuse). Tokens sémantiques
 * uniquement.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { Tooltip } from '@/components/ui/tooltip'
import { useCapability } from '@/lib/capabilities/capabilities'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { kdaNetColor, winRateColor } from '@/lib/colors/outcomePalette'
import { formatPercentInt, formatNumber } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import { useAppShellStore } from '@/stores/appShellStore'
import type {
  ExplorerBriefing,
  ExplorerBriefingContextGroup,
  ExplorerBriefingContextSplit,
  ExplorerBriefingDimension,
  ExplorerBriefingDimensionEntry,
  ExplorerBriefingDominance,
} from '@/lib/api/types'
import type { ExplorerManifestKey } from '@/lib/i18n/generated/explorer'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import { BriefingSectionCard } from './BriefingSectionCard'
import { formatSignedPoints } from '@/lib/baseline'
import { deltaToken, dimensionCardLines, favoriteWeaponSlots, signOf } from './ExplorerBriefing.logic'
import { RankedBlock } from './ExplorerRankedBlock'
import { FavoriteWeaponBlock } from './ExplorerBriefingWeapons'

type T = (key: ExplorerManifestKey, values?: Record<string, string | number>) => string
// TMV : résout un libellé du manifest match_view (réutilisé pour les libellés
// dominance narrative.dominance.* — item 9, P-9 : ne pas recréer de clés).
type TMV = (key: MatchViewManifestKey) => string

const DIM_TITLE_KEY: Record<string, ExplorerManifestKey> = {
  map: 'explorer.briefing.dim_map',
  mode: 'explorer.briefing.dim_mode',
  playlist: 'explorer.briefing.dim_playlist',
}

// Ordre d'affichage des dimensions : carte, puis sélection (playlist), puis mode
// (demande utilisateur — « Par sélection » en 2e position). Toute dimension hors
// de cette table passe en fin.
const DIM_DISPLAY_ORDER: Record<string, number> = { map: 0, playlist: 1, mode: 2 }

// État vide d'une carte « Par… » : libellé propre à la dimension (carte / mode / sélection).
const DIM_INSUFFICIENT_KEY: Record<string, ExplorerManifestKey> = {
  map: 'explorer.briefing.dim_insufficient_map',
  mode: 'explorer.briefing.dim_insufficient_mode',
  playlist: 'explorer.briefing.dim_insufficient_playlist',
}

const PERF_TIER_KEY: Record<number, ExplorerManifestKey> = {
  1: 'explorer.filters.perf_tier_excellent',
  2: 'explorer.filters.perf_tier_bon',
  3: 'explorer.filters.perf_tier_correct',
  4: 'explorer.filters.perf_tier_faible',
  5: 'explorer.filters.perf_tier_mauvais',
}

// Catégories de moments forts : chaque compteur de ExplorerBriefingDominance,
// avec son libellé (manifest match_view narrative.dominance.*) et son token
// sémantique — RÉUTILISE le mapping du tableau Explorer (ExplorerMatchesTable
// DOMINANCE_LABEL_KEYS / DOMINANCE_COLOR_TOKENS, item 9 / P-9). L'ordre suit la
// priorité narrative (domination → contre-remontada).
const DOMINANCE_ITEMS: {
  field: keyof ExplorerBriefingDominance
  labelKey: MatchViewManifestKey
  token: SemanticToken
}[] = [
  { field: 'dominations', labelKey: 'narrative.dominance.domination', token: 'narrative-dominant' },
  { field: 'humiliations', labelKey: 'narrative.dominance.humiliation', token: 'narrative-humiliation' },
  { field: 'remontadas', labelKey: 'narrative.dominance.remontada', token: 'narrative-remontada' },
  { field: 'debandades', labelKey: 'narrative.dominance.debandade', token: 'narrative-debacle' },
  {
    field: 'contre_remontadas',
    labelKey: 'narrative.dominance.contre_remontada',
    token: 'narrative-contre-remontada',
  },
  { field: 'sabordages', labelKey: 'narrative.dominance.sabordage', token: 'narrative-sabordage' },
  { field: 'abnegations', labelKey: 'narrative.dominance.abnegation', token: 'narrative-abnegation' },
]

export function ExplorerBriefingModules({
  briefing,
  t,
  hideDelta,
}: {
  briefing: ExplorerBriefing
  t: T
  // hideDelta : plein historique (scope == baseline) → deltas « vs habituel »
  // nuls par construction, colonne delta des lignes de dimension masquée (P-1).
  hideDelta: boolean
}) {
  const locale = useAppShellStore((s) => s.locale)
  // Capability 'ranked' migrée du Strip (V4 Phase 4) : le Classement vit désormais
  // dans la 4e colonne de la rangée « Par… », plus dans le socle.
  const hasRanked = useCapability('ranked')
  const tMV: TMV = (key) => formatMessage(matchViewManifest, key, locale)
  const dimensions = [...(briefing.dimensions ?? [])].sort(
    (a, b) => (DIM_DISPLAY_ORDER[a.dimension] ?? 99) - (DIM_DISPLAY_ORDER[b.dimension] ?? 99),
  )
  const contextSplit = briefing.context_split ?? null
  // Seuil servi par le backend (posé hors échantillon faible) pour les libellés d'état vide.
  const minGroup = briefing.min_group_matches ?? 0
  const ranked = briefing.ranked ?? null
  const showRanked = hasRanked && ranked != null && (ranked.kinds?.length ?? 0) > 0
  // « Par contexte » et le Classement par chaîne sont des blocs SIBLINGS de la grille
  // « Par… » (DP-3 : plus de 4e colonne empilée) — cette garde n'indique que leur
  // présence, pour décider du rendu (et de l'early-return) de la grille.
  const hasContextOrRanked = contextSplit != null || showRanked
  // Moments forts : carte omise si aucune catégorie non nulle (item 13).
  const dominance = briefing.dominance ?? null
  const showDominance = dominance != null && DOMINANCE_ITEMS.some((it) => (dominance[it.field] ?? 0) > 0)
  // Arme favorite : l'omission est décidée par le backend (aucun frag mesuré → bloc nil).
  // Ici on ne décide que sa FORME, à partir du nombre de lignes des autres cellules — une
  // carte de dimension en a autant que d'entrées, « Par contexte » deux, le Classement
  // autant de chaînes AFFICHÉES (zéro si la capability du titre l'omet). Aucune mesure du
  // DOM : un écart de hauteur constaté se corrige dans favoriteWeaponSlots.
  const weapons = briefing.weapons ?? null
  // Empilé sous « Par contexte », le bloc paie le chrome de sa carte en plus : la formule
  // le compte et sert alors une arme plutôt que deux. L'habillage, lui, ne change jamais
  // (carte dans tous les cas — décision utilisateur au gate visuel du 2026-09-17).
  const weaponSlots = favoriteWeaponSlots({
    dimensionLines: dimensions.map(dimensionCardLines),
    rankedLines: showRanked ? (ranked?.kinds?.length ?? 0) : 0,
    stacked: contextSplit != null,
  })
  if (dimensions.length === 0 && !hasContextOrRanked && !showDominance && weapons == null) return null

  return (
    <div className="space-y-2 pt-1">
      {/* Rangée « Par… » adaptative (DEC-GRID : auto-fit/minmax → jamais de trou en fin
          de rangée) : cartes de dimension + « Par contexte » + Classement, tous SIBLINGS
          de la MÊME grille (DP-3 — plus d'empilement en 4e colonne). */}
      {(dimensions.length > 0 || hasContextOrRanked || weapons != null) && (
        <div className="grid grid-cols-1 gap-2 @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(240px,1fr))]">
          {dimensions.map((d) => (
            <DimensionCard key={d.dimension} dim={d} t={t} hideDelta={hideDelta} minGroup={minGroup} />
          ))}
          {/* L'arme favorite s'empile SOUS « Par contexte » dans la MÊME cellule quand ce
              bloc existe, et prend sa place quand il est absent : le nombre de cellules de
              la rangée ne change jamais. `self-start` maintient la cellule à sa hauteur de
              contenu — étirée, elle donnerait toute la place à la carte du haut (h-full) et
              ferait déborder l'empilement. */}
          {contextSplit != null &&
            (weapons != null ? (
              <div className="space-y-2 self-start">
                <ContextSplitCard split={contextSplit} t={t} minGroup={minGroup} />
                <FavoriteWeaponBlock weapons={weapons} slots={weaponSlots} t={t} locale={locale} />
              </div>
            ) : (
              <ContextSplitCard split={contextSplit} t={t} minGroup={minGroup} />
            ))}
          {contextSplit == null && weapons != null && (
            <FavoriteWeaponBlock weapons={weapons} slots={weaponSlots} t={t} locale={locale} />
          )}
          {showRanked && ranked != null && <RankedBlock ranked={ranked} t={t} locale={locale} />}
        </div>
      )}
      {showDominance && (
        <DominanceBand dominance={dominance as ExplorerBriefingDominance} t={t} tMV={tMV} />
      )}
    </div>
  )
}

// ─── Module dimensions (C1) ──────────────────────────────────────────────────

function DimensionCard({
  dim,
  t,
  hideDelta,
  minGroup,
}: {
  dim: ExplorerBriefingDimension
  t: T
  hideDelta: boolean
  minGroup: number
}) {
  const titleKey = DIM_TITLE_KEY[dim.dimension]
  return (
    <BriefingSectionCard
      className="h-full"
      title={
        <span className="inline-flex items-center gap-1.5">
          {titleKey ? t(titleKey) : dim.dimension}
          <InfoTooltip content={t('explorer.briefing.tip_dimensions')} iconClass="w-3.5 h-3.5" />
        </span>
      }
    >
      {dim.insufficient ? (
        <EmptyStateNotice
          size="compact"
          title={t('explorer.briefing.insufficient_title')}
          description={t(DIM_INSUFFICIENT_KEY[dim.dimension] ?? 'explorer.briefing.dim_insufficient_map', {
            n: minGroup,
          })}
        />
      ) : (
        <ul className="space-y-1">
          {(dim.entries ?? []).map((e) => (
            <DimensionRow key={e.label} entry={e} t={t} hideDelta={hideDelta} />
          ))}
        </ul>
      )}
    </BriefingSectionCard>
  )
}

function DimensionRow({
  entry,
  t,
  hideDelta,
}: {
  entry: ExplorerBriefingDimensionEntry
  t: T
  hideDelta: boolean
}) {
  const wr = entry.win_rate
  const dw = entry.delta_win_rate
  return (
    <li className="flex items-center gap-2 text-xs">
      {/* Label tronqué : Tooltip stylé (portal, hover immédiat) sur le label complet.
          Le wrapper porte min-w-0 flex-1 (place flex) ; le span interne garde truncate
          w-full pour l'ellipsis. */}
      <Tooltip content={entry.label} className="min-w-0 flex-1">
        <span className="w-full truncate text-foreground">{entry.label}</span>
      </Tooltip>
      {/* DP-10 : nombre seul ; le libellé « X matchs » reste accessible au survol (title). */}
      <span
        className="shrink-0 tabular-nums text-muted-foreground"
        title={t('explorer.briefing.dim_matches', { n: entry.matches })}
      >
        {entry.matches}
      </span>
      <span className="w-10 shrink-0 text-right tabular-nums font-semibold" style={{ color: winRateColor(wr) }}>
        {formatPercentInt(wr)}
      </span>
      {/* Colonne delta « vs habituel » masquée en plein historique (P-1). */}
      {!hideDelta && (
        <span
          className="w-16 shrink-0 text-right tabular-nums"
          style={{ color: tokenCssVar(deltaToken(dw)) }}
        >
          {signOf(dw) > 0 ? '▲' : signOf(dw) < 0 ? '▼' : '='} {formatSignedPoints(dw)}
        </span>
      )}
      {entry.note_tier != null ? (
        <span
          className="w-20 shrink-0 rounded border px-1.5 py-0.5 text-center text-3xs font-semibold"
          style={{
            color: tokenCssVar(`perf-tier-${entry.note_tier}` as SemanticToken),
            borderColor: tokenCssVar(`perf-tier-${entry.note_tier}` as SemanticToken),
          }}
        >
          {t(PERF_TIER_KEY[entry.note_tier] ?? 'explorer.filters.perf_tier_correct')}
        </span>
      ) : (
        <span className="w-20 shrink-0 text-center text-3xs text-muted-foreground">—</span>
      )}
    </li>
  )
}

// ─── Module contexte solo/escouade (C4) : une ligne par contexte social ────────
// Rendu quand le bloc backend est présent (les deux contextes ont au moins un match —
// item 6, P-5) : deux lignes si les deux côtés atteignent le seuil, sinon un état vide
// qui donne les deux comptes (`insufficient`). Libellés « Solo »/« Escouade » réutilisant
// les clés de filtre existantes ; WR coloré via winRateColor (tokens).

function ContextSplitCard({
  split,
  t,
  minGroup,
}: {
  split: ExplorerBriefingContextSplit
  t: T
  minGroup: number
}) {
  return (
    <BriefingSectionCard
      className="h-full"
      title={
        <span className="inline-flex items-center gap-1.5">
          {t('explorer.briefing.context_split_title')}
          <InfoTooltip content={t('explorer.briefing.tip_context')} iconClass="w-3.5 h-3.5" />
        </span>
      }
    >
      {split.insufficient ? (
        <EmptyStateNotice
          size="compact"
          title={t('explorer.briefing.insufficient_title')}
          description={t('explorer.briefing.context_insufficient', {
            solo: split.solo.matches,
            squad: split.squad.matches,
            n: minGroup,
          })}
        />
      ) : (
        <ul className="space-y-1">
          <ContextSplitRow label={t('explorer.filters.context_solo')} group={split.solo} t={t} />
          <ContextSplitRow label={t('explorer.filters.context_squad')} group={split.squad} t={t} />
        </ul>
      )}
    </BriefingSectionCard>
  )
}

function ContextSplitRow({
  label,
  group,
  t,
}: {
  label: string
  group: ExplorerBriefingContextGroup
  t: T
}) {
  const locale = useAppShellStore((s) => s.locale)
  return (
    <li className="flex items-center gap-2 text-xs">
      {/* Label tronqué : Tooltip stylé (portal, hover immédiat) sur le label complet.
          Le wrapper porte min-w-0 flex-1 (place flex) ; le span interne garde truncate
          w-full pour l'ellipsis. */}
      <Tooltip content={label} className="min-w-0 flex-1">
        <span className="w-full truncate text-foreground">{label}</span>
      </Tooltip>
      {/* DP-10 : nombre seul ; le libellé « X matchs » reste accessible au survol (title). */}
      <span
        className="shrink-0 tabular-nums text-muted-foreground"
        title={t('explorer.briefing.dim_matches', { n: group.matches })}
      >
        {group.matches}
      </span>
      <span
        className="w-10 shrink-0 text-right tabular-nums font-semibold"
        style={{ color: winRateColor(group.win_rate) }}
      >
        {formatPercentInt(group.win_rate)}
      </span>
      {/* FDA coloré via kdaNetColor (DP-10) — même convention que la tuile socle FDA. */}
      <span className="w-12 shrink-0 text-right tabular-nums" style={{ color: kdaNetColor(group.kda) }}>
        {formatNumber(group.kda, locale, 2)}
      </span>
    </li>
  )
}

// ─── Bande « Moments forts » (C6) : compteurs de dominance du scope ─────────────
// Bande NUE (DP-5) : plus de BriefingSectionCard ni d'en-tête de carte — un libellé
// discret muted (highlights_title) suivi de la même rangée de pastilles. Une pastille
// par catégorie NON NULLE (zéros omis, item 13), libellés réutilisant
// narrative.dominance.* (manifest match_view) + tokens narrative-* (P-9).

function DominanceBand({
  dominance,
  t,
  tMV,
}: {
  dominance: ExplorerBriefingDominance
  t: T
  tMV: TMV
}) {
  return (
    <div className="flex flex-wrap items-center gap-1.5">
      <span className="text-2xs uppercase tracking-wide text-muted-foreground">
        {t('explorer.briefing.highlights_title')}
      </span>
      <InfoTooltip content={t('explorer.briefing.tip_highlights')} iconClass="w-3.5 h-3.5" />
      {DOMINANCE_ITEMS.map((it) => {
        const count = dominance[it.field] ?? 0
        if (count <= 0) return null
        const color = tokenCssVar(it.token)
        return (
          <span
            key={it.field}
            className="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-2xs font-bold uppercase tracking-wider leading-none whitespace-nowrap"
            style={{
              backgroundColor: `color-mix(in oklab, ${color} 18%, transparent)`,
              borderColor: `color-mix(in oklab, ${color} 55%, transparent)`,
              color,
            }}
          >
            {tMV(it.labelKey)}
            <span className="tabular-nums">×{count}</span>
          </span>
        )
      })}
    </div>
  )
}
