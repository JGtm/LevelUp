/**
 * SquadPrecisionBlock — le bloc « Précision » de l'Escouade : une fiche par joueur, côte à côte (la coquille des
 * fiches de médailles, `SquadPlayerSheet`, à l'encre du joueur). Chaque fiche porte « Toutes armes » (« N matchs · X
 * tirs » dessous) puis une ligne par rôle d'arme, dépliable sur ses armes ; rôles et armes sont sur la même ligne
 * dans toutes les fiches, grisés quand le joueur ne les a pas utilisés. Déplier un rôle le déplie dans toutes les
 * fiches. Le tri et le contexte de période sont au-dessus des fiches, une seule légende dessous.
 *
 * Les données arrivent par la réponse de la page (`precision`), jamais par une requête propre au bloc. Les fiches
 * s'empilent en largeur étroite.
 */
import { useMemo, useState, type CSSProperties } from 'react'
import { PrecisionCard } from '@/components/precision/PrecisionBlock'
import { PrecisionRowList } from '@/components/precision/PrecisionRowList'
import { PrecisionSortControl } from '@/components/precision/PrecisionSortControl'
import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { toggleExpanded } from '@/components/precision/precisionRoles.logic'
import type { SquadPrecision } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import { SquadPlayerSheet, SquadSheetAvatar } from './SquadPlayerSheet'
import { squadPrecisionColumns, squadPrecisionContext, squadPrecisionZonesCapable } from './squadPrecision.logic'

/** Colonnes égales des fiches, sur la largeur de la page : une seule en dessous du seuil « sm », deux dessous « xl », une par joueur (4 au plus) au-delà. */
const SHEETS_GRID_CLASS =
  'grid grid-cols-1 gap-4 @grille-sm/page:grid-cols-2 @grille-xl/page:[grid-template-columns:repeat(var(--sheets),minmax(0,1fr))]'

interface SquadPrecisionBlockProps {
  precision: SquadPrecision | null | undefined
  /** Ordre de l'escouade : joueur principal d'abord, puis les coéquipiers ; le premier range les lignes de tous. */
  playerOrder: readonly string[]
  /** Encre d'un joueur, palette de la page (`useSquadPlayerPalette`). */
  inkOf: (player: string) => string
  /** Emblème d'un joueur quand la page le connaît ; sinon l'initiale à l'encre du joueur. */
  emblemOf?: (player: string) => string | undefined
  locale: Locale
}

export function SquadPrecisionBlock({ precision, playerOrder, inkOf, emblemOf, locale }: SquadPrecisionBlockProps) {
  const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
  const [expanded, setExpanded] = useState<ReadonlySet<string>>(new Set())
  const filterContext = useSquadFilterStore((s) => s.filterContext)
  const columns = useMemo(
    () => squadPrecisionColumns(precision, playerOrder, { sort, expanded, locale }),
    [precision, playerOrder, sort, expanded, locale],
  )
  const onToggleGroup = (key: string) => setExpanded((open) => toggleExpanded(open, key))
  return (
    <PrecisionCard
      zonesCapable={squadPrecisionZonesCapable(precision)}
      context={squadPrecisionContext(filterContext, locale)}
      tools={<PrecisionSortControl value={sort} onChange={setSort} />}
      legendRows={columns.flatMap((c) => [c.total, ...c.rows])}
    >
      <div
        className={SHEETS_GRID_CLASS}
        style={{ '--sheets': Math.min(Math.max(columns.length, 2), 4) } as CSSProperties}
        data-testid="squad-precision-sheets"
      >
        {columns.map((column) => {
          const color = inkOf(column.gamertag)
          return (
            <SquadPlayerSheet
              key={column.gamertag}
              testId={`squad-precision-sheet-${column.gamertag}`}
              className="min-w-0"
              color={color}
              name={column.gamertag}
              avatar={<SquadSheetAvatar label={column.gamertag} color={color} emblemUrl={emblemOf?.(column.gamertag)} />}
            >
              <div>
                <PrecisionRowList
                  total={column.total}
                  rows={column.rows}
                  layout="compare"
                  locale={locale}
                  onToggleGroup={onToggleGroup}
                />
              </div>
            </SquadPlayerSheet>
          )
        })}
      </div>
    </PrecisionCard>
  )
}
