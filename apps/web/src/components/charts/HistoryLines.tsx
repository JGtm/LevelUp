/**
 * HistoryLines — petits multiples : une courbe par grandeur, toutes sur la même échelle (0 à `max`) et le
 * même axe de temps, un seul axe vertical. Un repère pointillé marque la médiane. Chaque tranche est un
 * point focusable, nommé pour le lecteur d'écran et lu au survol. Une grandeur sans tranche garde sa
 * case, avec le texte vide en pointillé.
 *
 * SVG, pas ECharts : le composant ne calcule rien, positions, libellés et phrases arrivent prêts.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { historyGeometry } from './historyLinesGeometry'

export interface HistoryLinePoint {
  key: string
  /** Place sur l'axe de temps, de 0 à 1. */
  x: number
  value: number
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
}

export interface HistoryLineRow {
  key: string
  label: string
  points: HistoryLinePoint[]
  /** Valeur écrite en tête de case (dernière tranche). */
  valueText: string
}

interface HistoryLinesProps {
  rows: HistoryLineRow[]
  ariaLabel: string
  /** Texte d'une case sans tranche. */
  emptyText: string
  /** Borne haute de l'échelle commune (défaut 100). */
  max?: number
  /** Repère de la médiane (défaut 50). */
  medianAt?: number
  lineToken?: SemanticToken
}

const WIDTH = 160
const HEIGHT = 56

export function HistoryLines({
  rows,
  ariaLabel,
  emptyText,
  max = 100,
  medianAt = 50,
  lineToken = 'chart-series-1',
}: HistoryLinesProps) {
  const line = tokenCssVar(lineToken)
  const neutral = tokenCssVar('zone-neutral')
  const y = (v: number) => historyGeometry.y(v, max, HEIGHT)
  return (
    <ul aria-label={ariaLabel} className="grid grid-cols-2 gap-x-4 gap-y-3 @grille-md/page:grid-cols-3">
      {rows.map((r) => (
        <li key={r.key} data-testid={`history-${r.key}`}>
          <div className="mb-1 flex items-baseline justify-between gap-2 text-sm">
            <span className="truncate font-medium text-foreground">{r.label}</span>
            <span className="tabular-nums text-foreground">{r.valueText}</span>
          </div>
          {r.points.length === 0 ? (
            <EmptyStateNotice title={emptyText} size="compact" className="flex h-14 flex-col items-center justify-center" />
          ) : (
            <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} className="h-14 w-full overflow-visible" role="group" aria-label={r.label}>
              <line
                x1={0}
                x2={WIDTH}
                y1={y(medianAt)}
                y2={y(medianAt)}
                stroke={neutral}
                strokeWidth={1}
                strokeDasharray="3 3"
              />
              <polyline
                points={historyGeometry.polyline(r.points, max, WIDTH, HEIGHT)}
                fill="none"
                stroke={line}
                strokeWidth={1.5}
              />
              {r.points.map((p) => {
                const cx = historyGeometry.x(p.x, WIDTH)
                return (
                  <g key={p.key} tabIndex={0} role="img" aria-label={p.tooltip} data-testid={`history-point-${r.key}-${p.key}`}>
                    <title>{p.tooltip}</title>
                    <circle cx={cx} cy={y(p.value)} r={2.5} fill={line} />
                    <circle cx={cx} cy={y(p.value)} r={8} fill="transparent" />
                  </g>
                )
              })}
            </svg>
          )}
        </li>
      ))}
    </ul>
  )
}
