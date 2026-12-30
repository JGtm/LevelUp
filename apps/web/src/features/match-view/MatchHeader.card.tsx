/**
 * MatchHeaderCard — la carte d'en-tête de la fiche du match : l'image de la carte en fond (sous voile sombre,
 * `MatchHeader.backdrop.tsx`), le titre, la date, la durée, la playlist et les boutons, puis la ligne de chiffres
 * (`MatchHeader.stats.tsx`).
 *
 * Découpé de l'ancienne carte à vignette séparée (audit #6 god-file split, puis refonte 2026-11-29). Les boutons
 * portent leur propre état (`MatchHeader.actions.tsx`) : la barre repliée (`MatchHeader.foldedBar.tsx`) en monte
 * une seconde série.
 */
import type { RefObject } from 'react'
import { Badge } from '@/components/ui/badge'
import type { MatchViewHeader as MatchViewHeaderData, MatchViewRank } from '@/lib/api/types'
import { matchStartText } from '@/lib/formatters/matchStart'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import { MatchHeaderActions } from './MatchHeader.actions'
import { RankedIcon } from './MatchHeader.badges'
import { MatchHeaderBackdrop } from './MatchHeader.backdrop'
import { ON_IMAGE_MUTED_CLASS } from './MatchHeader.onImage'
import { MatchHeaderStats } from './MatchHeader.stats'
import { formatDuration } from './MatchHeader.utils'

interface MatchHeaderCardProps {
  header: MatchViewHeaderData
  rank: MatchViewRank
  matchId: string
  playerSlug: string
  matchTitle: string
  locale: MatchViewLocale
  /** Pour `useHeaderFolded` : la barre repliée apparaît quand cette carte sort de l'écran. */
  cardRef?: RefObject<HTMLDivElement | null>
}

export function MatchHeaderCard({ header, rank, matchId, playerSlug, matchTitle, locale, cardRef }: MatchHeaderCardProps) {
  const t = MATCH_VIEW_TEXT[locale]
  const startText = matchStartText(header, locale)
  const hasMeta = Boolean(startText || header.playlist_label || header.gameplay_duration_seconds)

  return (
    <div className="px-6 pb-3">
      <MatchHeaderBackdrop
        containerRef={cardRef}
        heroUrl={header.map_hero_url}
        thumbUrl={header.map_image_url}
        className="rounded-lg border border-border shadow-sm"
      >
        <div className="flex items-start justify-between gap-4 px-6 pb-4 pt-5">
          <div className="min-w-0">
            <h1 className="flex items-center gap-2 text-2xl font-extrabold tracking-tight sm:text-3xl">
              {header.is_ranked && <RankedIcon className="h-5 w-5 shrink-0 sm:h-6 sm:w-6" />}
              {matchTitle}
            </h1>
            {hasMeta && (
              <div className={`mt-2 flex flex-wrap items-center gap-2 text-sm ${ON_IMAGE_MUTED_CLASS}`}>
                {startText && <p>{startText}</p>}
                {header.gameplay_duration_seconds != null && (
                  <>
                    <span className="select-none" aria-hidden="true">·</span>
                    <span
                      className="tabular-nums"
                      aria-label={`${t.duration} : ${formatDuration(header.gameplay_duration_seconds)}`}
                    >
                      {formatDuration(header.gameplay_duration_seconds)}
                    </span>
                  </>
                )}
                {header.playlist_label && <Badge variant="onScrim">{header.playlist_label}</Badge>}
              </div>
            )}
          </div>
          <MatchHeaderActions header={header} matchId={matchId} playerSlug={playerSlug} locale={locale} size="md" />
        </div>

        <MatchHeaderStats header={header} rank={rank} locale={locale} />
      </MatchHeaderBackdrop>
    </div>
  )
}
