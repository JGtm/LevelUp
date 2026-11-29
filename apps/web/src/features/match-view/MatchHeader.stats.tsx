/**
 * MatchHeaderStats — la ligne de chiffres de la carte d'en-tête du match : résultat (issue, domination,
 * prolongation), score (et points aside des modes à manches), performance, mainmise et rang.
 *
 * Une cellule absente (pas de score, de performance, de mainmise ou de rang) disparaît sans laisser de trou : la
 * ligne est une suite de cellules, pas une grille de colonnes fixes. Le rang prend la place restante.
 */
import type { ReactNode } from 'react'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { NarrativeBadge } from '@/components/feedback/NarrativeBadge'
import { tokenVar } from '@/lib/accessibility'
import { OVERTIME_COLOR_TOKEN, overtimeLabel, overtimeTooltip } from '@/lib/narrative/overtime'
import { matchViewManifest } from '@/lib/i18n/generated/match_view'
import { useOutcomeLabel } from '@/lib/i18n/fieldMappings'
import type { MatchViewHeader as MatchViewHeaderData, MatchViewRank } from '@/lib/api/types'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import { DominanceBadgeInline } from './MatchHeader.badges'
import { ON_IMAGE_MUTED_CLASS, ON_IMAGE_RULE_CLASS } from './MatchHeader.onImage'
import { RankCell } from './MatchHeader.perfRank'
import { hasHeaderPerformance, headerOutcomeColor, headerPerformanceColor } from './MatchHeader.utils'
import { LeadShareBlock } from './MatchLeadShare'
import { showsLeadShare } from './matchLeadShare.logic'

const LABEL_CLASS = `text-2xs font-semibold uppercase tracking-wider ${ON_IMAGE_MUTED_CLASS}`

/** Une cellule de la ligne : un filet à gauche (sur grand écran) sépare les cellules voisines. */
function StatCell({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <div
      className={`flex flex-col justify-center gap-1.5 px-5 lg:border-l lg:px-6 lg:first:border-l-0 ${ON_IMAGE_RULE_CLASS}`}
    >
      {label && <span className={LABEL_CLASS}>{label}</span>}
      {children}
    </div>
  )
}

function ResultCell({ header, locale }: { header: MatchViewHeaderData; locale: MatchViewLocale }) {
  // Le backend sert la CLÉ canonique d'issue (win|loss|tie|dnf, D5 2026-09-07) — le web
  // localise depuis les mappings du titre, jamais un texte reçu de l'API.
  const outcomeLabel = useOutcomeLabel(header.outcome ?? '')
  return (
    <StatCell label={matchViewManifest['match_view.header.result_label'][locale]}>
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-3xl font-extrabold leading-none" style={{ color: headerOutcomeColor(header) }}>
          {outcomeLabel}
        </span>
        {header.dominance_badge && (
          <DominanceBadgeInline
            labelKey={header.dominance_badge.label_key}
            flag={header.dominance_badge.flag}
            locale={locale}
          />
        )}
        {/* Prolongation : marqueur INDÉPENDANT du badge dominance — les deux
            peuvent coexister sur un même match (ex. remontada en prolongation). */}
        {header.is_overtime && (
          <NarrativeBadge
            className="self-center"
            label={overtimeLabel(locale)}
            title={overtimeTooltip(locale, header.overtime_seconds)}
            colorVar={tokenVar(OVERTIME_COLOR_TOKEN)}
            size="sm"
          />
        )}
      </div>
    </StatCell>
  )
}

/**
 * L'AIDE ET LE SCORE DE L'API, quand le score affiché compte des MANCHES.
 *
 * Sur un mode qui se décide aux manches (Oddball et consorts), le score rendu par l'API est
 * un CUMUL DE POINTS sur toutes les manches : il ne dit pas qui a gagné, et sur quatre
 * matchs du corpus mesuré il donne même l'avantage au camp qui a perdu. L'en-tête affiche
 * donc les manches, et relègue les points ici — en petit, grisé, à côté (demande
 * utilisateur du 2026-08-29).
 *
 * NE REND RIEN sur un mode en points : le libellé principal EST déjà le score de l'API,
 * l'écrire deux fois n'apprendrait rien. C'est le serveur qui tranche (`score_kind`), pas
 * ce composant — la règle vit dans `analysis.ReadTeamScore`, elle n'est pas ré-écrite ici.
 */
function ScoreRoundsAside({ header, locale }: { header: MatchViewHeaderData; locale: MatchViewLocale }) {
  if (header.score_kind !== 'rounds') return null
  const t = MATCH_VIEW_TEXT[locale]
  return (
    <>
      <InfoTooltip content={t.scoreRoundsHint} iconClass="w-4 h-4" />
      {header.score_points_label && (
        <span className={`text-sm tabular-nums ${ON_IMAGE_MUTED_CLASS}`}>{t.scorePointsAside(header.score_points_label)}</span>
      )}
    </>
  )
}

function ScoreCell({ header, locale }: { header: MatchViewHeaderData; locale: MatchViewLocale }) {
  const labelKey =
    header.score_kind === 'rounds' ? 'match_view.header.score_rounds_label' : 'match_view.header.score_label'
  return (
    <StatCell label={matchViewManifest[labelKey][locale]}>
      <div className="flex flex-wrap items-baseline gap-2">
        <span className="text-3xl font-extrabold leading-none tabular-nums" style={{ color: headerOutcomeColor(header) }}>
          {header.score_label}
        </span>
        <ScoreRoundsAside header={header} locale={locale} />
      </div>
    </StatCell>
  )
}

interface MatchHeaderStatsProps {
  header: MatchViewHeaderData
  rank: MatchViewRank
  locale: MatchViewLocale
}

export function MatchHeaderStats({ header, rank, locale }: MatchHeaderStatsProps) {
  const t = MATCH_VIEW_TEXT[locale]
  const leadShare = {
    leadShare: header.lead_share,
    leadChanges: header.lead_changes,
    replayAvailable: header.replay_available === true,
  }

  return (
    <div
      data-testid="match-header-stats"
      className={`flex flex-wrap items-stretch gap-y-4 border-t bg-scrim/35 py-4 lg:flex-nowrap ${ON_IMAGE_RULE_CLASS}`}
    >
      <ResultCell header={header} locale={locale} />
      {header.score_label && <ScoreCell header={header} locale={locale} />}
      {hasHeaderPerformance(header) && (
        <StatCell label={t.performance}>
          <span className="text-3xl font-black leading-none tabular-nums" style={{ color: headerPerformanceColor(header) }}>
            {header.performance_display}
          </span>
        </StatCell>
      )}
      {/* La Mainmise s'intercale entre Performance et Rang. */}
      {showsLeadShare(leadShare) && (
        <StatCell>
          <LeadShareBlock {...leadShare} locale={locale} />
        </StatCell>
      )}
      {rank.rating_type !== 'none' && (
        <div
          className={`flex min-w-[18rem] flex-1 items-center px-5 lg:border-l lg:px-6 ${ON_IMAGE_RULE_CLASS}`}
        >
          <RankCell rank={rank} locale={locale} />
        </div>
      )}
    </div>
  )
}
