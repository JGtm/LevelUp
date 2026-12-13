/**
 * Une ligne du bloc « Précision » : libellé, barre des tirs décomposée par zone, valeur. Rendu seul ;
 * largeurs, textes et infobulles viennent de `precisionBlock.logic.ts` et `precisionBar.logic.ts`.
 *
 * La barre n'a pas le rôle `progressbar` (réservé à `ProgressBar`) : c'est une image nommée par les
 * lignes de l'infobulle de ligne, puis la liste des zones touchées avec leur part (sans souris, c'est le seul accès au détail des zones). Trois infobulles : le libellé et la valeur disent la ligne, un segment
 * dit sa zone, la piste dit le manqué. La ligne grisée n'a ni barre, ni valeur, ni infobulle. Avec
 * `onSelect`, la ligne est un bouton (`aria-pressed`) qui choisit l'arme de la silhouette.
 */
import { useState, type ReactNode } from 'react'

import { useZonePaint } from '@/components/hitzones/useZonePaint'
import { Tooltip } from '@/components/ui/tooltip'
import { tokenCssVar } from '@/lib/accessibility'
import type { Locale } from '@/lib/i18n/locale'

import {
  PRECISION_SEPARATOR_SHADOW,
  precisionBarAriaLabel,
  precisionBarSegments,
  precisionCaption,
  precisionFillStyle,
  precisionMissTip,
  precisionSegmentTip,
  type PrecisionBarSegment,
} from './precisionBar.logic'
import {
  formatPrecisionValue,
  precisionGridClass,
  precisionOffText,
  precisionTooltipLines,
  type PrecisionGridLayout,
  type PrecisionLineRow,
  type PrecisionOffRow,
} from './precisionBlock.logic'

const SUB_CLASS = 'block whitespace-nowrap text-[13px] text-muted-foreground'

function TipLines({ lines }: { lines: readonly string[] }) {
  return (
    <span className="block">
      {lines.map((text) => (
        <span key={text} className="block" data-precision-tip-line="">
          {text}
        </span>
      ))}
    </span>
  )
}

function RowLabel({ label, sub, bold }: { label: string; sub: string; bold: boolean }) {
  return (
    <div className="min-w-0">
      <span className={`block truncate text-[15px] ${bold ? 'font-bold' : 'font-medium'}`} title={label}>
        {label}
      </span>
      <span className={SUB_CLASS}>{sub}</span>
    </div>
  )
}

/** La barre : les segments de zone, chacun avec son infobulle, et la piste (le manqué) avec la sienne. */
function PrecisionBar({
  row,
  total,
  rowLines,
  locale,
}: {
  row: PrecisionLineRow
  total: boolean
  rowLines: readonly string[]
  locale: Locale
}) {
  const paint = useZonePaint()
  const [hovered, setHovered] = useState<PrecisionBarSegment | null>(null)
  const segments = precisionBarSegments(row.line)
  const tip = hovered
    ? hovered.hits != null
      ? precisionSegmentTip(row, hovered, locale)
      : rowLines
    : precisionMissTip(row, locale)
  return (
    <Tooltip className="w-full min-w-0" content={<TipLines lines={tip} />}>
      <div
        role="img"
        aria-label={precisionBarAriaLabel(row.line, rowLines, locale)}
        className={`relative flex w-full overflow-hidden rounded bg-muted animate-precision-reveal motion-reduce:animate-none ${total ? 'h-5' : 'h-4'}`}
        data-testid={`precision-bar-${row.key}`}
        onMouseLeave={() => setHovered(null)}
        onMouseOver={(e) => {
          if (e.target === e.currentTarget) setHovered(null)
        }}
      >
        {segments.map((seg) => (
          <span
            key={seg.kind}
            className="block h-full shrink-0"
            data-segment={seg.kind}
            onMouseEnter={() => setHovered(seg)}
            style={{
              width: `${seg.widthPct}%`,
              ...precisionFillStyle(seg.kind, paint),
              ...(seg.separator ? { boxShadow: PRECISION_SEPARATOR_SHADOW } : {}),
            }}
          />
        ))}
      </div>
    </Tooltip>
  )
}

function RowShell({
  row,
  layout,
  spacing,
  selected,
  onSelect,
  children,
}: {
  row: PrecisionLineRow
  layout: PrecisionGridLayout
  spacing: string
  selected: boolean
  onSelect?: () => void
  children: ReactNode
}) {
  const base = `${precisionGridClass(layout)} w-full min-w-0 ${spacing}`
  if (!onSelect) {
    return (
      <div className={base} data-testid={`precision-row-${row.key}`}>
        {children}
      </div>
    )
  }
  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={onSelect}
      className={`${base} -mx-2 rounded-md px-2 text-start ${selected ? 'bg-accent' : 'hover:bg-muted/50'}`}
      data-testid={`precision-row-${row.key}`}
      data-selected={selected ? 'true' : 'false'}
    >
      {children}
    </button>
  )
}

export function PrecisionBarRow({
  row,
  total,
  layout,
  locale,
  selected = false,
  onSelect,
}: {
  row: PrecisionLineRow
  total: boolean
  layout: PrecisionGridLayout
  locale: Locale
  selected?: boolean
  onSelect?: () => void
}) {
  const lines = precisionTooltipLines(row, locale)
  const caption = precisionCaption(row.line, locale)
  const spacing = total ? 'pt-1 pb-3 mb-1.5 border-b border-border' : 'py-1.5'
  const content = <TipLines lines={lines} />
  return (
    <RowShell row={row} layout={layout} spacing={spacing} selected={selected} onSelect={onSelect}>
      <Tooltip className="w-full min-w-0" content={content}>
        <div className="w-full min-w-0">
          <RowLabel label={row.label} sub={row.sub} bold={total || selected} />
        </div>
      </Tooltip>
      <PrecisionBar row={row} total={total} rowLines={lines} locale={locale} />
      <Tooltip className="w-full min-w-0" content={content}>
        <div className="w-full min-w-0">
          <span
            className={`block font-semibold tabular-nums ${total ? 'text-xl' : 'text-base'}`}
            data-testid={`precision-value-${row.key}`}
          >
            {formatPrecisionValue(row.line, locale)}
          </span>
          {caption && (
            <span className={SUB_CLASS} data-testid={`precision-caption-${row.key}`}>
              {caption.dot && (
                <span
                  aria-hidden="true"
                  data-precision-dot=""
                  className="me-[5px] inline-block size-2 rounded-[2px]"
                  style={{ backgroundColor: tokenCssVar('precision-head') }}
                />
              )}
              {caption.text}
            </span>
          )}
        </div>
      </Tooltip>
    </RowShell>
  )
}

export function PrecisionOffRowView({
  row,
  layout,
  locale,
}: {
  row: PrecisionOffRow
  layout: PrecisionGridLayout
  locale: Locale
}) {
  return (
    <div
      className={`${precisionGridClass(layout)} w-full min-w-0 py-1.5`}
      data-testid={`precision-row-${row.key}`}
      data-off={row.off}
    >
      <div className="min-w-0 opacity-[.45]">
        <span className="block truncate text-[15px] font-medium" title={row.label}>
          {row.label}
        </span>
        <span className={SUB_CLASS}>{row.sub}</span>
      </div>
      <div className="min-w-0 truncate rounded-md border border-dashed border-border px-2 py-1 text-[13px] text-muted-foreground opacity-[.45]">
        {precisionOffText(row.off, locale)}
      </div>
      <div />
    </div>
  )
}
