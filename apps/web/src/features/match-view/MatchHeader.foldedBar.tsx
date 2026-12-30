/**
 * MatchFoldedBar — la barre d'une ligne qui prend la place de la carte d'en-tête quand celle-ci est sortie de
 * l'écran : navigation entre matchs, titre et rappel, résultat et score, performance, mainmise, rang et boutons.
 * Même fond que la carte (image sous voile). Les onglets de la page se collent juste dessous.
 *
 * Accessibilité : un seul `h1` dans la page (celui de la carte). Ce que la barre répète de la carte (titre, date,
 * score, chiffres) est dans des groupes `aria-hidden` : un lecteur d'écran ne l'entend pas deux fois. Les boutons
 * gardent leur nom. Cachée, la barre est `inert` : ni focus ni lecture. Hors mouvement réduit, elle glisse ; sinon
 * elle apparaît sans transition.
 */
import { NarrativeBadge } from '@/components/feedback/NarrativeBadge'
import { tokenVar } from '@/lib/accessibility'
import { formatLeadChanges, formatLeadShare } from '@/lib/charts/leadShare/model'
import { LEAD_SHARE_TEXT } from '@/lib/charts/leadShare/text'
import { matchStartText } from '@/lib/formatters/matchStart'
import { matchViewManifest } from '@/lib/i18n/generated/match_view'
import { useOutcomeLabel } from '@/lib/i18n/fieldMappings'
import { OVERTIME_COLOR_TOKEN, overtimeLabel, overtimeTooltip } from '@/lib/narrative/overtime'
import type { MatchViewHeader as MatchViewHeaderData, MatchViewRank } from '@/lib/api/types'
import { FOLDED_BAR_DETAIL_CLASS, FOLDED_BAR_RANK_CLASS, FOLDED_BAR_SEPARATOR_CLASS, FOLDED_BAR_TITLE_CLASS } from './foldedBarReveal'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import { MatchHeaderActions } from './MatchHeader.actions'
import { DominanceBadgeInline, RankedIcon } from './MatchHeader.badges'
import { MatchHeaderBackdrop } from './MatchHeader.backdrop'
import { ON_IMAGE_MUTED_CLASS, onImageIconButtonClass } from './MatchHeader.onImage'
import { RankCell } from './MatchHeader.perfRank'
import { formatDuration, hasHeaderPerformance, headerOutcomeColor, headerPerformanceColor } from './MatchHeader.utils'
import { showsLeadShare } from './matchLeadShare.logic'
import { FOLDED_BAR_HEIGHT_PX } from './useHeaderFolded'
import type { MatchNavigation } from './useMatchNavigation'

interface MatchFoldedBarProps {
  header: MatchViewHeaderData
  rank: MatchViewRank
  matchId: string
  playerSlug: string
  matchTitle: string
  locale: MatchViewLocale
  nav: MatchNavigation | null
  /** `useHeaderFolded` : la carte d'en-tête est sortie de l'écran. */
  visible: boolean
}

function Separator() {
  return <span aria-hidden="true" className={`${FOLDED_BAR_SEPARATOR_CLASS} h-8 w-px shrink-0 bg-on-scrim/15`} />
}

/** Précédent, compteur, suivant : les boutons de `useMatchNavigation`, sans second écouteur de clavier. */
function BarNavigation({ nav, locale }: { nav: MatchNavigation; locale: MatchViewLocale }) {
  const t = MATCH_VIEW_TEXT[locale]
  return (
    <div className="flex shrink-0 items-center gap-2">
      <button
        type="button"
        disabled={!nav.canPrevious}
        onClick={() => nav.step('previous')}
        title={`${t.prevMatch} (←)`}
        aria-label={t.prevMatch}
        className={onImageIconButtonClass('sm')}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M15 18l-6-6 6-6" />
        </svg>
      </button>
      <span aria-hidden="true" className="text-sm font-semibold tabular-nums">{nav.shortCounter}</span>
      <button
        type="button"
        disabled={!nav.canNext}
        onClick={() => nav.step('next')}
        title={`${t.nextMatch} (→)`}
        aria-label={t.nextMatch}
        className={onImageIconButtonClass('sm')}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M9 18l6-6-6-6" />
        </svg>
      </button>
    </div>
  )
}

/** Titre et rappel « date · durée · playlist » (doublons de la carte : `aria-hidden` par le parent). */
function BarTitle({ header, matchTitle, locale }: { header: MatchViewHeaderData; matchTitle: string; locale: MatchViewLocale }) {
  const reminder = [
    matchStartText(header, locale),
    header.gameplay_duration_seconds != null ? formatDuration(header.gameplay_duration_seconds) : null,
    header.playlist_label,
  ]
    .filter(Boolean)
    .join(' · ')
  return (
    <div data-testid="match-folded-bar-title" className={`${FOLDED_BAR_TITLE_CLASS} min-w-0 flex-col leading-tight`}>
      <span className="flex items-center gap-1.5 truncate text-base font-bold">
        {header.is_ranked && <RankedIcon className="h-4 w-4 shrink-0" />}
        <span className="truncate">{matchTitle}</span>
      </span>
      {reminder && <span className={`truncate text-2xs ${ON_IMAGE_MUTED_CLASS}`}>{reminder}</span>}
    </div>
  )
}

/** Résultat, score et badges, puis points aside des modes à manches. */
function BarResult({ header, locale }: { header: MatchViewHeaderData; locale: MatchViewLocale }) {
  const t = MATCH_VIEW_TEXT[locale]
  const outcomeLabel = useOutcomeLabel(header.outcome ?? '')
  const pointsAside =
    header.score_kind === 'rounds' && header.score_points_label ? t.scorePointsAside(header.score_points_label) : null
  return (
    <div className="flex flex-col gap-0.5 leading-tight">
      <div className="flex items-center gap-1.5">
        <span className="whitespace-nowrap text-sm font-bold tabular-nums" style={{ color: headerOutcomeColor(header) }}>
          {outcomeLabel}
          {header.score_label ? ` ${header.score_label}` : ''}
        </span>
        {header.dominance_badge && (
          <DominanceBadgeInline
            labelKey={header.dominance_badge.label_key}
            flag={header.dominance_badge.flag}
            locale={locale}
          />
        )}
        {header.is_overtime && (
          <NarrativeBadge
            label={overtimeLabel(locale)}
            title={overtimeTooltip(locale, header.overtime_seconds)}
            colorVar={tokenVar(OVERTIME_COLOR_TOKEN)}
            size="sm"
          />
        )}
      </div>
      {pointsAside && <span className={`text-2xs tabular-nums ${ON_IMAGE_MUTED_CLASS}`}>{pointsAside}</span>}
    </div>
  )
}

/** Mainmise et retournements, en texte : l'aide du bloc de la carte, focalisable, n'a pas sa place dans un groupe masqué. */
function BarLeadShare({ header, locale }: { header: MatchViewHeaderData; locale: MatchViewLocale }) {
  const text = LEAD_SHARE_TEXT[locale]
  const changes = formatLeadChanges(header.lead_changes, text, locale)
  return (
    <div className="flex flex-col leading-tight">
      <span className="text-sm font-bold tabular-nums">{formatLeadShare(header.lead_share)}</span>
      <span className={`text-2xs ${ON_IMAGE_MUTED_CLASS}`}>
        {text.name}
        {changes && <span className={FOLDED_BAR_DETAIL_CLASS}> · {changes}</span>}
      </span>
    </div>
  )
}

export function MatchFoldedBar({ header, rank, matchId, playerSlug, matchTitle, locale, nav, visible }: MatchFoldedBarProps) {
  const t = MATCH_VIEW_TEXT[locale]
  const leadShare = {
    leadShare: header.lead_share,
    leadChanges: header.lead_changes,
    replayAvailable: header.replay_available === true,
  }

  return (
    // Ancrage collant de hauteur nulle : la barre se pose en absolu dedans, elle ne pousse rien.
    <div className="sticky top-0 z-30 h-0">
      <div
        role="region"
        aria-label={matchViewManifest['match_view.header.folded_bar_aria'][locale]}
        inert={!visible}
        data-testid="match-folded-bar"
        data-visible={visible ? 'true' : 'false'}
        className={`absolute inset-x-0 top-0 transition-[transform,opacity,visibility] duration-200 motion-reduce:transition-none ${
          visible ? '' : 'invisible -translate-y-full opacity-0'
        }`}
      >
        <MatchHeaderBackdrop
          heroUrl={header.map_hero_url}
          thumbUrl={header.map_image_url}
          className="border-b border-border shadow-md"
          style={{ height: FOLDED_BAR_HEIGHT_PX }}
        >
          <div className="flex h-full items-center gap-4 px-6">
            {nav && <BarNavigation nav={nav} locale={locale} />}
            <div data-testid="match-folded-bar-summary" aria-hidden="true" className="flex min-w-0 flex-1 items-center gap-4 overflow-hidden">
              <Separator />
              <BarTitle header={header} matchTitle={matchTitle} locale={locale} />
              <div className="flex shrink-0 items-center gap-4">
                <Separator />
                <BarResult header={header} locale={locale} />
                {hasHeaderPerformance(header) && (
                  <div className="flex flex-col leading-tight">
                    <span className={`text-2xs ${ON_IMAGE_MUTED_CLASS}`}>{t.performance}</span>
                    <span className="text-base font-black tabular-nums" style={{ color: headerPerformanceColor(header) }}>
                      {header.performance_display}
                    </span>
                  </div>
                )}
                {showsLeadShare(leadShare) && <BarLeadShare header={header} locale={locale} />}
              </div>
              {rank.rating_type !== 'none' && (
                <div data-testid="match-folded-bar-rank" className={`${FOLDED_BAR_RANK_CLASS} shrink-0`}>
                  <RankCell rank={rank} locale={locale} compact />
                </div>
              )}
            </div>
            <div data-testid="match-folded-bar-actions" className="shrink-0">
              <MatchHeaderActions header={header} matchId={matchId} playerSlug={playerSlug} locale={locale} size="sm" />
            </div>
          </div>
        </MatchHeaderBackdrop>
      </div>
    </div>
  )
}
