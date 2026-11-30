/**
 * Replay3DJobsTables — les quatre listes de la section « Rejeu 3D » : la préparation en cours, la file ordonnée, les
 * échecs récents et les derniers rejeux prêts. Une liste vide est un bloc pointillé qui dit ce qu'elle contiendra.
 * Les gestes (annuler, retirer, générer maintenant, réessayer) partent par `onCommand` ; `busy` les désactive pendant
 * qu'une commande est en vol. Aucune bordure de couleur : le statut se lit au texte et au jeton de couleur du texte.
 */
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import type { Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { jobRefOf, type Replay3DJobCommand } from '@/features/_shared/replay3d/jobs'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { AdminTable, AdminTd, AdminTh, AdminTr } from '../components/AdminTable'
import { adminAbsoluteTime, adminRelativeTime, formatDurationMs } from '../format'
import { useAdminLocale, useAdminT, type TAdmin } from '../useAdminText'
import { MatchCell } from './MatchCell'
import { ProgressBar } from './ProgressBar'
import { canPromote, clockTimeOf, qualityKey, waitLabelOf } from './replay3dJobsLogic'

interface TableProps {
  state: Replay3DDesktopState
  busy: boolean
  onCommand: (cmd: Replay3DJobCommand) => void
}

/** Un bloc pointillé pour une liste vide : titre et description de la liste. */
function EmptyList({ tA, name }: { tA: TAdmin; name: 'active' | 'queue' | 'failures' | 'recent' }) {
  return (
    <EmptyStateNotice
      size="compact"
      title={tA(`admin.tasks.r3d.${name}_empty_title`)}
      description={tA(`admin.tasks.r3d.${name}_empty_desc`)}
    />
  )
}

function Cell({ iso }: { iso: string }) {
  const locale = useAdminLocale()
  return (
    <span title={adminAbsoluteTime(iso, locale)} className="text-xs text-muted-foreground">
      {adminRelativeTime(iso, locale)}
    </span>
  )
}

export function ActiveTable({ state, busy, onCommand }: TableProps) {
  const tA = useAdminT()
  const a = state.active
  if (!a) return <EmptyList tA={tA} name="active" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh>{tA('admin.tasks.r3d.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_quality')}</AdminTh>
          <AdminTh className="w-1/4">{tA('admin.tasks.r3d.col_progress')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_started')}</AdminTh>
          <AdminTh className="text-right">{tA('admin.tasks.r3d.col_actions')}</AdminTh>
        </>
      }
    >
      <AdminTr>
        <AdminTd>
          <MatchCell match={a.match} />
        </AdminTd>
        <AdminTd>{tA(qualityKey(a.quality))}</AdminTd>
        <AdminTd>
          <div className="space-y-1">
            <ProgressBar progress={a.step === 'building' ? a.progress : null} label={a.message} />
            <div className="text-xs text-muted-foreground">{a.message}</div>
          </div>
        </AdminTd>
        <AdminTd>
          <Cell iso={a.started_at} />
        </AdminTd>
        <AdminTd className="text-right">
          <Button
            size="sm"
            variant="outline"
            disabled={busy}
            onClick={() => onCommand({ kind: 'cancel', job: jobRefOf(a.match, a.quality) })}
          >
            {tA('admin.tasks.r3d.action_cancel')}
          </Button>
        </AdminTd>
      </AdminTr>
    </AdminTable>
  )
}

export function QueueTable({ state, busy, onCommand }: TableProps) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  if (state.queue.length === 0) return <EmptyList tA={tA} name="queue" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh className="w-16">{tA('admin.tasks.r3d.col_rank')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_quality')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_origin')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_wait')}</AdminTh>
          <AdminTh className="text-right">{tA('admin.tasks.r3d.col_actions')}</AdminTh>
        </>
      }
    >
      {state.queue.map((q) => {
        const wait = waitLabelOf(q)
        const ref = jobRefOf(q.match, q.quality)
        return (
          <AdminTr key={`${q.match.match_id}/${q.quality}`}>
            <AdminTd className="font-mono text-xs tabular-nums text-muted-foreground">{q.position}</AdminTd>
            <AdminTd>
              <MatchCell match={q.match} />
            </AdminTd>
            <AdminTd>{tA(qualityKey(q.quality))}</AdminTd>
            <AdminTd className="text-xs text-muted-foreground">
              {tA(q.requested ? 'admin.tasks.r3d.origin_requested' : 'admin.tasks.r3d.origin_auto')}
            </AdminTd>
            <AdminTd className="text-xs text-muted-foreground">
              {wait ? `${tA(wait.key)}${wait.at ? ` ${clockTimeOf(wait.at, locale)}` : ''}` : ''}
            </AdminTd>
            <AdminTd className="text-right">
              <div className="flex justify-end gap-2">
                {canPromote(q) && (
                  <Button size="sm" disabled={busy} onClick={() => onCommand({ kind: 'promote', job: ref })}>
                    {tA('admin.tasks.r3d.action_generate_now')}
                  </Button>
                )}
                <Button size="sm" variant="outline" disabled={busy} onClick={() => onCommand({ kind: 'cancel', job: ref })}>
                  {tA('admin.tasks.r3d.action_remove')}
                </Button>
              </div>
            </AdminTd>
          </AdminTr>
        )
      })}
    </AdminTable>
  )
}

export function FailuresTable({ state, busy, onCommand }: TableProps) {
  const tA = useAdminT()
  if (state.failures.length === 0) return <EmptyList tA={tA} name="failures" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh>{tA('admin.tasks.r3d.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_quality')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_cause')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_when')}</AdminTh>
          <AdminTh className="text-right">{tA('admin.tasks.r3d.col_actions')}</AdminTh>
        </>
      }
    >
      {state.failures.map((f) => (
        <AdminTr key={`${f.match.match_id}/${f.quality}`}>
          <AdminTd>
            <MatchCell match={f.match} />
          </AdminTd>
          <AdminTd>{tA(qualityKey(f.quality))}</AdminTd>
          <AdminTd>
            <span className="text-xs" style={{ color: tokenCssVar('destructive') }}>
              {f.message}
            </span>
          </AdminTd>
          <AdminTd>
            <Cell iso={f.failed_at} />
          </AdminTd>
          <AdminTd className="text-right">
            {f.retryable ? (
              <Button
                size="sm"
                variant="outline"
                disabled={busy}
                onClick={() => onCommand({ kind: 'retry', job: jobRefOf(f.match, f.quality) })}
              >
                {tA('admin.tasks.r3d.action_retry')}
              </Button>
            ) : null}
          </AdminTd>
        </AdminTr>
      ))}
    </AdminTable>
  )
}

export function RecentTable({ state }: Pick<TableProps, 'state'>) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  if (state.recent.length === 0) return <EmptyList tA={tA} name="recent" />
  return (
    <AdminTable
      head={
        <>
          <AdminTh>{tA('admin.tasks.r3d.col_match')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_quality')}</AdminTh>
          <AdminTh>{tA('admin.tasks.r3d.col_when')}</AdminTh>
          <AdminTh className="text-right">{tA('admin.tasks.r3d.col_duration')}</AdminTh>
        </>
      }
    >
      {state.recent.map((r) => (
        <AdminTr key={`${r.match.match_id}/${r.quality}`}>
          <AdminTd>
            <MatchCell match={r.match} />
          </AdminTd>
          <AdminTd>{tA(qualityKey(r.quality))}</AdminTd>
          <AdminTd>
            <Cell iso={r.finished_at} />
          </AdminTd>
          <AdminTd className="text-right font-mono text-xs tabular-nums text-muted-foreground">
            {r.duration_ms > 0 ? formatDurationMs(r.duration_ms, locale) : '—'}
          </AdminTd>
        </AdminTr>
      ))}
    </AdminTable>
  )
}
