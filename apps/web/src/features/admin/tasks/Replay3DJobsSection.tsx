/**
 * Replay3DJobsSection — la section « Rejeu 3D » de l'onglet Tâches (D-37) : l'en-tête (compteurs, place occupée,
 * bibliothèques communes), puis les quatre listes (en cours, en file, échecs récents, derniers prêts) avec leurs gestes.
 *
 * L'état se lit sur l'état d'ensemble de la préparation du poste et se relit toutes les 3 s tant que la file travaille
 * (`useReplay3DDesktopState`). Chaque geste part en POST et la réponse du serveur remplace l'état lu. Aucune logique ici :
 * les décomptes et les libellés sont dans `replay3dJobsLogic`.
 */
import { Button } from '@/components/ui/button'
import {
  REPLAY_3D_DESKTOP_IDLE_POLL_MS,
  useReplay3DDesktopState,
  type Replay3DDesktopState,
} from '@/features/_shared/replay3d/desktop'
import { useReplay3DJobCommand, type Replay3DJobCommand } from '@/features/_shared/replay3d/jobs'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { SectionHeader } from '../components/SectionHeader'
import { useAdminT } from '../useAdminText'
import { ActiveTable, FailuresTable, QueueTable, RecentTable } from './Replay3DJobsTables'
import { Replay3DJobsSummary } from './Replay3DJobsSummary'
import { hasRetryable } from './replay3dJobsLogic'

/** « Tout réessayer » (seulement s'il y a un échec à relancer) et « Effacer la liste » (seulement s'il y a des échecs). */
function FailuresActions({
  state,
  busy,
  onCommand,
}: {
  state: Replay3DDesktopState
  busy: boolean
  onCommand: (cmd: Replay3DJobCommand) => void
}) {
  const tA = useAdminT()
  if (state.failures.length === 0) return null
  return (
    <>
      {hasRetryable(state) && (
        <Button size="sm" variant="outline" disabled={busy} onClick={() => onCommand({ kind: 'retry' })}>
          {tA('admin.tasks.r3d.action_retry_all')}
        </Button>
      )}
      <Button size="sm" variant="outline" disabled={busy} onClick={() => onCommand({ kind: 'clear' })}>
        {tA('admin.tasks.r3d.action_clear')}
      </Button>
    </>
  )
}

export function Replay3DJobsSection() {
  const tA = useAdminT()
  const { data: state, isError } = useReplay3DDesktopState(true, REPLAY_3D_DESKTOP_IDLE_POLL_MS)
  const command = useReplay3DJobCommand()

  if (isError || !state) {
    return (
      <section className="space-y-3">
        <SectionHeader title={tA('admin.tasks.r3d.section')} />
        {isError ? (
          <p className="text-sm text-destructive">{tA('admin.tasks.r3d.unavailable')}</p>
        ) : (
          <p className="text-sm text-muted-foreground">…</p>
        )}
      </section>
    )
  }

  const busy = command.isPending
  const send = command.mutate
  return (
    <section className="space-y-4" data-testid="admin-work-replay3d">
      <SectionHeader title={tA('admin.tasks.r3d.section')} />
      {command.isError && (
        <p role="alert" className="text-sm" style={{ color: tokenCssVar('destructive') }}>
          {tA('admin.tasks.r3d.command_failed')}
        </p>
      )}
      <Replay3DJobsSummary state={state} />

      <SectionHeader title={tA('admin.tasks.r3d.active_title')} />
      <ActiveTable state={state} busy={busy} onCommand={send} />

      <SectionHeader title={tA('admin.tasks.r3d.queue_title')} />
      <QueueTable state={state} busy={busy} onCommand={send} />

      <SectionHeader
        title={tA('admin.tasks.r3d.failures_title')}
        actions={<FailuresActions state={state} busy={busy} onCommand={send} />}
      />
      <FailuresTable state={state} busy={busy} onCommand={send} />

      <SectionHeader title={tA('admin.tasks.r3d.recent_title')} />
      <RecentTable state={state} />
    </section>
  )
}
