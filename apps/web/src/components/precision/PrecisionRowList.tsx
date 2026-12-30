/**
 * Liste de lignes du bloc « Précision » : la ligne de tête (« Toutes armes », un rôle filtré) puis les lignes, chacune
 * suivie, quand elle est dépliée, de ses lignes en retrait. Posée par `PrecisionBlock` et, une fois par joueur, par
 * l'Escouade. Elle est le conteneur `precision-rows` dont la largeur décide la disposition des lignes.
 */
import type { Locale } from '@/lib/i18n/locale'

import type { PrecisionGridLayout, PrecisionLineRow, PrecisionRow } from './precisionBlock.logic'
import { PrecisionBarRow, PrecisionOffRowView } from './PrecisionRow'

/** Clé de la ligne « Toutes armes », choisie tant que la page n'a pas désigné d'arme. */
export const PRECISION_TOTAL_KEY = 'total'

interface TreeProps {
  layout: PrecisionGridLayout
  locale: Locale
  selectedKey: string
  onSelect?: (key: string) => void
  onToggleGroup?: (key: string) => void
}

function RowTree({ row, ...rest }: TreeProps & { row: PrecisionRow }) {
  const { layout, locale, selectedKey, onSelect, onToggleGroup } = rest
  if (row.off) return <PrecisionOffRowView row={row} layout={layout} locale={locale} />
  return (
    <>
      <PrecisionBarRow
        row={row}
        total={false}
        layout={layout}
        locale={locale}
        selected={selectedKey === row.key}
        onSelect={onSelect && (() => onSelect(row.key))}
        onToggleGroup={onToggleGroup && (() => onToggleGroup(row.key))}
      />
      {row.group?.expanded && row.group.children.map((child) => <RowTree key={child.key} row={child} {...rest} />)}
    </>
  )
}

export function PrecisionRowList({
  total,
  rows,
  layout = 'full',
  locale,
  selectedKey = PRECISION_TOTAL_KEY,
  onSelect,
  onToggleGroup,
}: {
  total?: PrecisionLineRow | null
  rows: readonly PrecisionRow[]
  layout?: PrecisionGridLayout
  locale: Locale
  selectedKey?: string
  onSelect?: (key: string) => void
  /** Ouvre ou ferme une ligne dépliable (`row.group`) ; sans lui, ses chevrons ne font rien. */
  onToggleGroup?: (key: string) => void
}) {
  return (
    <div className="@container/precision-rows w-full min-w-0">
      {total && (
        <PrecisionBarRow
          row={total}
          total
          layout={layout}
          locale={locale}
          selected={selectedKey === total.key}
          onSelect={onSelect && (() => onSelect(total.key))}
        />
      )}
      {rows.map((row) => (
        <RowTree
          key={row.key}
          row={row}
          layout={layout}
          locale={locale}
          selectedKey={selectedKey}
          onSelect={onSelect}
          onToggleGroup={onToggleGroup}
        />
      ))}
    </div>
  )
}
