/**
 * ClipJobsTables — les deux listes de la section « Clips » : les clips que la file tient (en cours avec leur
 * progression, en attente avec leur position, en pause avec leur motif) et les derniers terminés (prêts, en échec,
 * annulés). Une liste vide est un bloc pointillé qui dit ce qu'elle contiendra. « Annuler » retire un clip de la file ou
 * abandonne son rendu ; `busy` le désactive pendant qu'une commande est en vol.
 */
import { Link } from '@tanstack/react-router'

import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import type { ClipJobView, ClipQueueState } from '@/features/_shared/clips/types'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { formatBytes } from '@/lib/formatters/bytes'

import { AdminTable, AdminTd, AdminTh, AdminTr } from '../components/AdminTable'
import { StatusBadge } from '../components/StatusBadge'
import { adminAbsoluteTime, adminRelativeTime } from '../format'
import { useAdminLocale, useAdminT, type TAdmin } from '../useAdminText'
import { clipBadgeOf, finishedJobsOf, isCancellable, momentSecondsOf, queueDetailOf, queuedJobsOf, replayClockOf } from './clipJobsLogic'
import { ProgressBar } from './ProgressBar'

interface TableProps {
  queue: ClipQueueState
  busy: boolean
  onCancel: (jobId: string) => void
}

const SHORT_ID_LENGTH = 8

function EmptyList({ tA, name }: { tA: TAdmin; name: 'queue' | 'done' }) {
  return (
    <EmptyStateNotice
      size="compact"
      title={tA(`admin.tasks.clips.${name}_empty_title`)}
      description={tA(`admin.tasks.clips.${name}_empty_desc`)}
    />
  )
}

function Cell({ iso }: { iso: string | undefined }) {
  const locale = useAdminLocale()
  return (
    <span title={iso ? adminAbsoluteTime(iso, locale) : undefined} className="text-xs text-muted-foreground">
      {adminRelativeTime(iso, locale)}
    </span>
  )
}

function StateCell({ job }: { job: ClipJobView }) {
  const tA = useAdminT()
  const badge = clipBadgeOf(job.state)
  return <StatusBadge status={badge.status} label={badge.labelKey ? tA(badge.labelKey) : undefined} />
}

/** Le match du clip : son identifiant court, qui ouvre le rejeu en 3D par le joueur qui a demandé le clip. */
function MatchCell({ job }: { job: ClipJobView }) {
  const tA = useAdminT()
  return (
    <Link
      to="/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay"
      params={{ titleSlug: job.title_slug, playerSlug: job.player_slug, matchId: job.match_id }}
      search={{ view: '3d' as const }}
      title={tA('admin.tasks.r3d.open_3d')}
      className="font-mono text-xs text-foreground hover:underline"
    >
      {job.match_id.slice(0, SHORT_ID_LENGTH)}
    </Link>
  )
}

/** Le moment du clip : l'instant du rejeu où il commence, et sa durée. */
function MomentCell({ job }: { job: ClipJobView }) {
  return (
    <span className="font-mono text-xs tabular-nums text-muted-foreground">
      {replayClockOf(job.start_replay_ms)} · {momentSecondsOf(job)} s
    </span>
  )
}

export function ClipQueueTable({ queue, busy, onCancel }: TableProps) {
  const tA = useAdminT()
  const jobs = queuedJobsOf(queue)
  if (jobs.length === 0) return <EmptyList tA={tA} name="queue" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh>{tA('admin.tasks.clips.col_state')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_moment')}</AdminTh>
          <AdminTh className="w-1/4">{tA('admin.tasks.clips.col_detail')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_requested')}</AdminTh>
          <AdminTh className="text-right">{tA('admin.tasks.clips.col_actions')}</AdminTh>
        </>
      }
    >
      {jobs.map((job) => {
        const detail = queueDetailOf(job, queue.block.message)
        return (
          <AdminTr key={job.id}>
            <AdminTd>
              <StateCell job={job} />
            </AdminTd>
            <AdminTd>
              <MatchCell job={job} />
            </AdminTd>
            <AdminTd>
              <MomentCell job={job} />
            </AdminTd>
            <AdminTd>
              {detail.kind === 'progress' && (
                <div className="space-y-1">
                  <ProgressBar progress={detail.percent / 100} label={`${detail.percent} %`} />
                  <div className="text-xs tabular-nums text-muted-foreground">{detail.percent} %</div>
                </div>
              )}
              {detail.kind === 'position' && (
                <span className="text-xs tabular-nums text-muted-foreground">
                  {tA('admin.tasks.clips.detail_position')} {detail.position}
                </span>
              )}
              {detail.kind === 'reason' && <span className="text-xs text-muted-foreground">{detail.message}</span>}
            </AdminTd>
            <AdminTd>
              <Cell iso={job.requested_at} />
            </AdminTd>
            <AdminTd className="text-right">
              {isCancellable(job) && (
                <Button size="sm" variant="outline" disabled={busy} onClick={() => onCancel(job.id)}>
                  {tA('admin.tasks.clips.action_cancel')}
                </Button>
              )}
            </AdminTd>
          </AdminTr>
        )
      })}
    </AdminTable>
  )
}

export function ClipFinishedTable({ queue }: Pick<TableProps, 'queue'>) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  const jobs = finishedJobsOf(queue)
  if (jobs.length === 0) return <EmptyList tA={tA} name="done" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh>{tA('admin.tasks.clips.col_state')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_moment')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_detail')}</AdminTh>
          <AdminTh>{tA('admin.tasks.clips.col_finished')}</AdminTh>
        </>
      }
    >
      {jobs.map((job) => (
        <AdminTr key={job.id}>
          <AdminTd>
            <StateCell job={job} />
          </AdminTd>
          <AdminTd>
            <MatchCell job={job} />
          </AdminTd>
          <AdminTd>
            <MomentCell job={job} />
          </AdminTd>
          <AdminTd>
            {job.state === 'failed' && job.message && (
              <span className="text-xs" style={{ color: tokenCssVar('destructive') }}>
                {job.message}
              </span>
            )}
            {job.state === 'ready' && job.size_bytes !== undefined && (
              <span className="text-xs tabular-nums text-muted-foreground">{formatBytes(job.size_bytes, locale)}</span>
            )}
          </AdminTd>
          <AdminTd>
            <Cell iso={job.finished_at} />
          </AdminTd>
        </AdminTr>
      ))}
    </AdminTable>
  )
}
