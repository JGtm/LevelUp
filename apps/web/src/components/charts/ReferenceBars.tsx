/**
 * ReferenceBars — des barres horizontales sur une échelle commune, chacune pouvant porter un repère de
 * référence : la valeur du joueur face à celle des autres joueurs, ou des gains par composante (sans
 * repère). Chaque barre est focusable, nommée pour le lecteur d'écran et lue au survol par `title`.
 *
 * DOM et CSS, pas ECharts : le composant ne calcule rien, les valeurs mises en forme et la borne de
 * l'échelle arrivent de l'appelant. Marques à angle droit.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { clampPct } from './barPct'

export interface ReferenceBarData {
  key: string
  label: string
  value: number
  /** Repère posé sur la piste (valeur des autres joueurs) ; absent = pas de repère. */
  reference?: number | null
  valueText: string
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
}

interface ReferenceBarsProps {
  rows: ReferenceBarData[]
  /** Borne haute de l'échelle commune ; la barre pleine vaut cette valeur. */
  max: number
  ariaLabel: string
  /** Masque la colonne des libellés quand le titre de la carte les porte déjà. */
  hideLabels?: boolean
  barToken?: SemanticToken
  referenceToken?: SemanticToken
  /** Traits verticaux communs à toutes les barres (seuils de niveaux) ; une valeur hors échelle n'est pas tracée. */
  thresholds?: number[]
  thresholdToken?: SemanticToken
}


export function ReferenceBars({
  rows,
  max,
  ariaLabel,
  hideLabels = false,
  barToken = 'chart-series-1',
  referenceToken = 'chart-series-2',
  thresholds = [],
  thresholdToken = 'zone-neutral',
}: ReferenceBarsProps) {
  const bar = tokenCssVar(barToken)
  const mark = tokenCssVar(referenceToken)
  const line = tokenCssVar(thresholdToken)
  const drawn = thresholds.filter((v) => v > 0 && v <= max)
  const columns = hideLabels ? 'grid-cols-[1fr_5rem]' : 'grid-cols-[minmax(7rem,12rem)_1fr_5rem]'
  return (
    <ul aria-label={ariaLabel} className="space-y-2">
      {rows.map((r) => (
        <li key={r.key} className={`grid ${columns} items-center gap-x-3`}>
          {!hideLabels && <span className="truncate text-sm text-foreground">{r.label}</span>}
          <div
            className="relative h-6"
            tabIndex={0}
            role="img"
            aria-label={r.tooltip}
            title={r.tooltip}
            data-testid={`bar-${r.key}`}
          >
            <div className="absolute inset-0 bg-muted" />
            <div
              className="absolute inset-y-0 left-0"
              style={{ width: clampPct(r.value, max), backgroundColor: bar }}
              data-testid={`fill-${r.key}`}
              aria-hidden
            />
            {drawn.map((v) => (
              <div
                key={v}
                className="absolute inset-y-0 w-px"
                style={{ left: clampPct(v, max), backgroundColor: line }}
                data-testid={`threshold-${r.key}-${v}`}
                aria-hidden
              />
            ))}
            {r.reference != null && (
              <div
                className="absolute -inset-y-0.5 w-[3px] -translate-x-1/2"
                style={{ left: clampPct(r.reference, max), backgroundColor: mark }}
                data-testid={`reference-${r.key}`}
                aria-hidden
              />
            )}
          </div>
          <span className="text-right text-sm tabular-nums text-foreground">{r.valueText}</span>
        </li>
      ))}
    </ul>
  )
}
