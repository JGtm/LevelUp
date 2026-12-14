/** Textes de la feature Ascension en français (contrat : `contract.ts`). */
import type { AscensionText } from './contract'

export const FR_TEXT = {
  tipsTickerAriaLabel: 'Astuces de jeu pour progresser',
  activityCalendarTitle: 'Calendrier d\'activité',
  activityCalendarAria:
    "Calendrier des jours joués sur les 90 derniers jours : une case remplie par jour joué, l'intensité reflète le nombre de matchs.",
  activityCalendarEmpty: 'Aucun match sur les 90 derniers jours.',
  activityCalendarUnavailable: "Calendrier d'activité indisponible.",
  activityCalendarLegendLess: 'Moins',
  activityCalendarLegendMore: 'Plus',
  streaksEmpty:
    "Aucune série en cours. Joue un match aujourd'hui pour en démarrer une !",
  streakActive: 'En cours',
  streakPaused: 'Préservée par un bouclier',
  streakBroken: 'Interrompue',
  streakBrokenTooltip: 'Série interrompue le {date}. Multiplicateur PP réinitialisé.',
  streakUnitDay: 'jour{plural}',
  streakUnitWeek: 'semaine{plural}',
  streakBestLength: 'Record perso : {n} {unit}',
  streakStarted: 'Commencée le {date}',
  streakBrokenAt: 'Interrompue le {date}',
  streakShieldsAvailable:
    '{n} bouclier{plural} disponible{plural} ce mois',
  streakPPMultiplier: 'Multiplicateur PP : ×{value}',
  streakNextMilestone: 'Prochain multiplicateur : ×{mul} (à {n} {unit})',
  streakAtMaxMultiplier: 'Multiplicateur PP maximum atteint (×1.75)',
  streakTypeName: {
    daily_play: 'Match par jour',
    daily_perf: 'Performance par jour',
    weekly_play: '5 matchs par semaine',
    weekly_kda_threshold: 'FDA hebdomadaire',
  },
} satisfies AscensionText
