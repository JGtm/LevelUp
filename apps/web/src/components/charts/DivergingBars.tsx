/**
 * DivergingBars — des barres qui partent d'un axe central : à droite ce qui dépasse la référence, à
 * gauche ce qui reste en dessous. `DivergingTrack` en est une seule piste, sans libellé, pour une cellule
 * de tableau. Chaque piste est focusable, nommée pour le lecteur d'écran et lue au survol par `title`.
 *
 * DOM et CSS, pas ECharts : le composant ne calcule rien, l'écart et la borne de l'échelle arrivent de
 * l'appelant. Marques à angle droit.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'

interface TrackProps {
  /** Écart signé ; positif à droite de l'axe. */
  value: number
  /** Borne de l'échelle : un écart de cette valeur remplit la demi-piste. */
  max: number
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
  positiveToken?: SemanticToken
  negativeToken?: SemanticToken
  testId?: string
}

export function DivergingTrack({
  value,
  max,
  tooltip,
  positiveToken = 'outcome-win',
  negativeToken = 'outcome-loss',
  testId,
}: TrackProps) {
  const fill = Math.min(50, (Math.abs(value) / max) * 50)
  const positive = value >= 0
  return (
    <div
      className="relative h-4 w-full min-w-24"
      tabIndex={0}
      role="img"
      aria-label={tooltip}
      title={tooltip}
      data-testid={testId}
      data-side={positive ? 'positive' : 'negative'}
    >
      <div className="absolute inset-0 bg-muted" />
      <div
        className="absolute inset-y-0"
        style={{
          width: `${fill}%`,
          [positive ? 'left' : 'right']: '50%',
          backgroundColor: tokenCssVar(positive ? positiveToken : negativeToken),
        }}
        aria-hidden
      />
      <div className="absolute inset-y-0 left-1/2 border-l border-muted-foreground" aria-hidden />
    </div>
  )
}

export interface DivergingBarData {
  key: string
  label: string
  value: number
  valueText: string
  /** Texte discret à gauche du libellé (nombre de matchs). */
  sideText?: string
  tooltip: string
}

interface BarsProps {
  rows: DivergingBarData[]
  max: number
  ariaLabel: string
  positiveToken?: SemanticToken
  negativeToken?: SemanticToken
}

export function DivergingBars({ rows, max, ariaLabel, positiveToken, negativeToken }: BarsProps) {
  return (
    <ul aria-label={ariaLabel} className="space-y-2">
      {rows.map((r) => (
        <li key={r.key} className="grid grid-cols-[minmax(7rem,12rem)_3rem_1fr_4.5rem] items-center gap-x-3">
          <span className="truncate text-sm text-foreground">{r.label}</span>
          <span className="text-right text-xs tabular-nums text-muted-foreground">{r.sideText}</span>
          <DivergingTrack
            value={r.value}
            max={max}
            tooltip={r.tooltip}
            positiveToken={positiveToken}
            negativeToken={negativeToken}
            testId={`diverging-${r.key}`}
          />
          <span className="text-right text-sm tabular-nums text-foreground">{r.valueText}</span>
        </li>
      ))}
    </ul>
  )
}
