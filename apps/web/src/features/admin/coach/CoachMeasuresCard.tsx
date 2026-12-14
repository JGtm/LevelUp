/**
 * CoachMeasuresCard — « Par mesure du profil » : un tableau pleine largeur triable par colonne (TanStack Table via
 * `useColumnSort`) ; la réussite des acceptées se lit en barre, « aucune acceptée » quand le compte est nul.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ProgressBar } from '@/components/ui/progress-bar'
import { SortableTh } from '@/components/ui/sortable-th'
import { tokenCssVar } from '@/lib/accessibility'
import type { CoachMeasureStat } from '@/lib/api/types'
import { useColumnSort } from '@/lib/table/useColumnSort'
import { ChartCard } from '@/components/ui/chart-card'
import { MEASURE_SORT_COLUMNS, successRate, type MeasureSortKey } from './coach_logic'
import { useCoachText } from './useCoachText'

const NUM = 'px-3 py-2 font-medium text-right'

export function CoachMeasuresCard({ measures }: { measures: CoachMeasureStat[] }) {
  const { t, percent, intlTag } = useCoachText()
  const sort = useColumnSort<CoachMeasureStat, MeasureSortKey>(measures, MEASURE_SORT_COLUMNS, { initial: { key: 'proposed', dir: 'desc' } })
  const n = (v: number) => v.toLocaleString(intlTag)
  return (
    <ChartCard testId="coach-measures" title={t('admin.coach.measures.title')} info={t('admin.coach.measures.info')}>
      {measures.length === 0 ? (
        <EmptyStateNotice
          title={t('admin.coach.measures.empty_title')}
          description={t('admin.coach.measures.empty_description')}
          size="compact"
        />
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-xs uppercase tracking-wide text-muted-foreground">
                <SortableTh label={t('admin.coach.measures.col_measure')} {...sort.header('label')} className="px-3 py-2 font-medium" />
                <SortableTh label={t('admin.coach.measures.col_proposed')} {...sort.header('proposed')} className={NUM} />
                <SortableTh label={t('admin.coach.measures.col_accepted')} {...sort.header('accepted')} className={NUM} />
                <SortableTh label={t('admin.coach.measures.col_ignored')} {...sort.header('ignored')} className={NUM} />
                <SortableTh label={t('admin.coach.measures.col_succeeded')} {...sort.header('succeeded')} className={NUM} />
                <SortableTh label={t('admin.coach.measures.col_rate')} {...sort.header('rate')} className="w-64 px-3 py-2 font-medium" />
              </tr>
            </thead>
            <tbody>
              {sort.rows.map((m) => {
                const rate = successRate(m)
                const tip = t('admin.coach.measures.rate_tip', { succeeded: m.succeeded, accepted: m.accepted })
                return (
                  <tr key={m.key} className="border-b last:border-b-0 hover:bg-muted/30" data-testid={`coach-measure-${m.key}`}>
                    <td className="px-3 py-2 text-foreground">{m.label}</td>
                    <td className="px-3 py-2 text-right tabular-nums">{n(m.proposed)}</td>
                    <td className="px-3 py-2 text-right tabular-nums">{n(m.accepted)}</td>
                    <td className="px-3 py-2 text-right tabular-nums">{n(m.ignored)}</td>
                    <td className="px-3 py-2 text-right tabular-nums">{n(m.succeeded)}</td>
                    <td className="px-3 py-2">
                      {rate == null ? (
                        <span className="text-xs text-muted-foreground">{t('admin.coach.measures.none_accepted')}</span>
                      ) : (
                        <ProgressBar
                          label={tip}
                          value={rate * 100}
                          valueText={percent(rate)}
                          title={tip}
                          className="h-3 w-full rounded-sm"
                          fillColor={tokenCssVar('success')}
                        />
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </ChartCard>
  )
}
