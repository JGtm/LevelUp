/**
 * PositionRows — une ligne par grandeur, sa position de 0 à 100 sur une piste graduée : un point plein
 * pour la période courante, un anneau pour la période précédente reliée par un trait, et un repère à la
 * médiane (50). Une ligne sans position (pas assez de matchs) garde son libellé et le dit sur sa piste, pas dans
 * la colonne de valeur, trop étroite pour une phrase.
 *
 * DOM et CSS, pas ECharts : le rendu est une liste de pistes alignées en colonnes, chacune focusable et
 * nommée pour le lecteur d'écran ; le survol lit la même phrase par `title`. Le composant ne calcule
 * rien : positions, libellés et phrases arrivent déjà prêts. Pas de variante radar.
 */
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { clampPct } from './barPct'

/** Un repère secondaire sur la piste (un membre d'escouade) : position 0..100 et phrase lue au survol. */
export interface PositionMarker {
  key: string
  position: number
  tooltip: string
}

export interface PositionRowData {
  key: string
  label: string
  /** Position de la période courante, 0..100 ; absente = non classée. */
  position: number | null
  /** Position de la période précédente, 0..100. */
  previous: number | null
  /** Valeur écrite à droite de la piste. */
  valueText: string
  /** Phrase lue au survol et par le lecteur d'écran. */
  tooltip: string
  /** Texte posé après le libellé (marque d'une ligne : « À travailler », « Point fort »). */
  badge?: string
  /** Repères secondaires, un par membre mesuré. */
  markers?: PositionMarker[]
}

interface PositionRowsProps {
  rows: PositionRowData[]
  /** Nom accessible de la liste. */
  ariaLabel: string
  /** Texte d'une ligne non classée. */
  notRankedText: string
  /** Repère de la médiane, en position (défaut 50). */
  medianAt?: number
  max?: number
  pointToken?: SemanticToken
  markerToken?: SemanticToken
  /** Graduations écrites sous les pistes. */
  ticks?: readonly number[]
}

const DEFAULT_TICKS = [0, 25, 50, 75, 100] as const
const GRID = 'grid grid-cols-[minmax(7rem,12rem)_1fr_3rem] items-center gap-x-3'


interface PositionTrackProps {
  row: PositionRowData
  max: number
  medianAt: number
  pointColor: string
  markerColor: string
  /** Texte posé sur la piste d'une ligne non classée. */
  notRankedText: string
}

/** La piste d'une ligne : médiane, période précédente, repères des membres, point courant. */
function PositionTrack({ row, max, medianAt, pointColor, markerColor, notRankedText }: PositionTrackProps) {
  return (
    <div
      className="relative h-6"
      tabIndex={0}
      role="img"
      aria-label={row.tooltip}
      title={row.tooltip}
      data-testid={`position-${row.key}`}
    >
      <div className="absolute inset-x-0 top-1/2 h-2 -translate-y-1/2 rounded bg-muted" />
      {row.position == null && (
        <span
          className="absolute inset-0 flex items-center justify-center truncate px-2 text-xs text-muted-foreground"
          data-testid={`not-ranked-${row.key}`}
        >
          {notRankedText}
        </span>
      )}
      <div
        className="absolute inset-y-0 border-l border-dashed border-muted-foreground"
        style={{ left: clampPct(medianAt, max) }}
        aria-hidden
      />
      {row.position != null && row.previous != null && (
        <div
          className="absolute top-1/2 h-0.5 -translate-y-1/2 bg-muted-foreground"
          style={{
            left: clampPct(Math.min(row.position, row.previous), max),
            width: `${(Math.abs(row.position - row.previous) / max) * 100}%`,
          }}
          aria-hidden
        />
      )}
      {row.previous != null && (
        <div
          className="absolute top-1/2 h-3 w-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-muted-foreground bg-card"
          style={{ left: clampPct(row.previous, max) }}
          data-testid={`previous-${row.key}`}
          aria-hidden
        />
      )}
      {(row.markers ?? []).map((m) => (
        <div
          key={m.key}
          className="absolute top-1/2 h-2.5 w-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full border border-card"
          style={{ left: clampPct(m.position, max), backgroundColor: markerColor }}
          title={m.tooltip}
          data-testid={`marker-${row.key}-${m.key}`}
        />
      ))}
      {row.position != null && (
        <div
          className="absolute top-1/2 h-4 w-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-card"
          style={{ left: clampPct(row.position, max), backgroundColor: pointColor }}
          data-testid={`point-${row.key}`}
          aria-hidden
        />
      )}
    </div>
  )
}

export function PositionRows({
  rows,
  ariaLabel,
  notRankedText,
  medianAt = 50,
  max = 100,
  pointToken = 'chart-series-1',
  markerToken = 'chart-series-2',
  ticks = DEFAULT_TICKS,
}: PositionRowsProps) {
  const point = tokenCssVar(pointToken)
  const markerColor = tokenCssVar(markerToken)
  return (
    <div>
      <ul aria-label={ariaLabel} className="space-y-2">
        {rows.map((r) => (
          <li key={r.key} className={GRID}>
            <span className="flex min-w-0 items-baseline gap-1.5 text-sm font-medium text-foreground">
              <span className="truncate">{r.label}</span>
              {r.badge && <span className="shrink-0 text-xs font-normal text-muted-foreground">{r.badge}</span>}
            </span>
            <PositionTrack row={r} max={max} medianAt={medianAt} pointColor={point} markerColor={markerColor} notRankedText={notRankedText} />
            <span className="text-right text-sm tabular-nums text-foreground">
              {r.position == null ? null : r.valueText}
            </span>
          </li>
        ))}
      </ul>
      <div className={`${GRID} mt-1`} aria-hidden>
        <span />
        <div className="relative h-4 text-xs tabular-nums text-muted-foreground">
          {ticks.map((t) => (
            <span key={t} className="absolute -translate-x-1/2" style={{ left: clampPct(t, max) }}>
              {t}
            </span>
          ))}
        </div>
        <span />
      </div>
    </div>
  )
}
