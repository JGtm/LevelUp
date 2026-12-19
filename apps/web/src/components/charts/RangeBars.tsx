/**
 * RangeBars — une ligne par grandeur : un intervalle (bas à haut) sur une échelle commune, avec un repère
 * à la médiane. Libellé précédé d'un visuel facultatif, nombre d'observations à droite. Chaque piste est
 * focusable, nommée pour le lecteur d'écran et lue au survol par `title`.
 *
 * DOM et CSS, pas ECharts : le composant ne calcule rien, valeurs, graduations et phrases arrivent prêtes.
 */
import type { ReactNode } from 'react'
import { clampPct } from './barPct'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'

export interface RangeBarData {
  key: string
  label: string
  /** Visuel posé avant le libellé (pictogramme). */
  leading?: ReactNode
  low: number
  high: number
  median: number
  /** Valeur écrite à droite de la piste (médiane mise en forme). */
  valueText: string
  /** Texte de bout de ligne (nombre d'observations). */
  sideText: string
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
}

interface RangeBarsProps {
  rows: RangeBarData[]
  /** Borne haute de l'échelle commune. */
  max: number
  /** Graduations écrites sous les pistes. */
  ticks: { value: number; label: string }[]
  ariaLabel: string
  rangeToken?: SemanticToken
  medianToken?: SemanticToken
}

const GRID = 'grid grid-cols-[minmax(8rem,14rem)_1fr_4rem_5rem] items-center gap-x-3'


export function RangeBars({
  rows,
  max,
  ticks,
  ariaLabel,
  rangeToken = 'chart-series-1',
  medianToken = 'chart-series-2',
}: RangeBarsProps) {
  const range = tokenCssVar(rangeToken)
  const mark = tokenCssVar(medianToken)
  return (
    <div>
      <ul aria-label={ariaLabel} className="space-y-2">
        {rows.map((r) => (
          <li key={r.key} className={GRID}>
            <span className="flex min-w-0 items-center gap-2 text-sm text-foreground">
              {r.leading}
              <span className="truncate">{r.label}</span>
            </span>
            <div
              className="relative h-6"
              tabIndex={0}
              role="img"
              aria-label={r.tooltip}
              title={r.tooltip}
              data-testid={`range-${r.key}`}
            >
              <div className="absolute inset-x-0 top-1/2 h-2 -translate-y-1/2 bg-muted" />
              <div
                className="absolute top-1/2 h-3 -translate-y-1/2"
                style={{
                  left: clampPct(r.low, max),
                  width: `${(Math.max(0, Math.min(max, r.high) - Math.max(0, r.low)) / max) * 100}%`,
                  backgroundColor: range,
                }}
                data-testid={`range-bar-${r.key}`}
              />
              <div
                className="absolute inset-y-0 w-0.5 -translate-x-1/2"
                style={{ left: clampPct(r.median, max), backgroundColor: mark }}
                data-testid={`range-median-${r.key}`}
                aria-hidden
              />
            </div>
            <span className="text-right text-sm font-medium tabular-nums text-foreground">{r.valueText}</span>
            <span className="text-right text-xs tabular-nums text-muted-foreground">{r.sideText}</span>
          </li>
        ))}
      </ul>
      <div className={`${GRID} mt-1`} aria-hidden>
        <span />
        <div className="relative h-4 text-xs tabular-nums text-muted-foreground">
          {ticks.map((t) => (
            <span key={t.value} className="absolute -translate-x-1/2" style={{ left: clampPct(t.value, max) }}>
              {t.label}
            </span>
          ))}
        </div>
        <span />
        <span />
      </div>
    </div>
  )
}
