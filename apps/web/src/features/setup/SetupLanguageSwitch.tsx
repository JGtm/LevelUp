/**
 * SetupLanguageSwitch — choix de la langue dans l'en-tête de l'assistant, à toutes les étapes.
 *
 * Une bascule par langue de `config/locales.toml` (code en majuscules). Où la langue se range
 * dépend de l'audience (`localeStorage`) : réglage d'instance, compte, ou nulle part (démo, la
 * langue ne change alors qu'à l'écran).
 */
import { Button } from '@/components/ui/button'
import { useUpdateSettings } from '@/features/settings/queries'
import { getSettingsText } from '@/features/settings/i18n'
import { KNOWN_LOCALES, type Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetAccountLocale } from './queries'
import type { LocaleStorage } from './setupRouting'

interface SetupLanguageSwitchProps {
  storage: LocaleStorage
  /** Configuration pas encore chargée : l'audience, donc la voie de rangement, n'est pas connue. */
  disabled?: boolean
}

export function SetupLanguageSwitch({ storage, disabled = false }: SetupLanguageSwitchProps) {
  const locale = useAppShellStore((s) => s.locale)
  const setLocale = useAppShellStore((s) => s.setLocale)
  const updateSettings = useUpdateSettings()
  const setAccountLocale = useSetAccountLocale()
  const busy = updateSettings.isPending || setAccountLocale.isPending

  function choose(next: Locale) {
    if (next === locale) return
    if (storage === 'instance_setting') {
      // Même traitement que la voie compte : un refus est journalisé, la langue de l'écran reste celle d'avant.
      updateSettings.mutate(
        { lang: next },
        { onError: (err) => console.warn('[setup] langue de l’instance non enregistrée', err) },
      )
    } else if (storage === 'account') setAccountLocale.mutate(next)
    else setLocale(next)
  }

  return (
    <div role="group" aria-label={getSettingsText(locale).langLabel} className="flex items-center gap-1">
      {KNOWN_LOCALES.map((code) => (
        <Button
          key={code}
          type="button"
          size="sm"
          variant={code === locale ? 'default' : 'outline'}
          aria-pressed={code === locale}
          disabled={disabled || busy}
          onClick={() => choose(code)}
        >
          {code.toUpperCase()}
        </Button>
      ))}
    </div>
  )
}
