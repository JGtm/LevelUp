import { formatMessage } from '@/lib/i18n/format'
import { engagementManifest } from '@/lib/i18n/generated/engagement'
import type { Locale } from '@/lib/i18n/locale'

/**
 * Titre de l'axe vertical des courbes d'engagement (fiche du joueur et escouade),
 * avec la plage du zoom automatique. Une seule source pour les deux graphes.
 */
export function engagementYAxisName(yMin: number, yMax: number, locale: Locale): string {
  return formatMessage(engagementManifest, 'engagement.axis.events_per_min', locale, {
    min: yMin,
    max: yMax,
  })
}
