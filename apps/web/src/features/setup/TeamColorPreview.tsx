/**
 * TeamColorPreview — aperçu des couleurs d'équipe de l'assistant : une mini-carte (deux salles reliées
 * par un couloir, quatre marqueurs par équipe), puis les pastilles de victoire et de défaite et les
 * quatre pastilles d'escouade. Les couleurs sont des jetons sémantiques (`--ac-*`) : l'aperçu suit la
 * palette et les couleurs d'équipe choisies, sans rien lire des préférences.
 */
import { ColorSwatch } from '@/features/settings/appearance/ColorSwatch'
import { getSettingsText } from '@/features/settings/i18n'
import { tokenCssVar } from '@/lib/accessibility'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

const SQUAD_NUMBERS = [1, 2, 3, 4] as const

type Marker = readonly [x: number, y: number]

const ALLY_MARKERS: readonly Marker[] = [
  [26, 34],
  [58, 28],
  [34, 70],
  [64, 84],
]
const ENEMY_MARKERS: readonly Marker[] = [
  [182, 30],
  [214, 42],
  [190, 76],
  [222, 86],
]

const MARKER_CORE_RADIUS = 6

function TeamMarker({ team, at }: { team: 'ally' | 'enemy'; at: Marker }) {
  const [cx, cy] = at
  const core = tokenCssVar(team === 'ally' ? 'team-ally' : 'team-enemy')
  return (
    <g data-team={team} style={{ fill: core }}>
      {/* Cerne à deux tons, comme les pions du rejeu : bande sombre puis filet clair, noyau d'équipe. */}
      <circle cx={cx} cy={cy} r={MARKER_CORE_RADIUS + 3} style={{ fill: tokenCssVar('marker-outline-band') }} />
      <circle cx={cx} cy={cy} r={MARKER_CORE_RADIUS + 1.5} style={{ fill: tokenCssVar('marker-outline-rim') }} />
      <circle cx={cx} cy={cy} r={MARKER_CORE_RADIUS} />
    </g>
  )
}

export function TeamColorPreview() {
  const locale = useAppShellStore((s) => s.locale)
  const t = getSettingsText(locale)

  return (
    <div className="space-y-3">
      <svg
        viewBox="0 0 248 116"
        role="img"
        aria-label={formatMessage(commonManifest, 'common.setup.preview_map_label', locale)}
        className="w-full rounded-md border border-border bg-background"
      >
        <rect x="8" y="12" width="92" height="92" rx="6" className="fill-muted stroke-border" />
        <rect x="148" y="12" width="92" height="92" rx="6" className="fill-muted stroke-border" />
        <rect x="100" y="48" width="48" height="20" className="fill-muted stroke-border" />
        {ALLY_MARKERS.map((at) => (
          <TeamMarker key={`ally-${at.join('-')}`} team="ally" at={at} />
        ))}
        {ENEMY_MARKERS.map((at) => (
          <TeamMarker key={`enemy-${at.join('-')}`} team="enemy" at={at} />
        ))}
      </svg>
      <div className="flex flex-wrap items-end gap-3">
        <ColorSwatch token="outcome-win" label={t.previewOutcome.win} />
        <ColorSwatch token="outcome-loss" label={t.previewOutcome.loss} />
        {SQUAD_NUMBERS.map((n) => (
          <ColorSwatch
            key={n}
            token={`squad-player-${n}`}
            label={`${t.previewSquadPlayersLabel} ${n}`}
            swatchText={String(n)}
          />
        ))}
      </div>
    </div>
  )
}
