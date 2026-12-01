/**
 * SetupSyncProgress — la synchronisation du joueur qui vient d'être créé, en tête de l'écran
 * « Personnalisation » : progression et nombre de matchs quand un travail est suivi, « Synchronisation
 * en cours » sans pourcentage quand elle tourne sans travail suivi (bureau). Quand rien ne tourne et que
 * le joueur peut écrire sur son profil (site, compte neuf), l'écran la lance une seule fois : les choix
 * se font pendant que des matchs arrivent. « Ouvrir l'application » reste actif, la synchronisation
 * continue après.
 */
import { useEffect, useRef } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { apiErrorCode } from '@/lib/api/client'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { homeManifest, type HomeManifestKey } from '@/lib/i18n/generated/home'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { usePlayerSyncStatus } from '@/features/home/syncStatusQueries'
import { useStartDeltaSync } from './queries'
import { resolveSyncProgress } from './syncProgress'
import { syncJobErrorKey } from './syncJobError'

interface SetupSyncProgressProps {
  playerSlug: string
}

export function SetupSyncProgress({ playerSlug }: SetupSyncProgressProps) {
  const locale = useAppShellStore((s) => s.locale)
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const reauthRequired = useAppShellStore((s) => s.reauthRequired)
  const setActiveSyncJobId = useAppShellStore((s) => s.setActiveSyncJobId)
  const canWrite = useCanWritePlayer(playerSlug)
  const queryClient = useQueryClient()
  const startSync = useStartDeltaSync()
  const { data: serverStatus } = usePlayerSyncStatus(playerSlug)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  const th = (key: HomeManifestKey) => formatMessage(homeManifest, key, locale)

  // Le serveur ne sert que les travaux du joueur demandé ; la réponse d'un autre joueur est ignorée.
  const status = serverStatus?.player_slug === playerSlug ? serverStatus : undefined
  const kind = resolveSyncProgress({ status, reauthRequired, canWrite })
  const job = status?.job

  // Une seule tentative de lancement par montage, réussie ou refusée.
  const attempted = useRef(false)
  useEffect(() => {
    if (kind !== 'starting' || attempted.current) return
    attempted.current = true
    startSync.mutate(playerSlug, {
      onSuccess: (started) => setActiveSyncJobId(started.job_id),
      // Un refus dit que l'état affiché est périmé : le relire montre l'état réel (délai, déjà en cours).
      onSettled: () =>
        void queryClient.invalidateQueries({ queryKey: queryKeys.playerSyncStatus(playerSlug, titleSlug) }),
    })
    // Seul le passage à « lancer » déclenche la tentative ; la mutation et le client de requêtes sont stables.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [kind])

  if (kind === 'loading' || kind === 'hidden') return null

  if (kind === 'waiting_connection') {
    return (
      <div role="status" className="space-y-1 rounded-lg border border-border p-3">
        <p className="text-sm font-medium">{th('home.first_sync.waiting_title')}</p>
        <p className="text-xs text-muted-foreground">{th('home.first_sync.waiting_description')}</p>
      </div>
    )
  }

  if (kind === 'done') {
    return (
      <div role="status" className="rounded-lg border border-border p-3">
        <p className="text-sm font-medium text-success">{t('common.setup.sync_complete')}</p>
      </div>
    )
  }

  if (kind === 'failed') {
    const cause = syncJobErrorKey(job?.error?.code ?? 'sync_aborted') ?? 'common.initial_sync.err_internal'
    return (
      <div role="alert" className="space-y-1 rounded-lg border border-border p-3">
        <p className="text-sm font-medium text-destructive">{t('common.setup.sync_failed')}</p>
        <p className="text-xs text-muted-foreground">{t(cause)}</p>
      </div>
    )
  }

  // Lancement refusé et rien ne tourne : la phrase d'état de l'accueil, sans bloquer l'écran.
  if (kind === 'starting' && startSync.isError) {
    return (
      <div role="status" className="rounded-lg border border-border p-3">
        <p className="text-xs text-muted-foreground">{refusalText(apiErrorCode(startSync.error), th)}</p>
      </div>
    )
  }

  const tracked = kind === 'tracked' ? job : undefined
  return (
    <div role="status" className="space-y-2 rounded-lg border border-border p-3">
      <div className="flex justify-between text-sm">
        <span className="font-medium">{t('common.setup.sync_running')}</span>
        {tracked?.progress_pct != null && (
          <span className="text-muted-foreground">{tracked.progress_pct} %</span>
        )}
      </div>
      {tracked?.progress_pct != null && (
        <div className="h-2 w-full rounded-full bg-muted">
          <div
            className="h-full rounded-full bg-primary transition-all duration-500"
            style={{ width: `${tracked.progress_pct}%` }}
          />
        </div>
      )}
      {tracked?.matches_done != null && (
        <p className="text-xs text-muted-foreground">
          {tracked.matches_done}
          {tracked.matches_total != null && ` / ${tracked.matches_total}`} {t('common.setup.matches_retrieved')}
        </p>
      )}
    </div>
  )
}

/** La phrase d'état de l'accueil pour un lancement refusé. */
function refusalText(code: string | undefined, th: (key: HomeManifestKey) => string): string {
  if (code === 'sync_cooldown') return th('home.first_sync.start_cooldown')
  if (code === 'sync_already_active') return th('home.first_sync.start_already_active')
  return th('home.first_sync.start_failed')
}
