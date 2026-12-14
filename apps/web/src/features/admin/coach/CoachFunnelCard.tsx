/**
 * CoachFunnelCard — « Devenir des propositions » : des barres horizontales sur une échelle commune. Le parcours
 * (proposées, acceptées, réussies) d'abord, puis, à part, les sorties sans suite. Seuls les états que le serveur sert
 * sont montrés.
 */
import { ReferenceBars, type ReferenceBarData } from '@/components/charts/ReferenceBars'
import { tokenCssVar } from '@/lib/accessibility'
import type { CoachFunnel } from '@/lib/api/types'
import { ChartCard } from '@/components/ui/chart-card'
import { FUNNEL_MAIN, FUNNEL_REST, funnelScaleMax, type FunnelRowSpec } from './coach_logic'
import { useCoachText, type CoachT } from './useCoachText'

function toRows(specs: readonly FunnelRowSpec[], funnel: CoachFunnel, t: CoachT, format: (n: number) => string): ReferenceBarData[] {
  return specs.map((spec) => {
    const label = t(spec.labelKey)
    const count = funnel[spec.state]
    return {
      key: spec.state,
      label,
      value: count,
      valueText: format(count),
      tooltip: t('admin.coach.funnel.tip', { label, count }),
    }
  })
}

export function CoachFunnelCard({ funnel }: { funnel: CoachFunnel }) {
  const { t, intlTag } = useCoachText()
  const format = (n: number) => n.toLocaleString(intlTag)
  const max = funnelScaleMax(funnel)
  const aria = t('admin.coach.funnel.aria')
  return (
    <ChartCard
      testId="coach-funnel"
      title={t('admin.coach.funnel.title')}
      info={t('admin.coach.funnel.info')}
      legend={[
        { key: 'main', label: t('admin.coach.funnel.legend_main'), color: tokenCssVar('chart-series-1') },
        { key: 'rest', label: t('admin.coach.funnel.legend_rest'), color: tokenCssVar('zone-neutral') },
      ]}
    >
      <div className="space-y-4">
        <ReferenceBars rows={toRows(FUNNEL_MAIN, funnel, t, format)} max={max} ariaLabel={aria} />
        <div className="border-t border-border pt-4">
          <ReferenceBars
            rows={toRows(FUNNEL_REST, funnel, t, format)}
            max={max}
            ariaLabel={t('admin.coach.funnel.legend_rest')}
            barToken="zone-neutral"
          />
        </div>
      </div>
    </ChartCard>
  )
}
