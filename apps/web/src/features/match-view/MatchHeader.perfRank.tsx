/**
 * MatchHeader — RankCell : le rang du joueur à l'issue du match (icône, palier, valeur, écart) et sa barre de
 * progression composite dans le sous-palier.
 *
 * Découpé depuis MatchHeader.card.tsx (audit #6 god-file split). Le calcul de la barre est `rankProgress`
 * (`MatchHeader.rankProgress.ts`) ; `RankCell` la pose sur le bandeau d'en-tête, en grand dans la carte, en `compact` dans la barre repliée.
 */
import { tokenCssVar } from '@/lib/accessibility'
import { skillDeltaScale } from '@/lib/accessibility/scales'
import { localizeTierLabel } from '@/lib/skillTiers'
import { formatRankDelta } from '@/lib/formatters'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import type { MatchViewRank } from '@/lib/api/types'
import { nextTierLabel, displayTierLabel } from './MatchHeader.utils'
import { rankProgress } from './MatchHeader.rankProgress'
import { ON_IMAGE_MUTED_CLASS } from './MatchHeader.onImage'
import { FOLDED_BAR_DETAIL_CLASS, FOLDED_BAR_GAUGE_CLASS } from './foldedBarReveal'

interface RankCellProps {
  rank: MatchViewRank
  locale: MatchViewLocale
  /** Barre repliée : icône réduite, sans le mot « Rang », barre courte sans les libellés des bornes ; icône et valeur seules quand la place manque. */
  compact?: boolean
}

export function RankCell({ rank, locale, compact = false }: RankCellProps) {
  const t = MATCH_VIEW_TEXT[locale]
  // « Placement » (sentinelle back) → libellé localisé « En placement », aligné
  // sur les cards d'accueil.
  const tierLabel = displayTierLabel(localizeTierLabel(rank.tier_label, locale), t.rankPlacement)
  const deltaColor = rank.delta_value != null ? tokenCssVar(skillDeltaScale(rank.delta_value)) : 'inherit'
  const progress = rankProgress(rank)

  return (
    <div className="flex min-w-0 flex-1 items-center gap-3">
      {rank.icon_url && (
        <img
          src={rank.icon_url}
          alt={tierLabel ?? rank.rating_type}
          className={`${compact ? 'h-8 w-8' : 'h-11 w-11'} shrink-0 object-contain`}
          loading="lazy"
        />
      )}
      <div className="flex shrink-0 flex-col gap-0.5">
        {!compact && (
          <span className={`text-2xs font-semibold uppercase tracking-wider ${ON_IMAGE_MUTED_CLASS}`}>{t.rank}</span>
        )}
        {tierLabel && (
          <span className={`${compact ? `${FOLDED_BAR_DETAIL_CLASS} text-sm` : 'text-base'} font-bold leading-none`}>{tierLabel}</span>
        )}
        <div className="flex items-center gap-2 text-xs">
          {rank.numeric_value != null && (
            <span className={`tabular-nums ${ON_IMAGE_MUTED_CLASS}`}>
              {rank.rating_type} {rank.numeric_value.toFixed(0)}
            </span>
          )}
          {rank.delta_value != null && (
            <span className={`font-bold tabular-nums ${compact ? FOLDED_BAR_DETAIL_CLASS : ''}`} style={{ color: deltaColor }}>
              {rank.delta_value > 0 ? '▲ ' : rank.delta_value < 0 ? '▼ ' : ''}
              {formatRankDelta(rank.delta_value, rank.rating_type, locale)}
            </span>
          )}
        </div>
      </div>

      {progress && (
        // Conteneur relatif — les libellés sont en absolute top-full pour
        // ne pas gonfler la hauteur et décentrer la barre.
        <div
          data-testid={compact ? 'match-folded-bar-rank-gauge' : undefined}
          className={`relative items-center ${compact ? `${FOLDED_BAR_GAUGE_CLASS} w-12 shrink-0` : 'flex min-w-[80px] flex-1'}`}
        >
          <div className="relative h-1.5 w-full overflow-hidden rounded-full bg-on-scrim/15">
            {/* Portion stable (position avant le match) */}
            <div
              data-testid="rank-progress-base"
              className="absolute inset-y-0 left-0"
              style={{
                width: `${progress.baseFillPct.toFixed(1)}%`,
                backgroundColor: tokenCssVar('divergent-neutral'),
              }}
            />
            {/* Segment delta (gain ou perte ce match) */}
            {progress.deltaWidthPct > 0.1 && (
              <div
                data-testid="rank-progress-delta"
                className="absolute inset-y-0"
                style={{
                  left: `${progress.deltaStartPct.toFixed(1)}%`,
                  width: `${progress.deltaWidthPct.toFixed(1)}%`,
                  backgroundColor: progress.deltaColor,
                }}
              />
            )}
          </div>
          {!compact && (
            <div className={`absolute inset-x-0 top-full mt-1 flex justify-between text-2xs tabular-nums ${ON_IMAGE_MUTED_CLASS}`}>
              <span>{tierLabel ?? ''}</span>
              <span>{localizeTierLabel(nextTierLabel(rank.tier_label), locale)}</span>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
