/**
 * _chartSections — graphes analytiques d'UNE session, exposés SECTION PAR SECTION.
 *
 * Rendu identique en vue principale (session active) et dans le drawer (session
 * comparée) → comparaison "côte à côte" : on lit la session A à gauche et la session B
 * à droite, mêmes graphes alignés. Pas de graphe combiné A/B.
 *
 * Chaque entrée du record renvoyé est UNE section, indexée par une clé stable de
 * `_sections.ts` : la page peut ainsi composer des rangées partagées gauche/droite
 * (D16) sans connaître le contenu des cartes.
 *
 * LES TITRES DE SECTION NE VIVENT PAS ICI (chantier « sections transverses », 2026-09-22) :
 * « Bilan » et « Match par match » coiffent des GROUPES de clés, et le groupe d'une clé se
 * lit dans `_sections.ts` (`SESSION_SECTION_GROUPS`). Ce module ne connaît que les cartes —
 * c'est `SessionColumnBody` qui pose les titres, aux mêmes rangées des deux côtés de la
 * comparaison.
 *
 * - `compact` : colonne divisée (drawer ouvert) — barres du partage de la tête plus fines, axe plus petit.
 * - `participationSide` / `participationColor` : l'axe du profil de participation est à
 *   DROITE + couleur A en vue single, à GAUCHE + couleur B dans le drawer → effet miroir.
 */
import type { ReactNode } from 'react'

import type { SemanticToken } from '@/lib/accessibility'
import type {
  FirstBloodPlayerSeriesDTO,
  IntensityMatchRow,
  SessionCompareEntry,
  SessionDetailMatchRow,
} from '@/lib/api/types'

import { InfoTooltip } from '@/components/ui/info-tooltip'
import { EfficiencyTooltipText } from '@/components/charts/EfficiencyTooltipText'
import { FirstBloodLanes } from '@/components/charts/FirstBloodLanes'
import { firstBloodMaxSec, toFirstBloodSeries } from '@/features/_shared/firstBlood'
import { useAppShellStore } from '@/stores/appShellStore'
import type { CompareScale } from './_compareScale'
import type { SessionSectionKey } from './_sections'
import { useSessionT } from './_shared'
import { SessionOutcomeDonut } from './SessionOutcomeDonut'
import { SessionKillsDonut } from './SessionKillsDonut'
import { SessionModeBreakdown } from './SessionModeBreakdown'
import { SessionPlacementBreakdown } from './SessionPlacementBreakdown'
import { SessionFdaRadar } from './SessionFdaRadar'
import { SessionFragsRadar } from './SessionFragsRadar'
import { SessionFdaBars } from './SessionFdaBars'
import { SessionParticipationBars } from './SessionParticipationBars'
import { SessionNetScoreArea } from './SessionNetScoreArea'
import { SessionFdaGapCumulative } from './SessionFdaGapCumulative'
import { SessionNetLivesCumulative } from './SessionNetLivesCumulative'
import { SessionLeadShareChart } from './SessionLeadShareChart'
import { SessionRolesDonut } from './SessionRolesDonut'
import { CUMULATIVE_GAP_CHARTS_SHOWN } from '@/lib/charts/cumulativeGapChartsVisibility'
import { SessionIntensityProfile } from './SessionIntensityProfile'
import { SessionMmrDumbbell } from './SessionMmrDumbbell'
import { SessionPerfTrend } from './SessionPerfTrend'
import { SessionEngagementChart } from './SessionEngagementChart'
import { SessionEngagementCumulative } from './SessionEngagementCumulative'
import { FeatureGate } from '@/lib/capabilities/FeatureGate'
import { useCapability } from '@/lib/capabilities/capabilities'
import { SessionDamageComposite } from './SessionDamageComposite'
import { sessionPerMinuteRates } from './sessionPerMinute.logic'
import { useProvidesDamageTaken } from '@/lib/damage/effectiveHp'
import { SessionOcdrBars } from './SessionOcdrBars'
import { SessionCareerXP } from './SessionCareerXP'

/**
 * PAIR_GRID_CLASS — LE GABARIT DE LA RANGEE DE DEUX GRAPHES, et il n'y en a qu'un.
 *
 * LE NOMBRE DE COLONNES SE DIT SUR LA LARGEUR DE LA RANGEE ELLE-MEME, jamais sur la fenetre ni sur
 * un drapeau de la page : une piste ne descend pas sous 22 rem (une carte de graphe y reste lisible),
 * donc deux colonnes des que la rangee mesure 45,5 rem (728 px) et une seule en dessous. La rangee
 * vit aussi bien dans la colonne pleine page que dans chaque moitie de la comparaison, et chacune
 * choisit ainsi d'apres sa propre largeur — sans conteneur a poser sur une piste de la grille
 * partagee (`grid-rows-subgrid`).
 *
 * `min-w-0` DES DEUX COTES DE LA FRONTIERE. Drawer ouvert, la colonne de gauche cesse d'etre un
 * bloc pour devenir une grille (`grid-rows-subgrid`) : tout ce qu'elle contient devient un ELEMENT DE
 * GRILLE, et un element de grille a `min-width: auto` — il refuse de descendre sous la largeur
 * intrinseque de son contenu. Le `min-w-0` sur la rangee laisse la rangee retrecir ; le
 * `[&>*]:min-w-0` laisse retrecir la ou les cartes qu'elle porte.
 *
 * Cinq rangees partageaient ce littéral (regle CLAUDE.md n°6, <= 2 copies) : la constante est la
 * source unique, et `sessionShrink.guard.test.ts` interdit le retour du littéral.
 */
export const PAIR_GRID_CLASS =
  'grid min-w-0 gap-6 [&>*]:min-w-0 [grid-template-columns:repeat(auto-fit,minmax(min(100%,22rem),1fr))]'

interface Props {
  entry: SessionCompareEntry | null
  matches: SessionDetailMatchRow[]
  /** Colonne divisée (vue compacte / drawer) : seule la disposition du partage de la tête change. */
  compact?: boolean
  participationSide?: 'left' | 'right'
  participationColor?: SemanticToken
  /** Bornes d'axe partagées A/B (mode comparaison) — fige les échelles pour comparabilité. */
  scale?: CompareScale
  /** Profil d'intensité (frags par phase) de la session — calculé côté Go (payload). */
  intensityRows?: IntensityMatchRow[]
  /** Premiers frag/mort par match de la session — calculés côté Go (payload). */
  firstBlood?: FirstBloodPlayerSeriesDTO[]
}

export function useSessionChartSections({
  entry,
  matches,
  compact = false,
  participationSide = 'right',
  participationColor = 'compare-a',
  scale,
  intensityRows,
  firstBlood: firstBloodRows,
}: Props) {
  const t = useSessionT()
  const locale = useAppShellStore((s) => s.locale)
  // Masquage par capability (décision produit : retrait silencieux, pas de carte vide).
  // team_mmr absent (Halo 5) → la carte « challenge MMR » disparaît entièrement.
  const hasTeamMmr = useCapability('team_mmr')
  // La Mainmise vient du score du film : la carte n'existe que sur un titre qui decode le film.
  const hasFilmDecoder = useCapability('replay')

  const outcomeDonut = (
    <SessionOutcomeDonut title={t('session.detail.chart_outcomes_title')} matches={matches} />
  )
  const killsDonut = (
    <SessionKillsDonut
      title={t('session.detail.chart_kills_donut_title')}
      matches={matches}
      kda={entry?.kda ?? null}
    />
  )
  const modeBreakdown = (
    <SessionModeBreakdown
      title={t('session.detail.chart_mode_breakdown_title')}
      matches={matches}
      yMax={scale?.modeMaxCount}
    />
  )
  const placementBreakdown = (
    <SessionPlacementBreakdown
      title={t('session.detail.chart_placement_title')}
      matches={matches}
      yMax={scale?.placementMaxCount}
      axisMaxOverride={scale?.placementAxisMax}
    />
  )
  const fdaRadar = <SessionFdaRadar title={t('session.detail.chart_fda_per_game_title')} matches={matches} />
  const fragsRadar = <SessionFragsRadar title={t('session.detail.chart_frags_radar_title')} entry={entry} />
  // « Stats par minute » : les dégâts par minute s'ajoutent au graphe (axe de droite) quand la
  // session en porte ; son titre les nomme alors, avec une aide qui dit comment la cadence est
  // calculée.
  const perMinute = sessionPerMinuteRates(matches, useProvidesDamageTaken())
  const perMinuteHasDamage = perMinute?.damageDealt != null || perMinute?.damageTaken != null
  const fdaBars = (
    <SessionFdaBars
      title={
        perMinuteHasDamage ? (
          <span className="flex items-center gap-1.5">
            {t('session.detail.chart_fda_damage_per_minute_title')}
            <InfoTooltip content={t('session.detail.chart_fda_damage_info')} />
          </span>
        ) : (
          t('session.detail.chart_fda_per_minute_title')
        )
      }
      matches={matches}
      mode="minute"
      yDomain={scale?.fdaMinute}
      yDomainRight={scale?.damageMinute}
    />
  )
  const participation = (
    <SessionParticipationBars
      title={t('session.compare.participation_title')}
      entry={entry}
      axisSide={participationSide}
      colorToken={participationColor}
    />
  )
  const netScore = (
    <SessionNetScoreArea
      title={t('session.detail.chart_net_score_title')}
      matches={matches}
      yDomain={scale?.netScore}
    />
  )
  // Écart cumulé au FDA attendu (D2) — self-gate capability `expected_stats`
  // (null sur un titre sans FDA attendu, ex. Halo 5). Pleine largeur (pas de
  // wrapper grid) pour ne rien laisser d'affiché quand masqué.
  const fdaGap = (
    <SessionFdaGapCumulative title={t('session.detail.chart_fda_gap_title')} matches={matches} />
  )
  // Balance des dégâts cumulée (P3) — self-gate capability `damage_taken` (null
  // sur un titre sans dégâts subis, ex. Halo 5). Pleine largeur comme fdaGap.
  const netLives = CUMULATIVE_GAP_CHARTS_SHOWN ? (
    <SessionNetLivesCumulative
      title={t('session.detail.chart_net_lives_title')}
      matches={matches}
      yDomain={scale?.netLives}
    />
  ) : null
  // Intensité — profil médian des parts de frags par phase + enveloppe P25–P75
  // (pleine largeur). Phases calculées côté Go (payload intensity_rows) ; le
  // composant retombe sur l'état vide si aucune manche exploitable.
  const intensity = (
    <SessionIntensityProfile
      title={t('session.detail.chart_intensity_title')}
      rows={intensityRows ?? []}
    />
  )
  // Premier frag / première mort — une bande (session solo), 1 point par match.
  // Titre et état vide portés par le manifest partagé first_blood, comme sur
  // l'Escouade et Timeseries. Pleine largeur, adjacent au profil d'intensité :
  // les deux se lisent sur la chronologie du match.
  const firstBloodSeries = toFirstBloodSeries(firstBloodRows)
  const firstBlood = (
    <FirstBloodLanes data={firstBloodSeries} maxSec={firstBloodMaxSec(firstBloodSeries)} />
  )
  const mmr = hasTeamMmr ? (
    <SessionMmrDumbbell title={t('session.detail.chart_mmr_title')} matches={matches} />
  ) : null
  const perf = <SessionPerfTrend title={t('session.detail.chart_perf_title')} matches={matches} />
  const engagement = (
    <FeatureGate capability="engagement">
      <SessionEngagementChart
        title={t('session.detail.chart_engagement_title')}
        matches={matches}
        entry={entry}
        yDomain={scale?.engagement}
      />
      {/* Écart d'engagement cumulé (P4) — cumul du résidu pondéré par la durée. */}
      {CUMULATIVE_GAP_CHARTS_SHOWN && (
        <SessionEngagementCumulative
          title={t('session.detail.chart_engagement_cumulative_title')}
          matches={matches}
          entry={entry}
          yDomain={scale?.engagementGap}
        />
      )}
    </FeatureGate>
  )
  const ocdr = (
    <SessionOcdrBars
      title={
        <span className="flex items-center gap-1.5">
          {t('session.compare.ocdr_title')}
          <InfoTooltip content={<EfficiencyTooltipText locale={locale} />} />
        </span>
      }
      matches={matches}
    />
  )
  const damage = <SessionDamageComposite title={t('session.detail.chart_damage_title')} matches={matches} />
  // XP de carrière estimée (V72-13) — DERNIER bloc de la section « Match par match » :
  // elle se lit match par match, comme ses voisines.
  // Auto-gate data-driven : masqué si aucun match ne porte career_xp_estimated (H5).
  const careerXp = (
    <SessionCareerXP
      title={
        <span className="flex items-center gap-1.5">
          {t('session.detail.career_xp_title')}
          <InfoTooltip content={t('session.detail.career_xp_tooltip')} />
        </span>
      }
      matches={matches}
    />
  )

  // Gabarit des rangees a deux graphes (`PAIR_GRID_CLASS`) : une piste `auto-fit` de 22 rem au moins, donc
  // deux graphes cote a cote quand la colonne a la place, un seul sinon (drawer de comparaison ouvert).

  // Chaque entree = UNE section de la colonne (cle stable de `_sections.ts`). Les
  // regroupements deux-colonnes historiques (donuts, radars, ...) restent des sections
  // uniques : le rendu pleine page est strictement identique a avant.
  const sections: Partial<Record<SessionSectionKey, ReactNode>> = {
    outcomes_kills: (
      <div className={PAIR_GRID_CLASS}>
        {outcomeDonut}
        {killsDonut}
      </div>
    ),
    mode_placement: (
      <div className={PAIR_GRID_CLASS}>
        {modeBreakdown}
        {placementBreakdown}
      </div>
    ),
    fda_radars: (
      <div className={PAIR_GRID_CLASS}>
        {fdaRadar}
        {fragsRadar}
      </div>
    ),
    netscore_fda: (
      <div className={PAIR_GRID_CLASS}>
        {netScore}
        {fdaBars}
      </div>
    ),
    fda_gap: fdaGap,
    ...(netLives ? { net_lives: netLives } : {}),
    ...(hasFilmDecoder
      ? { lead_share: <SessionLeadShareChart matches={matches} entry={entry} compact={compact} /> }
      : {}),
    ...(hasFilmDecoder ? { roles: <SessionRolesDonut entry={entry} /> } : {}),
    intensity,
    first_blood: firstBlood,
    participation,
    mmr_ocdr: mmr ? (
      <div className={PAIR_GRID_CLASS}>
        {mmr}
        {ocdr}
      </div>
    ) : (
      ocdr
    ),
    perf,
    engagement,
    damage,
    career_xp: careerXp,
  }

  return sections
}
