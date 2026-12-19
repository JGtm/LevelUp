/**
 * AdminCoachPage — l'onglet Coach : le suivi des propositions du coach sur une période (30 jours, 90 jours par défaut,
 * 12 mois), portée par l'adresse. Entonnoir, règle d'atteignabilité, puis découpage par mesure du profil.
 */
import { useNavigate, useSearch } from '@tanstack/react-router'

import { Notice } from '@/components/ui/notice'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { Segmented, type SegmentedOption } from '@/components/ui/segmented'
import { CoachFunnelCard } from './CoachFunnelCard'
import { CoachMeasuresCard } from './CoachMeasuresCard'
import { CoachReachCard } from './CoachReachCard'
import {
  COACH_PERIODS,
  COACH_PERIOD_LABEL_KEY,
  isCoachEmpty,
  measuresOf,
  resolveCoachPeriod,
  type CoachPeriod,
} from './coach_logic'
import { useCoachTracking } from './queries'
import { useCoachText } from './useCoachText'

const ROUTE = '/admin/coach' as const

export function AdminCoachPage() {
  const { t } = useCoachText()
  const search = useSearch({ from: ROUTE })
  const navigate = useNavigate({ from: ROUTE })
  const period = resolveCoachPeriod(search.period)
  const { data, isLoading, isError } = useCoachTracking(period)

  const options: SegmentedOption<CoachPeriod>[] = COACH_PERIODS.map((p) => ({
    value: p,
    label: t(COACH_PERIOD_LABEL_KEY[p]),
  }))
  const picker = (
    <div className="flex justify-end">
      <Segmented
        options={options}
        value={period}
        onChange={(next) => void navigate({ search: { period: next }, replace: true })}
        ariaLabel={t('admin.coach.period.label')}
      />
    </div>
  )

  let body
  if (isError) {
    body = (
      <Notice tone="error" title={t('admin.coach.state.error_title')}>
        {t('admin.coach.state.error_description')}
      </Notice>
    )
  } else if (isLoading || !data) {
    body = <p className="text-sm text-muted-foreground">{t('admin.coach.state.loading')}</p>
  } else if (isCoachEmpty(data)) {
    body = <EmptyStateNotice title={t('admin.coach.empty_title')} description={t('admin.coach.empty_description')} />
  } else {
    body = (
      <>
        <div className="grid gap-4 @grille-md/page:grid-cols-2">
          <CoachFunnelCard funnel={data.funnel} />
          <CoachReachCard reach={data.reach_filter} />
        </div>
        <CoachMeasuresCard measures={measuresOf(data)} />
      </>
    )
  }

  return (
    <div className="space-y-4" data-testid="admin-coach">
      {picker}
      {body}
    </div>
  )
}
