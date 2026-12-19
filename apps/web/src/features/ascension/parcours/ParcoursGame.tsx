/**
 * ParcoursGame — « Défis du jeu » : les défis officiels de Halo terminés par semaine sur douze semaines
 * (barres), avec l'XP gagnée en courbe sur l'axe secondaire de droite ; le total d'XP et de défis en tête.
 * Le bloc porte l'ancre ciblée par une notification de défi du jeu.
 */
import { forwardRef } from 'react'
import { WeeklyBarsChart } from '@/components/charts/WeeklyBarsChart'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourneyGameWeek } from '../types'
import { buildGameModel, shortDate } from './parcours_logic'
import { formatValue } from '../format'
import { Figure } from '../Figure'
import { useParcoursI18n } from './useParcoursI18n'

interface ParcoursGameProps {
  weeks: readonly AscensionJourneyGameWeek[]
  /** Vrai quand l'adresse vise ce bloc : il est mis en évidence. */
  targeted: boolean
}

export const ParcoursGame = forwardRef<HTMLDivElement, ParcoursGameProps>(function ParcoursGame({ weeks, targeted }, ref) {
  const { t, intlTag } = useParcoursI18n()
  const model = buildGameModel(weeks, intlTag)
  const empty = model.totalCompleted === 0 && model.totalXp === 0
  const tooltips = weeks.map((w) => [
    t('ascension_parcours.game.week_tip', { week: shortDate(w.week, intlTag) }),
    t('ascension_parcours.game.completed_tip', { n: w.completed }),
    t('ascension_parcours.game.xp_tip', { xp: formatValue(w.xp, intlTag) }),
  ])
  const completedName = t('ascension_parcours.game.legend_completed')
  const xpName = t('ascension_parcours.game.legend_xp')
  return (
    <div
      ref={ref}
      data-testid="parcours-game"
      data-targeted={targeted ? 'true' : undefined}
      className={targeted ? 'rounded-lg ring-2 ring-primary ring-offset-2 ring-offset-background' : undefined}
    >
      <ChartCard
        title={t('ascension_parcours.game.title')}
        info={t('ascension_parcours.game.info')}
        legend={
          empty
            ? undefined
            : [
                { key: 'completed', label: completedName, color: tokenCssVar('chart-series-1') },
                { key: 'xp', label: xpName, color: tokenCssVar('chart-series-2') },
              ]
        }
      >
        {empty ? (
          <EmptyStateNotice
            title={t('ascension_parcours.game.empty_title')}
            description={t('ascension_parcours.game.empty_description')}
          />
        ) : (
          <>
            <div className="mb-3 grid grid-cols-2 gap-3">
              <Figure testId="game-total-xp" label={t('ascension_parcours.game.total_xp')} value={formatValue(model.totalXp, intlTag)} />
              <Figure testId="game-total-completed" label={t('ascension_parcours.game.total_challenges')} value={formatValue(model.totalCompleted, intlTag)} />
            </div>
            <WeeklyBarsChart
              categories={model.categories}
              tooltips={tooltips}
              bars={[{ key: 'completed', name: completedName, token: 'chart-series-1', values: model.completed }]}
              line={{ key: 'xp', name: xpName, token: 'chart-series-2', values: model.xp }}
            />
          </>
        )}
      </ChartCard>
    </div>
  )
})
