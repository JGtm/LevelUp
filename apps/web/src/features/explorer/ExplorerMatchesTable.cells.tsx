/**
 * Cellules d'ExplorerMatchesTable : un composant par contenu de cellule (ou d'en-tête) qui dépasse une
 * simple valeur. Les définitions de colonnes (`ExplorerMatchesTable.columns.tsx`) les assemblent.
 */
import type { ReactNode } from 'react'

import type { ExplorerMatchRow } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import type { UiTheme } from '@/stores/settingsDraftStore'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { SoloSilhouetteIcon, SquadSilhouetteIcon } from '@/components/icons/people'
import { asDominance } from '@/components/charts/outcomeSequence'
import { DOMINANCE_COLOR_TOKENS, DOMINANCE_LABEL_KEYS } from '@/lib/narrative/dominance'
import { OVERTIME_COLOR_TOKEN, overtimeLabel, overtimeTooltip } from '@/lib/narrative/overtime'
import { mmrDeltaScale, kdaDivergentScale } from '@/lib/accessibility/scales'
import { formatFda } from '@/lib/fda'
import { displayRatingLabel, formatNumber } from '@/lib/formatters'
import { localizeTierLabel } from '@/lib/skillTiers'
import { buildWaypointMatchUrl, waypointLogoSrc } from '@/lib/match-nav/waypointUrl'
import type { ExplorerT, MatchViewT } from './ExplorerMatchesTable.logic'
import {
  hasPerfPlacementSignal,
  hasPlacementSignal,
  PlacementPendingCell,
} from './ExplorerMatchesTable.placement'
import { useAppShellStore } from '@/stores/appShellStore'

export function DeltaMmrValue({ v }: { v: number | null | undefined }): ReactNode {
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
export function TwoLineHeader({ label }: { label: string }): ReactNode {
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

/** Bouton « Ouvrir » de la 1re colonne : seul déclencheur de navigation vers le match. */
export function OpenMatchButton({ onOpen, t }: { onOpen: () => void; t: ExplorerT }) {
  return (
    <button
      type="button"
      className="group flex items-center justify-center text-muted-foreground hover:text-foreground transition-colors"
      onClick={onOpen}
      aria-label={t('explorer.matches.col_open')}
    >
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" className="h-3.5 w-3.5 opacity-50 group-hover:opacity-100 transition-opacity" aria-hidden="true">
        <path d="M6.22 8.72a.75.75 0 0 0 1.06 1.06l5.22-5.22v1.69a.75.75 0 0 0 1.5 0v-3.5a.75.75 0 0 0-.75-.75h-3.5a.75.75 0 0 0 0 1.5h1.69L6.22 8.72Z" />
        <path d="M3.5 6.75c0-.69.56-1.25 1.25-1.25H7A.75.75 0 0 0 7 4H4.75A2.75 2.75 0 0 0 2 6.75v4.5A2.75 2.75 0 0 0 4.75 14h4.5A2.75 2.75 0 0 0 12 11.25V9a.75.75 0 0 0-1.5 0v2.25c0 .69-.56 1.25-1.25 1.25h-4.5c-.69 0-1.25-.56-1.25-1.25v-4.5Z" />
      </svg>
    </button>
  )
}

/** Lien externe vers la page du match sur Halo Waypoint. */
export function WaypointLink({
  playerSlug,
  matchId,
  titleSlug,
  theme,
  t,
}: {
  playerSlug: string
  matchId: string
  titleSlug: string
  theme: UiTheme
  t: ExplorerT
}) {
  return (
    <a
      href={buildWaypointMatchUrl(playerSlug, matchId, titleSlug)}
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
  )
}

/** Rond du symbole de contexte : même taille pour Solo et Escouade, la colonne reste étroite. */
const CONTEXT_SYMBOL_CLASS = 'inline-flex h-[22px] w-[22px] shrink-0 items-center justify-center rounded-full'

/**
 * Colonne « Contexte » : un symbole dans un rond teinté, une silhouette pour Solo, trois pour Escouade. Le texte
 * (« Solo » / « Escouade ») est le nom accessible et l'infobulle du symbole. Escouade prend le jeton `info`, Solo le
 * texte atténué du thème. La pastille « bot » (un coéquipier était un bot, Carrière seulement) reste à côté, en
 * badge d'état système.
 */
export function SquadContextCell({ row, isSquad, t }: { row: ExplorerMatchRow; isSquad: boolean; t: ExplorerT }) {
  const label = isSquad ? t('explorer.matches.squad_party') : t('explorer.matches.squad_solo')
  const info = tokenCssVar('info')
  return (
    <span className="inline-flex items-center gap-1">
      <span
        role="img"
        aria-label={label}
        title={label}
        className={isSquad ? CONTEXT_SYMBOL_CLASS : `${CONTEXT_SYMBOL_CLASS} bg-muted text-muted-foreground`}
        style={isSquad ? { color: info, backgroundColor: `color-mix(in oklab, ${info} 16%, transparent)` } : undefined}
      >
        {isSquad ? <SquadSilhouetteIcon /> : <SoloSilhouetteIcon />}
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
}

export function DominanceCell({
  flagValue,
  row,
  locale,
  tMV,
}: {
  flagValue: number | null | undefined
  row: ExplorerMatchRow
  locale: Locale
  tMV: MatchViewT
}) {
  const flag = asDominance(flagValue)
  const labelKey = flag ? DOMINANCE_LABEL_KEYS[flag] : undefined
  const colorToken = flag ? DOMINANCE_COLOR_TOKENS[flag] : undefined
  // La prolongation est INDÉPENDANTE de la dominance : un match peut
  // porter les deux pastilles, l'une des deux, ou aucune.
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
}

export function KdaValue({ v }: { v: number | null | undefined }): ReactNode {
  const locale = useAppShellStore((s) => s.locale)
  if (v == null) return '-'
  // KDA net signé (les deux titres) → échelle divergente autour de 0.
  const colorToken = kdaDivergentScale(v)
  return (
    <span
      className="font-mono tabular-nums font-semibold"
      style={{ color: tokenCssVar(colorToken) }}
    >
      {formatFda(v, locale)}
    </span>
  )
}

export function PerfCell({ row: r, locale }: { row: ExplorerMatchRow; locale: Locale }): ReactNode {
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
      {formatNumber(r.perf_score, locale, 1)}
    </span>
  )
}

export function DeltaPerfCell({
  v,
  row,
  locale,
}: {
  v: number | null | undefined
  row: ExplorerMatchRow
  locale: Locale
}): ReactNode {
  if (v == null) {
    // V72-34 : même badge de placement PERF que la colonne Perf (ΔPerf en
    // dérive directement — jamais l'un sans l'autre).
    return hasPerfPlacementSignal(row) ? (
      <PlacementPendingCell row={row} locale={locale} variant="perf" />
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
}

export function RatingCell({
  ratingType,
  row,
  locale,
}: {
  ratingType: string | null | undefined
  row: ExplorerMatchRow
  locale: Locale
}) {
  // Normalisé : la famille LUSR (dont la row d'audit 'LUSR_V2') s'affiche
  // 'LUSR' — la v2 est transparente pour l'utilisateur (cf. displayRatingLabel).
  const v = displayRatingLabel(ratingType)
  if (v == null) {
    // V72-32 : rating_type est nil PENDANT la phase de placement (par
    // construction, cf. applyLUSRPlacements/applyCSRPlacements) → même
    // badge que Perf/ΔPerf plutôt qu'un "-" qui lit "aucun classement
    // ne s'applique ici" (faux pour un match en placement).
    return hasPlacementSignal(row) ? (
      <PlacementPendingCell row={row} locale={locale} />
    ) : (
      <span className="font-mono">-</span>
    )
  }
  return <span className="font-mono">{v}</span>
}

export function RankCell({ row: r, locale, t }: { row: ExplorerMatchRow; locale: Locale; t: ExplorerT }): ReactNode {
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
}
