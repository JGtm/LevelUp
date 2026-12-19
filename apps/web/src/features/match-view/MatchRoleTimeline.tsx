/**
 * MatchRoleTimelineCard — la carte « MVP / LVP au fil du match » : une grille par joueur et par tranche de
 * 30 secondes, les temps passés dans chaque rôle, et la légende des rôles dessous.
 *
 * Titre neutre + ⓘ (la règle des tranches, et la mention « estimé » quand des dégâts ou une précision
 * estimés ont servi) + graphique + légende : rien d'autre sous la grille. Titre sans la mesure : la carte est
 * absente. Match sans film, ou film qui ne permet pas la mesure : bloc en pointillé de la taille de la grille.
 */
import { useMemo } from 'react'

import { RoleLegend } from '@/components/charts/RoleLegend'
import {
  RoleTimelineGrid,
  type RoleTimelineGridPhase,
  type RoleTimelineGridRow,
} from '@/components/charts/RoleTimelineGrid'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { ROLE_KEYS, formatRoleDuration, type RoleKey } from '@/lib/charts/roles/model'
import { formatClockMMSS } from '@/lib/formatters/duration'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import type { Locale } from '@/lib/i18n/locale'
import type { MatchRoleTimeline, MatchScoreboardRow } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import {
  ROLE_TIMELINE_MIN_HEIGHT_PX,
  buildRoleTimelineModel,
  type RoleGridPlayerModel,
  type RoleTimelineModel,
} from './matchRoleTimeline.logic'

/** Ordre des temps affichés à droite de chaque ligne (« MVP · LVP · aucun »), repris par leur nom accessible. */
const TOTALS_ORDER: readonly RoleKey[] = ['mvp', 'lvp', 'none']

const PHASE_KEYS = [
  ['start', 'match_view.roles.phase_start'],
  ['middle', 'match_view.roles.phase_middle'],
  ['end', 'match_view.roles.phase_end'],
] as const satisfies readonly (readonly [string, MatchViewManifestKey])[]

interface Props {
  /** `role_timeline` de l'onglet du tableau des scores ; absent quand le titre ne sert pas la mesure. */
  block: MatchRoleTimeline | undefined
  /** Le tableau des scores : nom et ordre des joueurs. */
  scoreboard: readonly MatchScoreboardRow[]
}

export function MatchRoleTimelineCard({ block, scoreboard }: Props) {
  const locale = useAppShellStore((s) => s.locale)
  const model = useMemo(() => buildRoleTimelineModel(block, scoreboard), [block, scoreboard])
  if (!model) return null

  const title = formatMessage(matchViewManifest, 'match_view.roles.title', locale)
  const help = (
    <>
      <p>{formatMessage(matchViewManifest, 'match_view.roles.help', locale)}</p>
      {model.kind === 'grid' && model.estimated && (
        <p className="mt-1">{formatMessage(commonManifest, 'common.roles.estimated_note', locale)}</p>
      )}
    </>
  )

  return (
    <SectionCard title={title} label={title} titleAdornment={titleWithInfo(help)}>
      {model.kind === 'grid' ? (
        <GridBody model={model} locale={locale} />
      ) : (
        <EmptyBody reason={model.reason} locale={locale} />
      )}
    </SectionCard>
  )
}

function GridBody({ model, locale }: { model: Extract<RoleTimelineModel, { kind: 'grid' }>; locale: Locale }) {
  const roleLabels = Object.fromEntries(
    ROLE_KEYS.map((k) => [k, formatMessage(commonManifest, `common.roles.${k}`, locale)]),
  ) as Record<RoleKey, string>
  const phases: RoleTimelineGridPhase[] = PHASE_KEYS.map(([key, msg], i) => ({
    key,
    label: formatMessage(matchViewManifest, msg, locale),
    count: model.phaseCounts[i]!,
  }))
  const rows = model.rows.map((r) => toGridRow(r, roleLabels, locale))
  return (
    <>
      <div className="px-3 pb-1 pt-3">
        <RoleTimelineGrid
          rows={rows}
          phases={phases}
          totalsHeader={formatMessage(matchViewManifest, 'match_view.roles.totals', locale)}
          ariaLabel={formatMessage(matchViewManifest, 'match_view.roles.title', locale)}
          minHeightPx={ROLE_TIMELINE_MIN_HEIGHT_PX}
        />
      </div>
      <div className="px-3 pb-3 pt-1">
        <RoleLegend />
      </div>
    </>
  )
}

/** Une ligne de la grille : noms accessibles des cases (joueur, début à fin, rôle) et temps formatés. */
function toGridRow(r: RoleGridPlayerModel, roleLabels: Record<RoleKey, string>, locale: Locale): RoleTimelineGridRow {
  const totals = Object.fromEntries(ROLE_KEYS.map((k) => [k, formatRoleDuration(r.totals[k])])) as Record<RoleKey, string>
  const totalsText = TOTALS_ORDER.map((k) => `${roleLabels[k]} ${totals[k]}`).join(', ')
  return {
    key: r.xuid,
    name: r.gamertag,
    isMe: r.isMe,
    isBot: r.isBot,
    totals,
    totalsAriaLabel: `${r.gamertag} : ${totalsText}`,
    cells: r.cells.map((c) => ({
      key: c.key,
      role: c.role,
      phase: c.phase,
      ariaLabel: c.role
        ? formatMessage(matchViewManifest, 'match_view.roles.cell', locale, {
            joueur: r.gamertag,
            debut: formatClockMMSS(c.startMs),
            fin: formatClockMMSS(c.endMs),
            role: roleLabels[c.role],
          })
        : undefined,
    })),
  }
}

/** Le bloc en pointillé des deux états sans rôle, de la taille de la grille. */
function EmptyBody({ reason, locale }: { reason: 'no_film' | 'unmeasured'; locale: Locale }) {
  const key: MatchViewManifestKey =
    reason === 'no_film' ? 'match_view.roles.empty_no_film' : 'match_view.roles.empty_unmeasured'
  return (
    <div className="px-3 pb-3 pt-3">
      <div
        className="flex items-center justify-center"
        style={{ minHeight: ROLE_TIMELINE_MIN_HEIGHT_PX }}
        data-testid="match-role-timeline-empty"
      >
        <EmptyStateNotice
          title={formatMessage(commonManifest, 'common.charts.empty_title', locale)}
          description={formatMessage(matchViewManifest, key, locale)}
          className="w-full max-w-md"
        />
      </div>
    </div>
  )
}
