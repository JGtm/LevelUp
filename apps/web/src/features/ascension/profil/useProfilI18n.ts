/**
 * useProfilI18n — accès typé au manifest de l'onglet Profil, la langue courante et l'étiquette Intl
 * correspondante pour mettre en forme les nombres et les dates.
 */
import { useCallback } from 'react'
import { intlLocale } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import {
  ascensionProfilManifest,
  type AscensionProfilManifestKey,
} from '@/lib/i18n/generated/ascension_profil'
import { useAppShellStore } from '@/stores/appShellStore'

export function useProfilI18n() {
  const locale = useAppShellStore((s) => s.locale)
  const t = useCallback(
    (key: AscensionProfilManifestKey, vars?: Record<string, unknown>) =>
      formatMessage(ascensionProfilManifest, key, locale, vars),
    [locale],
  )
  return { t, locale, intlTag: intlLocale(locale) }
}

export type ProfilT = ReturnType<typeof useProfilI18n>['t']
