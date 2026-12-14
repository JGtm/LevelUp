/**
 * ParcoursRecords — « Records » : pour chaque mesure, le meilleur match des 90 derniers jours (barre) face
 * au record de carrière (repère), sur une échelle propre à la ligne.
 */
import { ReferenceBars } from '@/components/charts/ReferenceBars'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourneyRecord } from '../types'
import { buildRecordRows } from './parcours_logic'
import { formatValue } from '../format'
import { useParcoursI18n } from './useParcoursI18n'

export function ParcoursRecords({ records }: { records: readonly AscensionJourneyRecord[] }) {
  const { t, intlTag } = useParcoursI18n()
  const rows = buildRecordRows(records)
  const none = t('ascension_parcours.records.none')
  const text = (v: number | null) => (v == null ? none : formatValue(v, intlTag))
  return (
    <ChartCard
      testId="parcours-records"
      title={t('ascension_parcours.records.title')}
      info={t('ascension_parcours.records.info')}
      legend={
        rows.length === 0
          ? undefined
          : [
              { key: 'recent', label: t('ascension_parcours.records.legend_recent'), color: tokenCssVar('chart-series-1') },
              { key: 'career', label: t('ascension_parcours.records.legend_career'), color: tokenCssVar('chart-series-2') },
            ]
      }
    >
      {rows.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_parcours.records.empty_title')}
          description={t('ascension_parcours.records.empty_description')}
        />
      ) : (
        <ul className="space-y-3">
          {rows.map((r) => (
            <li key={r.key} data-testid={`record-${r.key}`}>
              <ReferenceBars
                ariaLabel={r.label}
                max={r.scale}
                rows={[
                  {
                    key: r.key,
                    label: r.label,
                    value: r.recent ?? 0,
                    reference: r.career,
                    valueText: `${text(r.recent)} / ${text(r.career)}`,
                    tooltip: t('ascension_parcours.records.tip', { label: r.label, recent: text(r.recent), career: text(r.career) }),
                  },
                ]}
              />
            </li>
          ))}
        </ul>
      )}
    </ChartCard>
  )
}
