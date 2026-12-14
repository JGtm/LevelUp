/**
 * ParcoursPrestige — les deux cartes du prestige : « Prestige » (niveau, points, prochain seuil, bonus de
 * série, points gagnés par semaine et par source sur douze semaines) et « Prestige des amis » (total de
 * chaque ami suivi, comparé au joueur). Module désactivé : un bloc vide en pointillé.
 */
import { ReferenceBars } from '@/components/charts/ReferenceBars'
import { WeeklyBarsChart } from '@/components/charts/WeeklyBarsChart'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ProgressBar } from '@/components/ui/progress-bar'
import { tokenCssVar } from '@/lib/accessibility'
import { useAppShellStore } from '@/stores/appShellStore'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourneyPrestige } from '../types'
import { buildFriendRows, buildFriendScale, buildWeeklyPrestige, prestigeRatio, shortDate } from './parcours_logic'
import { formatValue } from '../format'
import { Figure } from '../Figure'
import { useParcoursI18n } from './useParcoursI18n'

export function ParcoursPrestige({ prestige }: { prestige: AscensionJourneyPrestige | undefined }) {
  const { t, intlTag } = useParcoursI18n()
  if (!prestige) {
    return (
      <ChartCard
        testId="parcours-prestige"
        title={t('ascension_parcours.prestige.title')}
        info={t('ascension_parcours.prestige.info')}
      >
        <EmptyStateNotice
          title={t('ascension_parcours.prestige.disabled_title')}
          description={t('ascension_parcours.prestige.disabled_description')}
        />
      </ChartCard>
    )
  }
  const ratio = prestigeRatio(prestige)
  const weekly = buildWeeklyPrestige(prestige.weekly ?? [], intlTag, (key) => t(key))
  const hasPoints = weekly.bars.length > 0
  const tooltips = (prestige.weekly ?? []).map((w, i) => [
    t('ascension_parcours.prestige.weekly_total', { week: shortDate(w.week, intlTag), total: weekly.totals[i] }),
    ...weekly.bars.filter((b) => b.values[i] > 0).map((b) => `${b.name} : ${b.values[i]}`),
  ])
  const barTip =
    prestige.next_threshold == null
      ? ''
      : t('ascension_parcours.prestige.bar_tip', {
          points: formatValue(prestige.points, intlTag),
          threshold: formatValue(prestige.next_threshold, intlTag),
        })
  const nextText = prestige.next_threshold == null
    ? t('ascension_parcours.prestige.max')
    : t('ascension_parcours.prestige.next_at', { threshold: formatValue(prestige.next_threshold, intlTag) })
  return (
    <ChartCard
      testId="parcours-prestige"
      title={t('ascension_parcours.prestige.title')}
      info={t('ascension_parcours.prestige.info')}
      trailing={
        prestige.bonus > 1 ? (
          <span className="text-xs text-muted-foreground" data-testid="prestige-bonus">
            {t('ascension_parcours.prestige.bonus', { bonus: formatValue(prestige.bonus, intlTag) })}
          </span>
        ) : undefined
      }
      legend={weekly.bars.map((b) => ({ key: b.key, label: b.name, color: tokenCssVar(b.token) }))}
    >
      <div className="mb-3 grid grid-cols-3 gap-3">
        <Figure testId="prestige-level" label={t('ascension_parcours.prestige.level')} value={prestige.level_name} />
        <Figure testId="prestige-points" label={t('ascension_parcours.prestige.points')} value={formatValue(prestige.points, intlTag)} />
        <Figure testId="prestige-next" label={t('ascension_parcours.prestige.next')} value={nextText} />
      </div>
      {ratio != null && prestige.next_threshold != null && (
        <ProgressBar
          label={t('ascension_parcours.prestige.level')}
          value={ratio * 100}
          valueText={barTip}
          title={barTip}
          className="mb-3 h-2 w-full"
          fillColor={tokenCssVar('compare-b')}
        />
      )}
      {hasPoints ? (
        <WeeklyBarsChart categories={weekly.categories} tooltips={tooltips} bars={weekly.bars} stacked />
      ) : (
        <EmptyStateNotice
          title={t('ascension_parcours.prestige.weekly_empty_title')}
          description={t('ascension_parcours.prestige.weekly_empty_description')}
        />
      )}
    </ChartCard>
  )
}

export function ParcoursFriends({ prestige }: { prestige: AscensionJourneyPrestige | undefined }) {
  const { t, intlTag } = useParcoursI18n()
  const self = useAppShellStore((s) => s.currentPlayer)
  const rows = buildFriendRows(
    prestige?.friends ?? [],
    prestige && self ? { gamertag: self.gamertag, points: prestige.points } : null,
  )
  const friendCount = prestige?.friends?.length ?? 0
  const { max, thresholds } = buildFriendScale(rows, prestige?.levels ?? [])
  return (
    <ChartCard
      testId="parcours-friends"
      title={t('ascension_parcours.friends.title')}
      info={t('ascension_parcours.friends.info')}
      legend={
        friendCount > 0
          ? [
              { key: 'points', label: t('ascension_parcours.friends.legend'), color: tokenCssVar('chart-series-1') },
              ...(thresholds.length > 0
                ? [{ key: 'levels', label: t('ascension_parcours.friends.legend_levels'), color: tokenCssVar('zone-neutral') }]
                : []),
            ]
          : undefined
      }
    >
      {friendCount === 0 ? (
        <EmptyStateNotice
          title={t('ascension_parcours.friends.empty_title')}
          description={t('ascension_parcours.friends.empty_description')}
        />
      ) : (
        <ReferenceBars
          ariaLabel={t('ascension_parcours.friends.title')}
          max={max}
          thresholds={thresholds}
          rows={rows.map((r) => ({
            key: r.key,
            label: r.self ? `${r.gamertag} *` : r.gamertag,
            value: r.points,
            valueText: formatValue(r.points, intlTag),
            tooltip: t('ascension_parcours.friends.tip', { gamertag: r.gamertag, points: formatValue(r.points, intlTag) }),
          }))}
        />
      )}
    </ChartCard>
  )
}
