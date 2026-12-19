/**
 * ParcoursMilestones — « Prochains jalons » : les jalons non obtenus les plus proches, chacun avec sa
 * valeur actuelle sur son seuil.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ProgressBar } from '@/components/ui/progress-bar'
import { tokenCssVar } from '@/lib/accessibility'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourneyMilestone } from '../types'
import { buildMilestoneRows } from './parcours_logic'
import { formatValue } from '../format'
import { useParcoursI18n } from './useParcoursI18n'

export function ParcoursMilestones({ milestones }: { milestones: readonly AscensionJourneyMilestone[] }) {
  const { t, intlTag } = useParcoursI18n()
  const rows = buildMilestoneRows(milestones)
  return (
    <ChartCard testId="parcours-milestones" title={t('ascension_parcours.milestones.title')} info={t('ascension_parcours.milestones.info')}>
      {rows.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_parcours.milestones.empty_title')}
          description={t('ascension_parcours.milestones.empty_description')}
        />
      ) : (
        <ul className="-m-3">
          {rows.map((r) => (
            <li
              key={r.key}
              data-testid={`milestone-${r.key}`}
              className="grid gap-x-4 gap-y-1 border-t border-border px-3 py-2 first:border-t-0 @grille-md/page:grid-cols-[minmax(0,1.4fr)_minmax(8rem,1fr)] @grille-md/page:items-center"
            >
              <p className="truncate text-sm text-foreground">{r.label}</p>
              <div>
                <ProgressBar
                  label={r.label}
                  value={r.ratio * 100}
                  className="h-2 w-full"
                  fillColor={tokenCssVar('chart-series-1')}
                />
                <p className="mt-1 text-xs tabular-nums text-muted-foreground">
                  {t('ascension_parcours.milestones.progress', {
                    value: formatValue(r.value, intlTag),
                    threshold: formatValue(r.threshold, intlTag),
                  })}
                </p>
              </div>
            </li>
          ))}
        </ul>
      )}
    </ChartCard>
  )
}
