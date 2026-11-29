/**
 * SaveStatusBadge — le badge d'enregistrement (état : `saveFeedbackStore`). Flottant par défaut : monté une
 * fois par `SettingsPage`, dans le conteneur `relative` de la page. `inline` : rendu dans le flux, pour un
 * hôte sans conteneur de page (l'assistant de premier lancement le pose sur la ligne de l'interrupteur :
 * flottant, il tombait sur le texte d'introduction). Flottant, il passe au-dessus de la ligne d'onglets collante
 * des réglages (`z-30` contre `z-20`) : en haut de page il se pose sur la partie libre de cette ligne.
 */
import { useAppShellStore } from '@/stores/appShellStore'
import { getSettingsText } from '@/features/settings/i18n'
import { useSaveFeedbackStore } from './saveFeedbackStore'

export function SaveStatusBadge({ inline = false }: { inline?: boolean } = {}) {
  const status = useSaveFeedbackStore((s) => s.status)
  const locale = useAppShellStore((s) => s.locale)
  if (!status) return null
  const t = getSettingsText(locale)
  return (
    <div className={inline ? 'pointer-events-none' : 'pointer-events-none absolute right-6 top-4 z-30'}>
      {status === 'saved' ? (
        <span className="rounded-md bg-success/10 px-2 py-1 text-sm text-success shadow-sm" role="status" aria-live="polite">
          {t.savedStatus}
        </span>
      ) : (
        <span className="rounded-md bg-destructive/10 px-2 py-1 text-sm text-destructive shadow-sm" role="alert">
          {t.errorStatus}
        </span>
      )}
    </div>
  )
}
