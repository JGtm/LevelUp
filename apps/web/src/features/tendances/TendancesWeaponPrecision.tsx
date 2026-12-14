/**
 * TendancesWeaponPrecision — la carte « Précision par arme » : une grille « Précision » puis une
 * grille « Têtes, en part des touches » (absente quand le titre ne fournit pas la tête), sous un
 * intertitre chacune, dans une `SectionCard` posée juste après la matrice.
 *
 * Même mise en page que la matrice : mêmes colonnes (mois puis horizons), même rampe divergente,
 * même marge gauche pour les deux grilles. La couleur dit l'écart avec l'habitude de la ligne ; le
 * nombre écrit est la valeur ; une case vide est hachurée avec un tiret et son infobulle dit pourquoi.
 */
import { useMemo, useState } from 'react'

import { ChartLegend, type ChartLegendItem } from '@/components/charts/ChartLegend'
import { Heatmap2DChart, type HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import { getEChartsThemeColors } from '@/components/charts/_utils'
import { SectionTitle } from '@/components/ui/detail-section'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { resolveToken } from '@/lib/accessibility'
import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { TrendsPageResponse } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { Z_LIMIT } from './tendances.logic'
import { MATRIX_HORIZONS, matrixGridHeight, matrixLeftMargin } from './tendancesMatrix.logic'
import {
  buildWeaponGrids,
  formatWeaponTooltip,
  MIN_WEAPON_MONTH_MATCHES,
  otherWeaponIds,
} from './tendancesWeaponPrecision.logic'
import { precisionRowOfWeapon, weaponOfPrecisionRow, zonesCardShown, zonesWeaponOf } from './tendancesZones.logic'

const VALUE_RANGE: [number, number] = [-Z_LIMIT, Z_LIMIT]
/** Marges de trace communes (hors marge gauche) : haut, bas (axe des colonnes), droite. */
const GRID_MARGINS = { top: 8, bottom: 32, right: 16 } as const

export interface TendancesWeaponPrecisionProps {
  locale: Locale
  data: TrendsPageResponse
  /** Vue de la page : la carte ne se montre qu'en vue Solo. */
  view: 'solo' | 'squad'
  /** L'arme de la carte « Zones touchées » (identifiant vide = « Toutes armes »). */
  zonesWeaponId?: string
  /** Clic sur la ligne d'une arme : la choisit pour la carte « Zones touchées ». Sans carte, les lignes restent inertes. */
  onZonesWeaponChange?: (weaponId: string) => void
}

export function TendancesWeaponPrecision({
  locale,
  data,
  view,
  zonesWeaponId = '',
  onZonesWeaponChange,
}: TendancesWeaponPrecisionProps) {
  const t = getTendancesText(locale)
  const paletteVersion = useColorPaletteVersion()
  // Une arme de « Zones touchées » rangée parmi les autres déplie la liste d'elle-même, une fois par passage.
  const zones = view === 'solo' && zonesCardShown(data.weapon_zones) ? data.weapon_zones : undefined
  const others = useMemo(() => otherWeaponIds(data.weapon_precision), [data.weapon_precision])
  const chosenWeapon = zones ? zonesWeaponOf(zones, zonesWeaponId) : ''
  const chosenHidden = chosenWeapon !== '' && others.includes(chosenWeapon)
  const [expanded, setExpanded] = useState(false)
  const [wasHidden, setWasHidden] = useState(false)
  if (chosenHidden !== wasHidden) {
    setWasHidden(chosenHidden)
    if (chosenHidden) setExpanded(true)
  }
  const grids = useMemo(
    () => (view === 'solo' ? buildWeaponGrids(data.weapon_precision, data.months, locale, expanded) : []),
    [view, data.weapon_precision, data.months, locale, expanded],
  )
  const gridOverride = useMemo(
    () => ({ ...GRID_MARGINS, left: matrixLeftMargin(grids) }),
    [grids],
  )
  const boldRows = grids[0]?.boldRows
  // Les lignes ne se choisissent que quand la carte « Zones touchées » est là pour montrer le choix.
  const selectedRow = zones
    ? precisionRowOfWeapon(data.weapon_precision, zonesWeaponOf(zones, zonesWeaponId))
    : undefined
  const axisTuning = useMemo(
    () => ({ yLabelBold: boldRows, yLabelSelected: selectedRow }),
    [boldRows, selectedRow],
  )
  const onRowClick = useMemo(() => {
    if (!zones || !onZonesWeaponChange) return undefined
    return (label: string) => {
      const id = weaponOfPrecisionRow(data.weapon_precision, label)
      if (id !== undefined) onZonesWeaponChange(id)
    }
  }, [zones, onZonesWeaponChange, data.weapon_precision])
  const legendItems = useMemo<ChartLegendItem[]>(
    () => [
      { label: t.weaponsLegendAbove, color: resolveToken('heatmap-divergent-high') },
      { label: t.weaponsLegendBelow, color: resolveToken('heatmap-divergent-low') },
      { label: t.weaponsLegendUnused, color: getEChartsThemeColors().axisLabel, hatched: true },
    ],
    // `paletteVersion` change quand la palette d'accessibilité change : les pastilles se re-résolvent.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [t, paletteVersion],
  )
  if (grids.length === 0) return null
  const cellLabelColor = getEChartsThemeColors().text
  const groupLabel = (metric: 'accuracy' | 'heads') =>
    metric === 'accuracy' ? t.weaponsGroupAccuracy : t.weaponsGroupHeads

  return (
    <SectionCard
      title={t.weaponsTitle}
      titleAdornment={titleWithInfo(t.weaponsInfo(MATRIX_HORIZONS[0], MIN_WEAPON_MONTH_MATCHES), {
        trailing: (
          <span className="text-xs font-normal text-muted-foreground">{t.weaponsContext}</span>
        ),
      })}
    >
      <div className="space-y-4 p-3" data-testid="tendances-weapons">
        {grids.map((grid) => (
          <div key={grid.metric} className="space-y-1" data-testid={`tendances-weapons-${grid.metric}`}>
            <SectionTitle>{groupLabel(grid.metric)}</SectionTitle>
            <Heatmap2DChart
              series={grid.series}
              height={matrixGridHeight(grid.rows)}
              frameless
              paletteMode="divergent"
              valueRange={VALUE_RANGE}
              showVisualMap={false}
              yAxisInverse
              cellLabelColor={cellLabelColor}
              formatTooltip={(p: HeatmapCellPoint) => formatWeaponTooltip(p)}
              gridOverride={gridOverride}
              axisTuning={axisTuning}
              onRowClick={onRowClick}
            />
          </div>
        ))}
        {others.length > 0 && (
          <button
            type="button"
            aria-expanded={expanded}
            onClick={() => setExpanded((v) => !v)}
            className="flex items-center gap-1 text-xs font-medium text-muted-foreground hover:text-foreground"
            data-testid="tendances-weapons-others"
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className={`transition-transform ${expanded ? 'rotate-180' : ''}`}
            >
              <polyline points="6 9 12 15 18 9" />
            </svg>
            {t.weaponsOthers(others.length)}
          </button>
        )}
        <ChartLegend items={legendItems} align="start" ariaLabel={t.weaponsLegendAria} />
      </div>
    </SectionCard>
  )
}
