/**
 * ParcoursActivity — « Activité et séries » : le calendrier des jours joués sur treize semaines, puis les
 * séries sous le calendrier ; une série interrompue dit le jour de la rupture servi par le serveur.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { ActivityCalendarChart } from '../ActivityCalendarChart'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourney } from '../types'
import { buildStreakRows, calendarWindow, shortDate, type StreakRow } from './parcours_logic'
import { useParcoursI18n } from './useParcoursI18n'

const STATUS_TOKEN: Record<string, SemanticToken> = {
  active: 'success',
  paused: 'warning',
  broken: 'zone-neutral',
}

export function ParcoursActivity({ journey }: { journey: AscensionJourney }) {
  const { t, intlTag } = useParcoursI18n()
  const { since, until } = calendarWindow(new Date())
  const streaks = buildStreakRows(journey.streaks ?? [])
  const streakText = (s: StreakRow) => {
    if (s.status === 'broken') {
      return s.brokenOn
        ? t('ascension_parcours.activity.streak_broken', { date: shortDate(s.brokenOn, intlTag) })
        : t('ascension_parcours.activity.streak_broken_undated')
    }
    return t(s.status === 'paused' ? 'ascension_parcours.activity.streak_paused' : 'ascension_parcours.activity.streak_active')
  }
  return (
    <ChartCard testId="parcours-activity" title={t('ascension_parcours.activity.title')} info={t('ascension_parcours.activity.info')}>
      <ActivityCalendarChart bare since={since} until={until} days={journey.calendar ?? []} />
      {streaks.length === 0 ? (
        <p className="mt-3 text-xs text-muted-foreground">{t('ascension_parcours.activity.no_streak')}</p>
      ) : (
        <ul className="mt-3 space-y-1" data-testid="parcours-streaks">
          {streaks.map((s) => (
            <li key={s.key} data-testid={`streak-${s.key}`} className="flex items-center gap-2 text-xs">
              <span
                className="inline-block h-0.5 w-6"
                style={{ backgroundColor: tokenCssVar(STATUS_TOKEN[s.status] ?? 'zone-neutral') }}
                aria-hidden
              />
              <span className="text-foreground">
                {streakText(s)}
              </span>
              <span className="text-muted-foreground">
                {t('ascension_parcours.activity.streak_range', { from: shortDate(s.from, intlTag), to: shortDate(s.to, intlTag) })}
              </span>
            </li>
          ))}
        </ul>
      )}
    </ChartCard>
  )
}
