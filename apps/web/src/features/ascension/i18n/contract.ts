/**
 * contract.ts — Le TYPE du dictionnaire de la feature Ascension : une seule déclaration, que
 * `fr.ts`, `en.ts` et toute langue ajoutée doivent satisfaire (`satisfies AscensionText`).
 */
import type { StreakType } from '../types'

export interface AscensionText {
  // Page wrapper (layout : bandeau d'astuces sous l'en-tête de section)
  tipsTickerAriaLabel: string

  // Calendrier d'activité (DEC-5/D3)
  activityCalendarTitle: string
  activityCalendarAria: string
  activityCalendarEmpty: string
  activityCalendarUnavailable: string
  activityCalendarLegendLess: string
  activityCalendarLegendMore: string

  // Streaks
  streaksEmpty: string
  streakActive: string
  streakPaused: string
  streakBroken: string
  streakBrokenTooltip: string // pill série interrompue : date + reset multiplicateur (AM-6)
  streakUnitDay: string // unité période daily_* (jour/jours)
  streakUnitWeek: string // unité période weekly_* (semaine/semaines)
  streakBestLength: string // "Record perso : {n} {unit}" (unité jour/semaine selon le type)
  streakStarted: string // "Commencée le {date}"
  streakBrokenAt: string // "Interrompue le {date}"
  streakShieldsAvailable: string // "{n} bouclier(s) disponible(s) ce mois"
  streakPPMultiplier: string // "Multiplicateur PP : ×{value}"
  streakNextMilestone: string // "Prochain multiplicateur : ×{mul} (à {n} jours)"
  streakTypeName: Record<StreakType, string>
  streakAtMaxMultiplier: string
}
