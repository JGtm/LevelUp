/**
 * timeseriesObjectiveKills.logic — la série « éliminations liées à l'objectif par match à objectif » :
 * une valeur par période (jour, semaine ou mois, choisis par le serveur selon la durée du périmètre).
 *
 * La valeur est celle du serveur (`per_match`) : l'écran ne la recalcule pas. Une période sans match à
 * objectif n'a pas de valeur (`null`) : la courbe s'interrompt, jamais un zéro.
 */
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { ObjectiveKillsSeries } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { formatMonthShort } from './timeseriesLeadShare.logic'

export interface ObjectiveKillsPoint {
  /** Étiquette d'axe : le jour, le lundi de la semaine ou le mois. */
  label: string
  /** En-tête d'infobulle. */
  header: string
  /** Éliminations par match à objectif, ou `null` (aucun match à objectif dans la période). */
  perMatch: number | null
  /** Matchs à objectif de la période. */
  measuredMatches: number
  /** Éliminations de la période. */
  kills: number
}

/** Les mots de l'en-tête d'infobulle d'une semaine. */
export interface ObjectiveKillsHeaderText {
  weekOf: string
}

function utcDate(startDate: string): Date {
  return new Date(`${startDate}T00:00:00Z`)
}

function dayLabel(startDate: string, locale: Locale): string {
  return new Intl.DateTimeFormat(intlLocale(locale), { day: 'numeric', month: 'short', timeZone: 'UTC' }).format(
    utcDate(startDate),
  )
}

function dayLong(startDate: string, locale: Locale): string {
  return new Intl.DateTimeFormat(intlLocale(locale), { dateStyle: 'medium', timeZone: 'UTC' }).format(utcDate(startDate))
}

function monthLong(startDate: string, locale: Locale): string {
  return new Intl.DateTimeFormat(intlLocale(locale), { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(
    utcDate(startDate),
  )
}

/** Les points du graphe, dans l'ordre du serveur (déjà du plus ancien au plus récent). */
export function objectiveKillsPoints(
  series: ObjectiveKillsSeries | null | undefined,
  locale: Locale,
  text: ObjectiveKillsHeaderText,
): ObjectiveKillsPoint[] {
  if (!series) return []
  return (series.points ?? []).map((p) => {
    const week = series.granularity === 'week'
    const month = series.granularity === 'month'
    return {
      label: month ? formatMonthShort(p.start_date, locale) : dayLabel(p.start_date, locale),
      header: week
        ? `${text.weekOf} ${dayLong(p.start_date, locale)}`
        : month
          ? monthLong(p.start_date, locale)
          : dayLong(p.start_date, locale),
      perMatch: p.per_match ?? null,
      measuredMatches: p.measured_matches,
      kills: p.kills,
    }
  })
}

/** Au moins une période a une valeur : sinon il n'y a rien à tracer (état vide). */
export function hasObjectiveKillsValue(points: readonly ObjectiveKillsPoint[]): boolean {
  return points.some((p) => p.perMatch != null)
}
