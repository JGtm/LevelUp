/**
 * Date et heure d'un match à l'écran, à l'heure du navigateur comme dans l'historique et les sessions.
 * Le libellé du serveur, écrit à l'heure de la machine qui l'héberge, ne sert que si l'instant manque.
 */
import type { Locale } from '@/lib/i18n/locale'

import { formatDate } from './date'
import { intlLocale } from './intlLocale'

const MATCH_START_OPTS: Intl.DateTimeFormatOptions = {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
}

export function matchStartText(
  header: { start_time?: string | null; start_time_label?: string | null } | null | undefined,
  locale: Locale,
): string {
  return formatDate(header?.start_time, intlLocale(locale), MATCH_START_OPTS, header?.start_time_label ?? '')
}
