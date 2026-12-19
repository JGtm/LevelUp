/**
 * useProgresserI18n — accès typé au manifest de l'onglet Progresser, la langue courante et l'étiquette
 * Intl correspondante pour mettre en forme les nombres et les dates.
 */
import { useCallback } from 'react'
import { intlLocale } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import {
  ascensionProgresserManifest,
  type AscensionProgresserManifestKey,
} from '@/lib/i18n/generated/ascension_progresser'
import { ascensionProfilManifest } from '@/lib/i18n/generated/ascension_profil'
import { profileManifest } from '@/lib/i18n/generated/profile'
import { useAppShellStore } from '@/stores/appShellStore'
import { scopeLabelKey, tierManifestKey, type FocusScope } from './progresser_logic'

export function useProgresserI18n() {
  const locale = useAppShellStore((s) => s.locale)
  const t = useCallback(
    (key: AscensionProgresserManifestKey, vars?: Record<string, unknown>) =>
      formatMessage(ascensionProgresserManifest, key, locale, vars),
    [locale],
  )
  /** Libellé d'un palier de difficulté ; un palier inconnu se rend tel que le serveur l'a servi. */
  const tierLabel = useCallback(
    (tier: string) => {
      const key = tierManifestKey(tier)
      return key ? formatMessage(profileManifest, key, locale) : tier
    },
    [locale],
  )
  /** Libellé d'une sélection de matchs, le même que celui du sélecteur du profil. */
  const scopeLabel = useCallback(
    (scope: FocusScope) => formatMessage(ascensionProfilManifest, scopeLabelKey(scope), locale),
    [locale],
  )
  return { t, tierLabel, scopeLabel, locale, intlTag: intlLocale(locale) }
}

export type ProgresserT = ReturnType<typeof useProgresserI18n>['t']
