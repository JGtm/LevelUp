/**
 * CoachReachCard — « Règle d'atteignabilité » : le nombre de candidates, la part proposée et la barre empilée
 * proposées / trop faciles / trop dures.
 */
import { StackedTrack } from '@/components/charts/StackedTrack'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import type { CoachReachFilter } from '@/lib/api/types'
import type { AdminManifestKey } from '@/lib/i18n/generated/admin'
import { ChartCard } from '@/components/ui/chart-card'
import { keptShare, reachShares, type ReachKey } from './coach_logic'
import { useCoachText } from './useCoachText'

const SEGMENT: Record<ReachKey, { labelKey: AdminManifestKey; token: SemanticToken }> = {
  kept: { labelKey: 'admin.coach.reach.kept', token: 'chart-series-1' },
  too_easy: { labelKey: 'admin.coach.reach.too_easy', token: 'warning' },
  too_hard: { labelKey: 'admin.coach.reach.too_hard', token: 'destructive' },
}

export function CoachReachCard({ reach }: { reach: CoachReachFilter }) {
  const { t, percent, intlTag } = useCoachText()
  const share = keptShare(reach)
  const legend = (Object.keys(SEGMENT) as ReachKey[]).map((key) => ({
    key,
    label: t(SEGMENT[key].labelKey),
    color: tokenCssVar(SEGMENT[key].token),
  }))
  return (
    <ChartCard
      testId="coach-reach"
      title={t('admin.coach.reach.title')}
      info={t('admin.coach.reach.info')}
      legend={share == null ? undefined : legend}
    >
      {share == null ? (
        <EmptyStateNotice
          title={t('admin.coach.empty_title')}
          description={t('admin.coach.empty_description')}
          size="compact"
        />
      ) : (
        <div className="space-y-3">
          <dl className="flex gap-8">
            <div>
              <dt className="text-xs text-muted-foreground">{t('admin.coach.reach.candidates')}</dt>
              <dd className="text-xl font-medium tabular-nums text-foreground" data-testid="coach-reach-candidates">
                {reach.candidates.toLocaleString(intlTag)}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">{t('admin.coach.reach.kept_share')}</dt>
              <dd className="text-xl font-medium tabular-nums text-foreground" data-testid="coach-reach-share">
                {percent(share)}
              </dd>
            </div>
          </dl>
          <StackedTrack
            testId="coach-reach-track"
            ariaLabel={t('admin.coach.reach.aria')}
            segments={reachShares(reach).map((s) => {
              const label = t(SEGMENT[s.key].labelKey)
              const tip = t('admin.coach.reach.tip', { label, count: s.count, total: reach.candidates })
              return {
                key: s.key,
                widthPct: s.widthPct,
                color: tokenCssVar(SEGMENT[s.key].token),
                label: s.count.toLocaleString(intlTag),
                tooltip: tip,
                ariaLabel: tip,
              }
            })}
          />
        </div>
      )}
    </ChartCard>
  )
}
