/**
 * ClipJobsSummary — l'en-tête de la section « Clips » : les quatre compteurs (en file, en cours, prêts, échecs), la
 * place occupée face au seuil d'avertissement, l'espace libre du disque, et le réglage du seuil.
 * Le texte d'avertissement vient du serveur, déjà dans la langue de la requête.
 */
import { useState, type FormEvent } from 'react'

import { Button } from '@/components/ui/button'
import type { ClipQueueState } from '@/features/_shared/clips/types'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { formatBytes } from '@/lib/formatters/bytes'

import { useAdminLocale, useAdminT } from '../useAdminText'
import { clipCountsOf, warnBytesOf, warnGbOf } from './clipJobsLogic'

interface Props {
  queue: ClipQueueState
  busy: boolean
  onSetWarn: (warnBytes: number) => void
}

/** Le champ du seuil, en gigaoctets ; il repart de la valeur du serveur quand celle-ci change. */
function WarnForm({ queue, busy, onSetWarn }: Props) {
  const tA = useAdminT()
  const served = warnGbOf(queue.warn_bytes)
  const [edit, setEdit] = useState<{ base: string; value: string }>({ base: served, value: served })
  const value = edit.base === served ? edit.value : served
  const bytes = warnBytesOf(value)
  // Le champ montre le seuil arrondi au dixième : « Régler » n'a de sens que si la saisie diffère de ce qui est affiché.
  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (bytes !== null) onSetWarn(bytes)
  }
  return (
    <form onSubmit={submit} className="flex flex-wrap items-end gap-2">
      <label className="flex flex-col gap-1">
        <span className="text-xs font-medium text-muted-foreground">{tA('admin.tasks.clips.warn_label')}</span>
        <input
          type="number"
          min={0.1}
          step="any"
          value={value}
          onChange={(e) => setEdit({ base: served, value: e.target.value })}
          className="w-32 rounded border border-border bg-background px-2 py-1 text-sm text-foreground"
        />
      </label>
      <Button type="submit" size="sm" variant="outline" disabled={busy || bytes === null || value.trim() === served}>
        {tA('admin.tasks.clips.warn_apply')}
      </Button>
    </form>
  )
}

export function ClipJobsSummary({ queue, busy, onSetWarn }: Props) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  const counts = clipCountsOf(queue)
  const cells = [
    ['admin.tasks.clips.counts_queued', counts.queued],
    ['admin.tasks.clips.counts_running', counts.running],
    ['admin.tasks.clips.counts_ready', counts.ready],
    ['admin.tasks.clips.counts_failed', counts.failed],
    ['admin.tasks.clips.counts_library', queue.clip_count],
  ] as const
  return (
    <>
      <div className="flex flex-wrap gap-x-6 gap-y-1 text-sm text-muted-foreground">
        {cells.map(([key, value]) => (
          <span key={key}>
            {tA(key)} <span className="font-semibold tabular-nums text-foreground">{value}</span>
          </span>
        ))}
      </div>
      <div className="flex flex-wrap gap-x-6 gap-y-1 text-sm text-muted-foreground">
        <span>
          {tA('admin.tasks.clips.space_label')}{' '}
          <span className="font-semibold tabular-nums text-foreground">
            {formatBytes(queue.used_bytes, locale)} / {formatBytes(queue.warn_bytes, locale)}
          </span>
          {queue.over_warn && queue.warn_message && (
            <span className="ml-1 text-xs" style={{ color: tokenCssVar('warning') }}>
              ({queue.warn_message})
            </span>
          )}
        </span>
        <span>
          {tA('admin.tasks.clips.free_label')}{' '}
          <span className="font-semibold tabular-nums text-foreground">{formatBytes(queue.free_bytes, locale)}</span>
        </span>
      </div>
      <WarnForm queue={queue} busy={busy} onSetWarn={onSetWarn} />
    </>
  )
}
