/**
 * ProfilSession — « Niveau au fil d'une session » : la FDA moyenne du match selon son rang dans la
 * session. Sans courbe servie, pas de bloc ; courbe servie mais vide, un bloc en pointillé.
 */
import { useMemo } from 'react'
import { BarGroupedChart } from '@/components/charts/BarGroupedChart'
import { tokenCssVar } from '@/lib/accessibility'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import type { AscensionSessionPoint } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildSessionSeries } from './profil_logic'
import { useProfilI18n } from './useProfilI18n'

const CHART_HEIGHT = 220

export function ProfilSession({ curve }: { curve: AscensionSessionPoint[] | null }) {
  const { t } = useProfilI18n()
  const label = t('ascension_profil.session.series')
  const series = useMemo(() => buildSessionSeries(curve, label), [curve, label])
  const colors = useMemo(() => ({ [label]: 'chart-series-1' as const }), [label])
  if (curve == null) return null
  const empty = series.length === 0
  return (
    <ChartCard
      testId="profil-session"
      title={t('ascension_profil.session.title')}
      info={t('ascension_profil.session.info')}
      legend={empty ? undefined : [{ key: 'fda', label: t('ascension_profil.session.legend'), color: tokenCssVar('chart-series-1') }]}
    >
      {empty ? (
        <EmptyStateNotice
          title={t('ascension_profil.session.empty_title')}
          description={t('ascension_profil.session.empty')}
          size="compact"
        />
      ) : (
        <BarGroupedChart series={series} frameless showValues height={CHART_HEIGHT} componentColors={colors} />
      )}
    </ChartCard>
  )
}
