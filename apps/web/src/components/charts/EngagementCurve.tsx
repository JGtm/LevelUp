/**
 * EngagementCurve — Mock 10 (intra-match) et Mock 11 (session/periode).
 *
 * Trois courbes superposees :
 *   - Equipe alliee (gris fonce, fine)        — pace per_player
 *   - Attendu (gris medium, pointille)         — coef × team
 *   - Joueur (couleur saturee, epaisse 4px)   — pace observed
 *
 * Exigences §8.6 du doc reflexion (obligatoires) :
 *   - Auto-zoom Y dynamique (range affiche dans label)
 *   - Hierarchie visuelle marquee (joueur 4px sature, attendu 1.5px pointille,
 *     equipe 1.5px effacee)
 *
 * Rejetes explicitement : gap shading, pastille FormScore in-chart.
 *
 * Reutilise pour Match View intra-match (1 point = 10s, smooth=true) et pour
 * Session/Periode (1 point = 1 match, smooth=false avec markers visibles).
 */
import { useCallback, useMemo } from 'react'
import type { EChartsCoreOption } from 'echarts/core'

import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'

import { ChartCard, type ChartSeries } from './ChartCard'
import { buildEngagementOption } from './engagementOption'

export interface EngagementCurvePoint {
  /** Timestamp en ms (Match View) ou index match (Session) */
  x: number
  /** Pace equipe alliee per_player */
  paceTeam: number
  /** Pace attendu = coef × team */
  paceAttendu: number
  /** Pace joueur observe */
  paceJoueur: number
  /** Optionnel : pace lobby per_player (Mock 15 v2 / Match View context) */
  paceLobby?: number
  /** Mort post-creux > 30s (annotation triangle rouge) */
  isPassiveDeath?: boolean
  /** Periode post-mort active (bande rouge translucide) */
  postDeath?: boolean
}

export interface EngagementCurveProps {
  /** Titre affiche dans la ChartCard. */
  title?: string
  /** Subtitle / sous-titre optionnel. */
  subtitle?: string
  /** Donnees ordonnees chronologiquement. */
  points: EngagementCurvePoint[]
  /** Format des labels X axis. */
  xFormatter?: (x: number) => string
  /** Mode de granularite : 'intra' (smooth) ou 'session' (lineaire avec markers). */
  granularity?: 'intra' | 'session'
  /**
   * Fin du match en ms (mode 'intra') : l'axe devient l'axe du temps PARTAGÉ de l'onglet Chronologie, de 0 à
   * cette fin, sur la grille des autres graphiques empilés (`matchTimeAxis`). Absent : axe par catégories, qui
   * s'arrête au dernier échantillon.
   */
  timeAxisEndMs?: number
  /** Etat externe (loading/error/empty). Cf ChartCard. */
  state?: 'loading' | 'error' | 'empty' | 'ready'
  /** Hauteur en px. Default 280 (chart-tall). */
  height?: number
  /**
   * Masque la serie "Attendu" quand l'attendu n'a pas de base fiable —
   * c'est-a-dire quand expected_basis === 'cold_start' (aucun historique
   * exploitable → coef 1.0 par defaut, l'attendu ne veut rien dire). Indexe
   * sur expected_basis (modele lobby-anchored v2), plus sur confidence (qui
   * qualifie l'historique du PERCENTILE, pas l'attendu).
   */
  hideAttendu?: boolean
  /**
   * Libellés localisés des courbes. Fournis par le parent (qui a la locale)
   * via le manifest engagement.trace.*. Défaut bilingue (manifest common.charts.engagement_trace_*) si absent.
   *   - team     : « Équipe réelle » (moyenne par joueur, joueur INCLUS)
   *   - expected : « Joueur attendu » (coef × pace lobby — réponse habituelle)
   *   - player   : « Joueur réel » (rythme observé du joueur)
   *   - lobby    : « Lobby » (pace lobby per-player, l'ancre — TOOLTIP seulement,
   *     pas dessiné, cf. D4 : 3 courbes max)
   */
  seriesLabels?: EngagementSeriesLabels
  /**
   * Message affiché quand state === 'error'. On ne montre JAMAIS d'erreur brute
   * (« Error ») : un échec de chargement engagement est rendu comme un état vide
   * neutre, conforme aux autres blocs Timeseries. Défaut bilingue (common.charts.engagement_error) si absent ; le parent
   * (qui a la locale) fournit la version localisée via le manifest.
   */
  errorMessage?: string
}

export interface EngagementSeriesLabels {
  team: string
  expected: string
  player: string
  /** Libellé de la ligne « Lobby » du tooltip (l'ancre, non dessinée). */
  lobby: string
}

/**
 * Libelles de repli des courbes, dans la locale du shell. Le parent localise passe
 * normalement les siens (manifest `engagement.trace.*`) ; ces defauts existent pour les
 * montages qui ne le font pas, et ils sont BILINGUES — un defaut FR en dur ici serait une
 * string UI sans parite EN (CLAUDE.md n°1).
 */
function defaultSeriesLabels(locale: Locale): EngagementSeriesLabels {
  return {
    team: formatMessage(commonManifest, 'common.charts.engagement_trace_team', locale),
    expected: formatMessage(commonManifest, 'common.charts.engagement_trace_expected', locale),
    player: formatMessage(commonManifest, 'common.charts.engagement_trace_player', locale),
    lobby: formatMessage(commonManifest, 'common.charts.engagement_trace_lobby', locale),
  }
}

/**
 * EngagementCurve — composant generique reutilisable pour Match View
 * (intra-match) et Session (1 point = 1 match).
 */
export function EngagementCurve(props: EngagementCurveProps) {
  const {
    title,
    subtitle,
    points,
    xFormatter,
    granularity = 'intra',
    timeAxisEndMs,
    state = 'ready',
    height = 280,
    hideAttendu = false,
    seriesLabels: seriesLabelsProp,
    errorMessage,
  } = props

  const locale = useAppShellStore((s) => s.locale)
  const seriesLabels = useMemo(
    () => seriesLabelsProp ?? defaultSeriesLabels(locale),
    [seriesLabelsProp, locale],
  )

  const buildOption = useCallback(
    (series: ChartSeries<EngagementCurvePoint>[]): EChartsCoreOption => {
      const pts = series[0]?.datapoints ?? points
      return buildEngagementOption(pts, granularity, xFormatter, { hideAttendu, labels: seriesLabels, locale, timeAxisEndMs })
    },
    [points, granularity, xFormatter, hideAttendu, seriesLabels, locale, timeAxisEndMs],
  )

  // Series typee pour ChartCard. On la laisse vide quand state='empty'/'error'
  // OU quand `points` est vide pour que ChartCard rende son emptyMessage au
  // lieu d'un canvas blanc sans contexte.
  const isError = state === 'error'
  const series: ChartSeries<EngagementCurvePoint>[] =
    state === 'empty' || isError || points.length === 0
      ? []
      : [{ key: 'engagement', datapoints: points }]

  // Sur erreur : état vide NEUTRE avec message humain (jamais « Error » brut),
  // conforme aux autres blocs Timeseries. On ne passe PAS `error` à ChartCard
  // (qui rendrait son habillage d'erreur) — on dégrade en empty.
  const emptyMessage = isError
    ? (errorMessage ?? formatMessage(commonManifest, 'common.charts.engagement_error', locale))
    : (subtitle ?? formatMessage(commonManifest, 'common.charts.engagement_empty', locale))

  return (
    <ChartCard
      title={title}
      series={series}
      loading={state === 'loading'}
      emptyMessage={emptyMessage}
      height={height}
      buildOption={buildOption}
    />
  )
}
