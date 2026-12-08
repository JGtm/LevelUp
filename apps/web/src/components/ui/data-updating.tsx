/**
 * DataUpdating — message d'une page dont la lecture a échoué sur une erreur passagère : base
 * occupée (503 `db_busy` : synchronisation ou recalcul en cours), ou, pour une page déjà chargée,
 * réseau, délai dépassé, erreur serveur 5xx (`classifyApiError`). Rien n'est cassé : la page
 * réessaie seule (`dbBusyRefetchInterval`, toutes les 5 s), sauf sur 502 et 504 : la page garde
 * ses données, aucun nouvel essai n'est lancé et la mention d'essai n'est pas affichée (`error`).
 *
 * Un seul composant pour les pages concernées. Texte écrit une fois dans le manifeste `common`
 * (toutes les langues de `config/locales.toml`), lu ici : pas de copie dans les dictionnaires
 * des features. `error` : la dernière erreur de la requête ; sans elle, le nouvel essai est annoncé.
 */
import { Notice, NoticeLiveStatus } from '@/components/ui/notice'
import { dbBusyRefetchInterval } from '@/lib/api/dbBusy'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

export function DataUpdating({ testId = 'data-updating', error }: { testId?: string; error?: unknown }) {
  const locale = useAppShellStore((s) => s.locale)
  const retries = error == null || dbBusyRefetchInterval(error, true) !== false
  return (
    <Notice
      tone="info"
      testId={testId}
      title={formatMessage(commonManifest, 'common.data_updating.title', locale)}
      aside={
        retries ? (
          <NoticeLiveStatus tone="info">
            {formatMessage(commonManifest, 'common.data_updating.retry', locale)}
          </NoticeLiveStatus>
        ) : undefined
      }
    />
  )
}
