/** Textes de la feature Ascension en anglais (contrat : `contract.ts`). */
import type { AscensionText } from './contract'

export const EN_TEXT = {
  tipsTickerAriaLabel: 'Gameplay tips to improve',
  activityCalendarTitle: 'Activity calendar',
  activityCalendarAria:
    'Calendar of days played over the last 90 days: one filled cell per day played, intensity reflects the number of matches.',
  activityCalendarEmpty: 'No match over the last 90 days.',
  activityCalendarUnavailable: 'Activity calendar unavailable.',
  activityCalendarLegendLess: 'Less',
  activityCalendarLegendMore: 'More',
  streaksEmpty: 'No active streak. Play a match today to start a series!',
  streakActive: 'Active',
  streakPaused: 'Preserved by a shield',
  streakBroken: 'Broken',
  streakBrokenTooltip: 'Streak broken on {date}. PP multiplier reset.',
  streakUnitDay: 'day{plural}',
  streakUnitWeek: 'week{plural}',
  streakBestLength: 'Personal best: {n} {unit}',
  streakStarted: 'Started on {date}',
  streakBrokenAt: 'Interrupted on {date}',
  streakShieldsAvailable:
    '{n} shield{plural} available this month',
  streakPPMultiplier: 'PP multiplier: ×{value}',
  streakNextMilestone: 'Next multiplier: ×{mul} (at {n} {unit})',
  streakAtMaxMultiplier: 'Maximum PP multiplier reached (×1.75)',
  streakTypeName: {
    daily_play: 'Daily match',
    daily_perf: 'Daily performance',
    weekly_play: '5 matches per week',
    weekly_kda_threshold: 'Weekly KDA',
  },
} satisfies AscensionText
