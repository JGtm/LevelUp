/**
 * useCoachText — traducteur de l'onglet Coach (clés `admin.coach.*`), avec variables ICU et l'étiquette Intl de la
 * langue courante pour les pourcentages.
 */
import { useCallback } from 'react'

import { intlLocale } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import { adminManifest, type AdminManifestKey } from '@/lib/i18n/generated/admin'
import { useAppShellStore } from '@/stores/appShellStore'

export function useCoachText() {
  const locale = useAppShellStore((s) => s.locale)
  const t = useCallback(
    (key: AdminManifestKey, vars?: Record<string, unknown>) => formatMessage(adminManifest, key, locale, vars),
    [locale],
  )
  const intlTag = intlLocale(locale)
  const percent = useCallback(
    (ratio: number) => new Intl.NumberFormat(intlTag, { style: 'percent', maximumFractionDigits: 0 }).format(ratio),
    [intlTag],
  )
  return { t, percent, intlTag }
}

export type CoachT = ReturnType<typeof useCoachText>['t']
