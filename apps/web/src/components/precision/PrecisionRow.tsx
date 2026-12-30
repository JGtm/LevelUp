/**
 * Une ligne du bloc « Précision » : libellé, barre des tirs décomposée par zone, valeur. Rendu seul ;
 * largeurs, textes et infobulles viennent de `precisionBlock.logic.ts` et `precisionBar.logic.ts`.
 *
 * La barre n'a pas le rôle `progressbar` (réservé à `ProgressBar`) : c'est une image nommée par les
 * lignes de l'infobulle de ligne, puis la liste des zones touchées avec leur part (sans souris, c'est le seul accès au détail des zones). Trois infobulles : le libellé et la valeur disent la ligne, un segment
 * dit sa zone, la piste dit le manqué. La ligne grisée n'a ni barre, ni valeur, ni infobulle. Avec
 * `onSelect`, la ligne est un bouton (`aria-pressed`) qui choisit l'arme de la silhouette ; sur une ligne dépliable,
 * c'est son bouton à chevron qui choisit le rôle en même temps qu'il le déplie ou le replie.
 */
import { ChevronRightIcon } from '@/components/icons/lucide'
import { useState, type ReactNode } from 'react'

import { useZonePaint } from '@/components/hitzones/useZonePaint'
import { Tooltip } from '@/components/ui/tooltip'
import { tokenCssVar } from '@/lib/accessibility'
import { fragClassCssVar, type FragClassKey } from '@/lib/accessibility/scales/fragClass'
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
import { precisionClassLabel } from './precisionClass.logic'
import {
  PRECISION_BAR_CELL,
  PRECISION_VALUE_CELL,
  PRECISION_VALUE_CONTENT,
  formatPrecisionValue,
  precisionGridClass,
  precisionOffText,
  precisionTooltipLines,
  type PrecisionGridLayout,
  type PrecisionLineRow,
  type PrecisionOffRow,
} from './precisionBlock.logic'

const SUB_CLASS = 'block text-[13px] text-muted-foreground'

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

/** Pastille de la classe d'arme : un nom accessible, la couleur ne porte pas seule l'information. */
export function ClassSwatch({ weaponClass, locale }: { weaponClass: FragClassKey; locale: Locale }) {
  const label = precisionClassLabel(weaponClass, locale)
  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      data-class-swatch={weaponClass}
      className="me-1.5 inline-block size-2.5 shrink-0 rounded-[2px] align-baseline"
      style={{ backgroundColor: fragClassCssVar(weaponClass) }}
    />
  )
}

function RowLabel({ row, bold, locale }: { row: PrecisionLineRow; bold: boolean; locale: Locale }) {
  const swatch = !row.weaponClass ? null : <ClassSwatch weaponClass={row.weaponClass} locale={locale} />
  return (
    <div className="min-w-0">
      <span className={`block break-words text-[15px] ${bold ? 'font-bold' : 'font-medium'}`}>
        {swatch}
        {row.label}
      </span>
      <span className={SUB_CLASS}>{row.sub}</span>
    </div>
  )
}

/** Libellé d'une ligne dépliable : un bouton à chevron (`aria-expanded`) qui montre ou cache ses lignes, et la choisit si le bloc se choisit (`pressed`). */
function GroupToggle({
  row,
  locale,
  pressed,
  onToggle,
}: {
  row: PrecisionLineRow
  locale: Locale
  pressed?: boolean
  onToggle?: () => void
}) {
  const expanded = row.group?.expanded === true
  return (
    <button
      type="button"
      aria-expanded={expanded}
      aria-pressed={pressed}
      onClick={onToggle}
      className="flex w-full min-w-0 items-start gap-1 text-start"
      data-testid={`precision-toggle-${row.key}`}
    >
      <ChevronRightIcon
        aria-hidden="true"
        className={`mt-0.5 size-4 shrink-0 transition-transform motion-reduce:transition-none ${expanded ? 'rotate-90' : ''}`}
      />
      <RowLabel row={row} bold={pressed === true} locale={locale} />
    </button>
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
    <Tooltip className={`w-full min-w-0 ${PRECISION_BAR_CELL}`} content={<TipLines lines={tip} />}>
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

/** La grille d'une ligne : un bouton quand elle se choisit d'un clic, un cadre simple sinon (ligne dépliable comprise). */
function RowShell({
  row,
  layout,
  spacing,
  selectable,
  selected,
  onSelect,
  children,
}: {
  row: PrecisionLineRow
  layout: PrecisionGridLayout
  spacing: string
  /** Le bloc se choisit : toutes ses lignes prennent la même marge et le fond de la ligne choisie. */
  selectable: boolean
  selected: boolean
  onSelect?: () => void
  children: ReactNode
}) {
  const base = `${precisionGridClass(layout)} w-full min-w-0 ${spacing}`
  const picked = `${base} -mx-2 rounded-md pe-2 ${row.indent ? 'ps-8' : 'ps-2'} ${selected ? 'bg-accent' : 'hover:bg-muted/50'}`
  if (!onSelect) {
    return (
      <div
        className={selectable ? picked : row.indent ? `${base} ps-6` : base}
        data-testid={`precision-row-${row.key}`}
        data-selected={selectable ? String(selected) : undefined}
      >
        {children}
      </div>
    )
  }
  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={onSelect}
      className={`${picked} text-start`}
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
  onToggleGroup,
}: {
  row: PrecisionLineRow
  total: boolean
  layout: PrecisionGridLayout
  locale: Locale
  selected?: boolean
  onSelect?: () => void
  /** Ouvre ou ferme la ligne dépliable (`row.group`). */
  onToggleGroup?: () => void
}) {
  const lines = precisionTooltipLines(row, locale)
  const caption = precisionCaption(row.line, locale)
  const spacing = total ? 'pt-1 pb-3 mb-1.5 border-b border-border' : 'py-1.5'
  const content = <TipLines lines={lines} />
  const toggleAndSelect = () => {
    onToggleGroup?.()
    onSelect?.()
  }
  return (
    <RowShell
      row={row}
      layout={layout}
      spacing={spacing}
      selectable={onSelect != null}
      selected={selected}
      onSelect={row.group ? undefined : onSelect}
    >
      <Tooltip className="w-full min-w-0" content={content}>
        <div className="w-full min-w-0">
          {row.group ? (
            <GroupToggle row={row} locale={locale} pressed={onSelect ? selected : undefined} onToggle={toggleAndSelect} />
          ) : (
            <RowLabel row={row} bold={total || selected} locale={locale} />
          )}
        </div>
      </Tooltip>
      <PrecisionBar row={row} total={total} rowLines={lines} locale={locale} />
      <Tooltip className={`w-full min-w-0 ${PRECISION_VALUE_CELL}`} content={content}>
        <div className={PRECISION_VALUE_CONTENT}>
          <span
            className={`block font-semibold tabular-nums ${total ? 'text-xl' : 'text-base'}`}
            data-testid={`precision-value-${row.key}`}
          >
            {formatPrecisionValue(row.line, locale)}
          </span>
          {caption && (
            <span className={`${SUB_CLASS} whitespace-nowrap`} data-testid={`precision-caption-${row.key}`}>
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
      className={`${precisionGridClass(layout)} w-full min-w-0 py-1.5 ${row.indent ? 'ps-6' : ''}`}
      data-testid={`precision-row-${row.key}`}
      data-off={row.off}
    >
      <div className="min-w-0 opacity-[.45] @min-[22rem]/precision-rows:col-span-2 @min-[35rem]/precision-rows:col-span-1">
        <span className="block break-words text-[15px] font-medium">{row.label}</span>
        <span className={SUB_CLASS}>{row.sub}</span>
      </div>
      <div
        className={`min-w-0 rounded-md border border-dashed border-border px-2 py-1 text-[13px] text-muted-foreground opacity-[.45] ${PRECISION_BAR_CELL}`}
      >
        {precisionOffText(row.off, locale)}
      </div>
    </div>
  )
}
