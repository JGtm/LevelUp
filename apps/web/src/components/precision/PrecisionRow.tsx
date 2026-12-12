/**
 * Une ligne du bloc « Précision » : libellé, barre des tirs, valeur. Rendu seul ; largeurs, textes et
 * infobulle viennent de `precisionBlock.logic.ts`.
 *
 * La barre n'a pas le rôle `progressbar` (réservé à `ProgressBar`) : c'est une image nommée par les
 * lignes de son infobulle. La ligne grisée n'a ni barre, ni valeur, ni infobulle.
 */
import { Tooltip } from '@/components/ui/tooltip'
import { tokenCssVar } from '@/lib/accessibility'
import type { Locale } from '@/lib/i18n/locale'

import {
  PRECISION_SEGMENT_TOKEN,
  formatPrecisionValue,
  precisionBarSegments,
  precisionCaption,
  precisionGridClass,
  precisionOffText,
  precisionTooltipLines,
  type PrecisionGridLayout,
  type PrecisionLineRow,
  type PrecisionOffRow,
} from './precisionBlock.logic'

const SUB_CLASS = 'block whitespace-nowrap text-[13px] text-muted-foreground'

function RowLabel({ label, sub, total }: { label: string; sub: string; total: boolean }) {
  return (
    <div className="min-w-0">
      <span className={`block truncate text-[15px] ${total ? 'font-bold' : 'font-medium'}`} title={label}>
        {label}
      </span>
      <span className={SUB_CLASS}>{sub}</span>
    </div>
  )
}

export function PrecisionBarRow({
  row,
  total,
  layout,
  locale,
}: {
  row: PrecisionLineRow
  total: boolean
  layout: PrecisionGridLayout
  locale: Locale
}) {
  const lines = precisionTooltipLines(row, locale)
  const caption = precisionCaption(row.line, locale)
  const spacing = total ? 'pt-1 pb-3 mb-1.5 border-b border-border' : 'py-1.5'
  return (
    <Tooltip
      className="w-full"
      content={
        <span className="block">
          {lines.map((text) => (
            <span key={text} className="block" data-precision-tip-line="">
              {text}
            </span>
          ))}
        </span>
      }
    >
      <div className={`${precisionGridClass(layout)} w-full min-w-0 ${spacing}`} data-testid={`precision-row-${row.key}`}>
        <RowLabel label={row.label} sub={row.sub} total={total} />
        <div
          role="img"
          aria-label={lines.join('. ')}
          className={`relative flex overflow-hidden rounded bg-muted animate-precision-reveal motion-reduce:animate-none ${total ? 'h-5' : 'h-3.5'}`}
          data-testid={`precision-bar-${row.key}`}
        >
          {precisionBarSegments(row.line).map((seg) => (
            <span
              key={seg.kind}
              className="block h-full"
              data-segment={seg.kind}
              style={{ width: `${seg.widthPct}%`, backgroundColor: tokenCssVar(PRECISION_SEGMENT_TOKEN[seg.kind]) }}
            />
          ))}
        </div>
        <div className="min-w-0">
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
      </div>
    </Tooltip>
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
