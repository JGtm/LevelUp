/**
 * Replay3DJobsSummary — l'en-tête de la section « Rejeu 3D » : les quatre compteurs (en file, en cours, prêts, échecs),
 * la place occupée face au plafond, l'espace libre du disque et l'état des bibliothèques communes.
 */
import type { Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { formatBytes } from '@/lib/formatters/bytes'

import { useAdminLocale, useAdminT } from '../useAdminText'
import { jobCountsOf, libraryShowsServerMessage, libraryStateKey, spaceUsageOf } from './replay3dJobsLogic'

export function Replay3DJobsSummary({ state }: { state: Replay3DDesktopState }) {
  const tA = useAdminT()
  const locale = useAdminLocale()
  const counts = jobCountsOf(state)
  const space = spaceUsageOf(state)
  const cells = [
    ['admin.tasks.r3d.counts_queued', counts.queued],
    ['admin.tasks.r3d.counts_running', counts.running],
    ['admin.tasks.r3d.counts_ready', counts.ready],
    ['admin.tasks.r3d.counts_failed', counts.failed],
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
          {tA('admin.tasks.r3d.space_label')}{' '}
          <span className="font-semibold tabular-nums text-foreground">
            {formatBytes(space.mapsBytes, locale)} / {formatBytes(space.capBytes, locale)}
          </span>
          {space.overCap && (
            <span className="ml-1 text-xs" style={{ color: tokenCssVar('warning') }}>
              ({tA('admin.tasks.r3d.space_over_cap')})
            </span>
          )}
        </span>
        <span>
          {tA('admin.tasks.r3d.free_label')}{' '}
          <span className="font-semibold tabular-nums text-foreground">{formatBytes(space.freeBytes, locale)}</span>
        </span>
        <span>
          {tA('admin.tasks.r3d.libraries_label')}{' '}
          <span className="font-semibold tabular-nums text-foreground">{formatBytes(space.librariesBytes, locale)}</span>
          <span className="ml-1 text-xs">
            ({libraryShowsServerMessage(state.libraries) ? state.libraries.message : tA(libraryStateKey(state.libraries.state))})
          </span>
        </span>
      </div>
    </>
  )
}
