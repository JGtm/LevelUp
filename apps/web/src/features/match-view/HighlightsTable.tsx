/**
 * HighlightsTable — LE TABLEAU DES TEMPS FORTS D'UN MATCH : celui de l'Explorer (mêmes classes d'en-tête, de ligne et
 * de cellule, tri par clic sur l'en-tête), allégé aux colonnes d'un seul match (cf. `highlightsTable.logic`).
 *
 * Colonnes : « Rejeu » (l'icône du rejeu, qui ouvre le rejeu au début du moment avec son joueur suivi), « Moment » (le
 * chrono du match, M:SS comme partout dans le rejeu), « Type », « Joueur », « Clip » (la durée proposée).
 *
 * `extraColumns` : l'emplacement des colonnes des clips (case à cocher en tête, état du clip avant « Joueur », voir
 * `matchClipColumns`), sans refaire le tableau ; `rowClassName` teinte la ligne cochée. Sans clips, rien n'est posé : aucune
 * case, aucune action impossible.
 *
 * Le tri est celui des tableaux simples du dépôt (`useColumnSort` + `SortableTh`, TanStack Table sous le capot) ; les
 * lignes sont celles de la page, toutes chargées d'un coup : un match en compte quelques-unes, aucune pagination.
 */
import { useMemo, type ReactNode } from 'react'

import { SortableTh } from '@/components/ui/sortable-th'
import type { HighlightMoment } from '@/lib/api/types'
import { clipSecondsOf } from '@/lib/highlights/clipDuration'
import { momentClockMs, momentReplayLinkSearch } from '@/lib/highlights/highlightsLogic'
import { useInstantLabels } from '@/lib/highlights/useInstantLabels'
import { formatMessage } from '@/lib/i18n/format'
import { highlightsManifest, type HighlightsManifestKey } from '@/lib/i18n/generated/highlights'
import type { Locale } from '@/lib/i18n/locale'
import { MatchReplayLink } from '@/lib/match-nav/MatchReplayLink'
import { formatClock } from '@/lib/replay/replayLogic'
import { useColumnSort } from '@/lib/table/useColumnSort'

import {
  HIGHLIGHT_SORT_COLUMNS,
  instantExtraColumns,
  orderedColumns,
  type HighlightColumnId,
  type HighlightExtraColumn,
  type HighlightSortKey,
} from './highlightsTable.logic'

const TH_CLASS =
  'px-1.5 py-1 text-left whitespace-nowrap text-3xs font-medium text-muted-foreground border-r border-border last:border-r-0'
const TD_CLASS = 'px-1.5 py-1 whitespace-nowrap border-r border-border last:border-r-0'

/** Les colonnes de chiffres : en-tête et cellules alignés à droite. */
const RIGHT_ALIGNED: ReadonlySet<HighlightColumnId> = new Set(['moment', 'clip'])

/** La classe d'une cellule ou d'un en-tête de colonne ajoutée : les colonnes de chiffres sont alignées à droite. */
function extraClass(base: string, extra: HighlightExtraColumn): string {
  return extra.numeric ? `${base} text-right` : base
}

const HEADER_KEY: Record<HighlightColumnId, HighlightsManifestKey> = {
  replay: 'highlights.col.replay',
  moment: 'highlights.col.moment',
  kind: 'highlights.col.kind',
  player: 'highlights.col.player',
  clip: 'highlights.col.clip',
}

/** L'aide d'en-tête des deux colonnes qui en ont besoin ; les autres se lisent d'elles-mêmes. */
const HINT_KEY: Partial<Record<HighlightColumnId, HighlightsManifestKey>> = {
  moment: 'highlights.col.moment_hint',
  clip: 'highlights.col.clip_hint',
}

export interface HighlightsTableProps {
  moments: readonly HighlightMoment[]
  playerSlug: string
  matchId: string
  /** `header.replay_available` : un rejeu existe pour ce match (porte du lien, avec la capacité `replay` du titre). */
  replayAvailable: boolean
  /** `header.has_replay_3d` : le match s'ouvre en 3D (pastille « 3D » sur l'icône, lien en vue 3D). */
  replay3d: boolean
  locale: Locale
  extraColumns?: readonly HighlightExtraColumn[]
  /** Classe ajoutée à la ligne d'un moment (ligne cochée : fond teinté). */
  rowClassName?: (moment: HighlightMoment) => string | undefined
}

export function HighlightsTable({
  moments, playerSlug, matchId, replayAvailable, replay3d, locale, extraColumns, rowClassName,
}: HighlightsTableProps) {
  const sort = useColumnSort(moments, HIGHLIGHT_SORT_COLUMNS)
  const instantLabels = useInstantLabels()
  const instantColumns = useMemo(() => instantExtraColumns(locale, instantLabels), [locale, instantLabels])
  const columns = orderedColumns([...(extraColumns ?? []), ...instantColumns])
  const text = (key: HighlightsManifestKey, vars?: Record<string, string | number>) =>
    formatMessage(highlightsManifest, key, locale, vars)

  const alignOf = (id: HighlightColumnId) => (RIGHT_ALIGNED.has(id) ? 'text-right' : '')

  const baseCell = (id: HighlightColumnId, m: HighlightMoment): ReactNode => {
    switch (id) {
      case 'replay':
        return (
          <MatchReplayLink
            available={replayAvailable}
            available3D={replay3d}
            matchId={matchId}
            playerSlug={playerSlug}
            label={text('highlights.replay.open', { kind: m.kind_label, clock: formatClock(momentClockMs(m)) })}
            search={momentReplayLinkSearch(m)}
          />
        )
      case 'moment':
        return <span className="font-mono tabular-nums">{formatClock(momentClockMs(m))}</span>
      case 'kind':
        return m.kind_label
      case 'player':
        return m.gamertag ?? <span className="text-muted-foreground">-</span>
      case 'clip':
        return <span className="font-mono tabular-nums">{text('highlights.clip.seconds', { seconds: clipSecondsOf(m) })}</span>
    }
  }

  return (
    <div className="overflow-x-auto rounded-md border border-border">
      <table className="w-full text-xs" aria-label={text('highlights.table.aria')}>
        <thead className="bg-muted border-b">
          <tr>
            {columns.map((c) => {
              if (c.kind === 'extra') {
                return <th key={c.extra.id} title={c.extra.help} className={extraClass(TH_CLASS, c.extra)}>{c.extra.header}</th>
              }
              const label = text(HEADER_KEY[c.id])
              const hint = HINT_KEY[c.id]
              if (c.id === 'replay') {
                return <th key={c.id} className={`${TH_CLASS} text-center`}>{label}</th>
              }
              return (
                <SortableTh
                  key={c.id}
                  label={label}
                  {...sort.header(c.id as HighlightSortKey)}
                  tooltip={hint ? text(hint) : undefined}
                  className={`${TH_CLASS} ${alignOf(c.id)}`}
                />
              )
            })}
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {sort.rows.map((m) => (
            <tr key={m.id} className={`group/row transition-colors hover:bg-primary/10 ${rowClassName?.(m) ?? ''}`.trim()}>
              {columns.map((c) =>
                c.kind === 'extra' ? (
                  <td key={c.extra.id} className={extraClass(TD_CLASS, c.extra)}>{c.extra.cell(m)}</td>
                ) : (
                  <td key={c.id} className={`${TD_CLASS} ${alignOf(c.id)}${c.id === 'replay' ? ' text-center' : ''}`}>
                    {baseCell(c.id, m)}
                  </td>
                ),
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
