/**
 * useParcoursI18n — accès typé au manifest de l'onglet Parcours, la langue courante et l'étiquette Intl
 * correspondante pour mettre en forme les nombres et les dates.
 */
import { useCallback } from 'react'
import { intlLocale } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import {
  ascensionParcoursManifest,
  type AscensionParcoursManifestKey,
} from '@/lib/i18n/generated/ascension_parcours'
import { useAppShellStore } from '@/stores/appShellStore'

export function useParcoursI18n() {
  const locale = useAppShellStore((s) => s.locale)
  const t = useCallback(
    (key: AscensionParcoursManifestKey, vars?: Record<string, unknown>) =>
      formatMessage(ascensionParcoursManifest, key, locale, vars),
    [locale],
  )
  return { t, locale, intlTag: intlLocale(locale) }
}
