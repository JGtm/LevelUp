/**
 * ParcoursRating — « Note et événements sur 12 mois » : la note LUSR en courbe, avec en repères les
 * records, les arcs terminés et les paliers gagnés. Le survol d'un repère donne l'événement.
 */
import { LineMarksChart } from '@/components/charts/LineMarksChart'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import { ChartCard } from '@/components/ui/chart-card'
import { formatValue } from '../format'
import type { AscensionJourney } from '../types'
import { buildRatingModel, kindLabelKey, markLegendShape, RATING_MARK_TOKENS } from './parcours_logic'
import { useParcoursI18n } from './useParcoursI18n'

export function ParcoursRating({ journey }: { journey: AscensionJourney }) {
  const { t, intlTag } = useParcoursI18n()
  const model = buildRatingModel(journey.rating_year ?? [], journey.rating_marks ?? [], intlTag, (date, value) =>
    t('ascension_parcours.rating.tooltip_value', { date, value: formatValue(value, intlTag) }),
  )
  const legend =
    model.points.length === 0
      ? undefined
      : [
          { key: 'line', label: t('ascension_parcours.rating.legend_line'), color: tokenCssVar('chart-series-1') },
          ...model.markKinds.map((k) => ({
            key: k,
            label: t(kindLabelKey(k)),
            color: tokenCssVar(RATING_MARK_TOKENS[k] ?? 'chart-series-1'),
            shape: markLegendShape(k),
          })),
        ]
  return (
    <ChartCard
      testId="parcours-rating"
      title={t('ascension_parcours.rating.title')}
      info={t('ascension_parcours.rating.info')}
      legend={legend}
    >
      {model.points.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_parcours.rating.empty_title')}
          description={t('ascension_parcours.rating.empty_description')}
        />
      ) : (
        <LineMarksChart points={model.points} marks={model.marks} token="chart-series-1" labelEvery={Math.ceil(model.points.length / 12)} height={240} />
      )}
    </ChartCard>
  )
}
