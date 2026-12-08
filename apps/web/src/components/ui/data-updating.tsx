/**
 * DataUpdating — message d'une page dont la lecture a échoué sur une erreur passagère : base
 * occupée (503 `db_busy` : synchronisation ou recalcul en cours), ou, pour une page déjà chargée,
 * réseau, délai dépassé, erreur serveur 5xx (`classifyApiError`). Rien n'est cassé : la page
 * réessaie seule (`dbBusyRefetchInterval`, toutes les 5 s).
 *
 * Un seul composant pour les pages concernées. Texte écrit une fois dans le manifeste `common`
 * (toutes les langues de `config/locales.toml`), lu ici : pas de copie dans les dictionnaires
 * des features. Ne l'afficher que si la requête de la page se relance réellement seule.
 */
import { Notice, NoticeLiveStatus } from '@/components/ui/notice'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

export function DataUpdating({ testId = 'data-updating' }: { testId?: string }) {
  const locale = useAppShellStore((s) => s.locale)
  return (
    <Notice
      tone="info"
      testId={testId}
      title={formatMessage(commonManifest, 'common.data_updating.title', locale)}
      aside={
        <NoticeLiveStatus tone="info">
          {formatMessage(commonManifest, 'common.data_updating.retry', locale)}
        </NoticeLiveStatus>
      }
    />
  )
}
