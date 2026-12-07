/**
 * SetupSyncProgress — la synchronisation du joueur qui vient d'être créé, en tête de l'écran
 * « Personnalisation » : progression et nombre de matchs quand un travail est suivi, « Synchronisation
 * en cours » sans pourcentage quand elle tourne sans travail suivi (bureau).
 *
 * Lancement automatique : seulement quand, depuis l'ouverture de l'écran, AUCUNE synchronisation n'a
 * été observée, que rien ne tourne et que le joueur peut écrire sur son profil (site, compte neuf), et
 * une seule fois par ouverture : les choix se font pendant que des matchs arrivent. Si l'écran a vu
 * « en cours » puis « rien ne tourne », c'est une synchronisation terminée : état « terminé », aucun
 * second lancement. « Ouvrir l'application » reste actif, la synchronisation continue après.
 */
import { useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { apiErrorCode } from '@/lib/api/client'
import type { PlayerSyncStatus } from '@/lib/api/types'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { homeManifest, type HomeManifestKey } from '@/lib/i18n/generated/home'
import type { Locale } from '@/lib/i18n/locale'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { usePlayerSyncStatus } from '@/features/_shared/syncStatusQueries'
import { useStartDeltaSync } from './queries'
import { resolveSyncProgress, type SyncProgressKind } from './syncProgress'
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

  // Le serveur ne sert que les travaux du joueur demandé ; la réponse d'un autre joueur est ignorée.
  const status = serverStatus?.player_slug === playerSlug ? serverStatus : undefined
  const [syncObserved, setSyncObserved] = useState(false)
  const kind = resolveSyncProgress({ status, reauthRequired, canWrite, syncObserved })

  // Une synchronisation vue en cours ferme la porte au lancement automatique pour toute l'ouverture.
  // État ajusté pendant le rendu (conditionnel, une seule fois) : l'écran qui voit « rien ne tourne »
  // après « en cours » ne passe jamais par une image « lancer ».
  if (!syncObserved && (kind === 'tracked' || kind === 'running')) setSyncObserved(true)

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

  return (
    <SyncProgressView
      kind={kind}
      job={status?.job}
      locale={locale}
      refused={startSync.isError ? { code: apiErrorCode(startSync.error) } : null}
    />
  )
}

interface SyncProgressViewProps {
  kind: SyncProgressKind
  job: PlayerSyncStatus['job']
  locale: Locale
  /** Le lancement a été refusé (avec son code d'erreur quand le serveur en donne un), sinon null. */
  refused: { code: string | undefined } | null
}

function SyncProgressView({ kind, job, locale, refused }: SyncProgressViewProps) {
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  const th = (key: HomeManifestKey) => formatMessage(homeManifest, key, locale)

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
  if (kind === 'starting' && refused) {
    return (
      <div role="status" className="rounded-lg border border-border p-3">
        <p className="text-xs text-muted-foreground">{refusalText(refused.code, th)}</p>
      </div>
    )
  }

  return <RunningSync job={kind === 'tracked' ? job : undefined} t={t} />
}

/** Progression d'une synchronisation en cours : pourcentage et compte de matchs d'un travail suivi. */
function RunningSync({ job, t }: { job: PlayerSyncStatus['job']; t: (key: CommonManifestKey) => string }) {
  return (
    <div role="status" className="space-y-2 rounded-lg border border-border p-3">
      <div className="flex justify-between text-sm">
        <span className="font-medium">{t('common.setup.sync_running')}</span>
        {job?.progress_pct != null && <span className="text-muted-foreground">{job.progress_pct} %</span>}
      </div>
      {job?.progress_pct != null && (
        <div className="h-2 w-full rounded-full bg-muted">
          <div
            className="h-full rounded-full bg-primary transition-all duration-500"
            style={{ width: `${job.progress_pct}%` }}
          />
        </div>
      )}
      {job?.matches_done != null && (
        <p className="text-xs text-muted-foreground">
          {job.matches_done}
          {job.matches_total != null && ` / ${job.matches_total}`} {t('common.setup.matches_retrieved')}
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
