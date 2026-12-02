/**
 * ClipJobsSection — la section « Clips » de l'onglet Tâches : l'en-tête (compteurs, place occupée, seuil
 * d'avertissement, espace libre), puis les deux listes (la file, les derniers terminés) et leurs gestes.
 *
 * La file se lit par `useClipQueue` (relue toutes les 3 s tant qu'un clip travaille ou attend). Chaque geste part en POST
 * et la réponse du serveur remplace l'état lu. Aucune logique ici : les listes et les décomptes sont dans `clipJobsLogic`.
 */
import { useClipQueueCommand } from '@/features/_shared/clips/useClipQueueCommands'
import { useClipQueue } from '@/features/_shared/clips/useClips'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { SectionHeader } from '../components/SectionHeader'
import { useAdminT } from '../useAdminText'
import { ClipJobsSummary } from './ClipJobsSummary'
import { ClipFinishedTable, ClipQueueTable } from './ClipJobsTables'

export function ClipJobsSection() {
  const tA = useAdminT()
  const { data: queue, isError } = useClipQueue(true)
  const command = useClipQueueCommand()

  if (isError || !queue) {
    return (
      <section className="space-y-3">
        <SectionHeader title={tA('admin.tasks.clips.section')} />
        {isError ? (
          <p className="text-sm text-destructive">{tA('admin.tasks.clips.unavailable')}</p>
        ) : (
          <p className="text-sm text-muted-foreground">…</p>
        )}
      </section>
    )
  }

  const busy = command.isPending
  return (
    <section className="space-y-4" data-testid="admin-work-clips">
      <SectionHeader title={tA('admin.tasks.clips.section')} />
      {command.isError && (
        <p role="alert" className="text-sm" style={{ color: tokenCssVar('destructive') }}>
          {tA('admin.tasks.clips.command_failed')}
        </p>
      )}
      <ClipJobsSummary queue={queue} busy={busy} onSetWarn={(warnBytes) => command.mutate({ kind: 'warn', warnBytes })} />

      <SectionHeader title={tA('admin.tasks.clips.queue_title')} />
      <ClipQueueTable queue={queue} busy={busy} onCancel={(jobId) => command.mutate({ kind: 'cancel', jobId })} />

      <SectionHeader title={tA('admin.tasks.clips.done_title')} />
      <ClipFinishedTable queue={queue} />
    </section>
  )
}
