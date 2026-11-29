/**
 * StepInitialSync — étape 3 du wizard SetupPage : synchronisation initiale.
 *
 * P8.4 (revue 2026-04-29) : extrait de SetupPage.tsx (~160L).
 */
import { useEffect, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { HistoryLimitField } from '@/features/_shared/historyLimit/HistoryLimitField'
import {
  ALL_HISTORY_DRAFT,
  limitFromDraft,
  type HistoryLimitDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import { useSetHistoryLimit } from '@/features/_shared/historyLimit/historyLimitQueries'
import { getHistoryLimitText } from '@/features/_shared/historyLimit/historyLimitText'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { SiteImportPanel } from '@/features/settings/SiteImportPanel'
import { isImportRunning, useSiteImportStatus } from '@/features/settings/siteImportQueries'
import { getSiteImportText } from '@/features/settings/siteImportText'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { queryKeys } from '@/lib/query/keys'
import { useStartInitialSync, useJobStatus } from './queries'
import { syncJobErrorKey } from './syncJobError'
import { apiErrorCode } from '@/lib/api/client'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'

interface StepInitialSyncProps {
  playerSlug: string
}

export function StepInitialSync({ playerSlug }: StepInitialSyncProps) {
  const activeSyncJobId = useAppShellStore((s) => s.activeSyncJobId)
  const currentTitleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const currentJobId = useSetupFlowStore((s) => s.currentJobId)
  const setCurrentJobId = useSetupFlowStore((s) => s.setCurrentJobId)
  const selectedTitleSlugs = useSetupFlowStore((s) => s.selectedTitleSlugs)
  const startSync = useStartInitialSync()
  const setHistoryLimit = useSetHistoryLimit(playerSlug)
  const availableTitles = useAppShellStore((s) => s.availableTitles)
  const queryClient = useQueryClient()
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: CommonManifestKey, vars?: Record<string, string | number>) =>
    formatMessage(commonManifest, key, locale, vars)

  // Un import depuis le site en cours écrit dans les bases : la synchronisation attend sa fin (sinon elle démonterait
  // le panneau d'import, qui porte la progression, et les deux écrivains se disputeraient les bases).
  const canImport = useDeploymentCapability('can_import_from_site')
  const { data: importStatus } = useSiteImportStatus(canImport)
  const importRunning = canImport && isImportRunning(importStatus?.phase)

  // Titres à synchroniser : la sélection d'onboarding, sinon le titre courant.
  // La sync est SÉQUENTIELLE (un titre à la fois) car la garde back
  // FindActiveInitialSync est keyée par gamertag seul → deux syncs parallèles du
  // même gamertag (titres ≠) se bloqueraient en 409. Mono-titre = flux inchangé.
  const titlesToSync = selectedTitleSlugs.length > 0 ? selectedTitleSlugs : [currentTitleSlug]
  const [titleIndex, setTitleIndex] = useState(0)
  const multiTitle = titlesToSync.length > 1

  // Profondeur d'historique par titre : « tout » par défaut. Une limite choisie est rangée dans la fiche du
  // profil juste avant que la synchronisation de CE titre démarre (le serveur la lit pour borner la première
  // synchronisation, puis le rattrapage).
  const limitText = getHistoryLimitText(locale)
  const [limitDrafts, setLimitDrafts] = useState<Record<string, HistoryLimitDraft>>({})
  const [limitIssues, setLimitIssues] = useState<Record<string, HistoryLimitIssue>>({})
  const [limitSaveFailed, setLimitSaveFailed] = useState(false)
  // Les titres dont la fiche porte désormais une limite (rangée avant un lancement refusé) : revenir à « tout » doit la ranger.
  const [limitStored, setLimitStored] = useState<ReadonlySet<string>>(new Set())
  const draftOf = (slug: string) => limitDrafts[slug] ?? ALL_HISTORY_DRAFT

  // Reprendre depuis le job actif connu (session serveur) ou le job local du store
  const resolvedJobId = activeSyncJobId ?? currentJobId

  const { data: job } = useJobStatus(resolvedJobId ?? '', !!resolvedJobId)

  function launchTitle(slug: string) {
    // max_matches omis → le backend utilise l'initial_max_matches persisté à la
    // création du profil (StepPlayer). title_slug cible la bonne DB.
    startSync.mutate(
      { player_slug: playerSlug, title_slug: slug },
      {
        onSuccess: (j) => {
          setCurrentJobId(j.job_id)
          queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })
        },
      },
    )
  }

  function startTitle(index: number) {
    const slug = titlesToSync[index]
    if (!slug) return
    const parsed = limitFromDraft(draftOf(slug))
    if (!parsed.ok) return // refusé en amont par handleStart ; jamais atteint pour un titre à enchaîner
    // « Tout l'historique » est le comportement par défaut : rien à ranger, sauf si la fiche porte déjà une limite
    // rangée à un lancement précédent (refusé) : elle est alors remplacée. Sinon la limite est rangée d'abord.
    if (parsed.limit.kind === 'all' && !limitStored.has(slug)) {
      launchTitle(slug)
      return
    }
    setHistoryLimit.mutate(
      { titleSlug: slug, limit: parsed.limit },
      {
        onSuccess: () => {
          setLimitStored((prev) => {
            const next = new Set(prev)
            if (parsed.limit.kind === 'all') next.delete(slug)
            else next.add(slug)
            return next
          })
          launchTitle(slug)
        },
        onError: () => setLimitSaveFailed(true),
      },
    )
  }

  function handleStart() {
    // Toutes les saisies se valident avant la première synchronisation : les titres suivants démarrent
    // seuls, à la fin du précédent.
    const issues: Record<string, HistoryLimitIssue> = {}
    for (const slug of titlesToSync) {
      const parsed = limitFromDraft(draftOf(slug))
      if (!parsed.ok) issues[slug] = parsed.issue
    }
    setLimitIssues(issues)
    setLimitSaveFailed(false)
    if (Object.keys(issues).length > 0) return
    startTitle(titleIndex)
  }

  // À la réussite d'un titre : passer au suivant (chaînage séquentiel) ; au
  // dernier, invalider le bootstrap → le wizard bascule en "ready".
  useEffect(() => {
    if (job?.status !== 'succeeded') return
    if (titleIndex < titlesToSync.length - 1) {
      const next = titleIndex + 1
      // eslint-disable-next-line react-hooks/set-state-in-effect -- chaînage séquentiel déclenché par la réussite async d'un titre (orchestration), pas un dérivé synchrone (2026-07-22)
      setTitleIndex(next)
      setCurrentJobId(null)
      startTitle(next)
    } else {
      queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [job?.status, titleIndex])

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold">{t('common.setup.initial_sync_title')}</h2>
      <p className="text-sm text-muted-foreground">
        {t('common.setup.initial_sync_intro')}
      </p>
      <p className="text-xs text-muted-foreground">
        {t('common.setup.session_rules_note')}{' '}
        <Link to="/settings" search={{ tab: 'analyse' }} className="underline hover:text-foreground">
          {t('common.setup.settings_analysis')}
        </Link>{' '}
        {t('common.setup.after_sync_suffix')}
      </p>

      {multiTitle && (
        <p className="text-xs font-medium text-muted-foreground">
          {t('common.setup.syncing_game_progress', { current: titleIndex + 1, total: titlesToSync.length })}
        </p>
      )}

      {/* Profondeur d'historique, titre par titre : « Tout l'historique » sauf choix contraire. */}
      {!resolvedJobId && (
        <div className="space-y-3 rounded-lg border border-border p-3" data-testid="initial-sync-history-limit">
          <div>
            <p className="text-sm font-medium">{limitText.setupTitle}</p>
            <p className="mt-0.5 text-xs text-muted-foreground">{limitText.setupHint}</p>
          </div>
          {titlesToSync.map((slug) => (
            <div key={slug} className="space-y-1.5">
              {multiTitle && (
                <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                  {availableTitles.find((x) => x.slug === slug)?.name ?? slug}
                </p>
              )}
              <HistoryLimitField
                value={draftOf(slug)}
                onChange={(next) => {
                  setLimitDrafts((prev) => ({ ...prev, [slug]: next }))
                  setLimitIssues((prev) => Object.fromEntries(Object.entries(prev).filter(([key]) => key !== slug)))
                }}
                locale={locale}
                idPrefix={`setup-${slug}`}
                disabled={startSync.isPending || setHistoryLimit.isPending}
                issue={limitIssues[slug] ?? null}
              />
            </div>
          ))}
          {limitSaveFailed && (
            <p className="text-sm text-destructive" role="alert">
              {limitText.saveFailed}
            </p>
          )}
        </div>
      )}

      {/* Facultatif, replié : reprendre des données déjà analysées par le site avant la première
          synchronisation. Le profil existe à ce stade (l'import en a besoin) ; l'ignorer ne bloque rien. */}
      {!resolvedJobId && <SiteImportPanel variant="optional" />}

      {!resolvedJobId && (
        <Button onClick={handleStart} disabled={startSync.isPending || setHistoryLimit.isPending || importRunning}>
          {startSync.isPending || setHistoryLimit.isPending ? t('common.initial_sync.starting') : t('common.initial_sync.start_action')}
        </Button>
      )}
      {!resolvedJobId && importRunning && (
        <p role="status" className="text-xs text-muted-foreground">
          {getSiteImportText(locale).blocksSync}
        </p>
      )}

      {/* Refus du lancement (ex. session sans jetons Halo, 403) : le dire, sans quitter la page. */}
      {startSync.isError && (
        <p className="text-sm text-destructive" role="alert">
          {t(syncJobErrorKey(apiErrorCode(startSync.error)) ?? 'common.setup.sync_failed')}
        </p>
      )}

      {job && (
        <div className="space-y-3">
          {/* Barre de progression */}
          {job.progress_pct != null && (
            <div className="space-y-1">
              <div className="flex justify-between text-xs text-muted-foreground">
                <span>{job.phase_label ?? job.current_step ?? '…'}</span>
                <span>{job.progress_pct} %</span>
              </div>
              <div className="h-2 w-full rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-primary transition-all duration-500"
                  style={{ width: `${job.progress_pct}%` }}
                />
              </div>
            </div>
          )}

          {/* Compteurs métier */}
          {job.matches_done != null && job.matches_total != null && (
            <p className="text-sm text-muted-foreground">
              {job.matches_done} / {job.matches_total} {t('common.setup.matches_retrieved')}
            </p>
          )}

          {/* ETA */}
          {job.eta_seconds != null && job.status === 'running' && (
            <p className="text-xs text-muted-foreground">
              {t('common.setup.time_remaining_about')} {Math.ceil(job.eta_seconds / 60)} min
            </p>
          )}

          {/* Warnings */}
          {job.warnings != null && job.warnings.length > 0 && (
            <ul className="text-xs text-warning space-y-0.5">
              {job.warnings.map((w) => <li key={w}>{w}</li>)}
            </ul>
          )}

          {/* Résultat réussi */}
          {job.status === 'succeeded' && (
            <div className="space-y-2">
              <p className="text-success font-medium">
                {t('common.setup.sync_complete')}
                {job.result?.matches_imported != null && (
                  <span className="font-normal text-muted-foreground">
                    {' '}{Number(job.result.matches_imported)} {t('common.setup.matches_imported')}
                  </span>
                )}
              </p>
              <Button onClick={() => queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })}>
                {t('common.setup.open_app')}
              </Button>
            </div>
          )}

          {/* Interrompu (redémarrage serveur) */}
          {job.status === 'interrupted' && (
            <div className="space-y-2">
              <p className="text-warning font-medium">
                {t('common.setup.sync_interrupted')}
              </p>
              <Button
                variant="outline"
                onClick={() => {
                  setCurrentJobId(null)
                  handleStart()
                }}
              >
                {t('common.setup.resume_sync')}
              </Button>
            </div>
          )}

          {/* Erreur */}
          {job.status === 'failed' && (
            <div className="space-y-2">
              <p className="text-destructive font-medium">{t('common.setup.sync_failed')}</p>
              {job.error?.code && (
                <p className="text-sm text-muted-foreground">
                  {t(syncJobErrorKey(job.error.code) ?? 'common.initial_sync.err_internal')}
                </p>
              )}
              {job.error?.retryable !== false && (
                <Button
                  variant="outline"
                  onClick={() => {
                    setCurrentJobId(null)
                    handleStart()
                  }}
                >
                  {t('common.initial_sync.retry')}
                </Button>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
