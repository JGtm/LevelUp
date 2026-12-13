/**
 * TendancesZones : la carte « Zones touchées », sous « Précision par arme » : une grille « zones du
 * corps de la cible × mois puis horizons » pour une arme à la fois (liste « Arme », ou clic sur la ligne
 * d'une arme dans « Précision par arme »).
 *
 * Même grille, mêmes seuils et même rampe divergente que la carte du dessus : la couleur dit l'écart à
 * l'habitude de la ligne, le nombre est la part de la zone dans les touches. Absente en vue Escouade
 * (la réponse ne porte pas `weapon_zones`) et sous un titre sans zones (Halo 5).
 *
 * Largeur étroite : la grille garde sa largeur de lecture et défile à l'horizontale dans la carte.
 */
import { useMemo } from 'react'

import { ChartLegend, type ChartLegendItem } from '@/components/charts/ChartLegend'
import { Heatmap2DChart, type HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import { getEChartsThemeColors } from '@/components/charts/_utils'
import { HIT_ZONES_TEXT } from '@/components/hitzones/hitZones.text'
import { Select } from '@/components/ui/select'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { resolveToken } from '@/lib/accessibility'
import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { TrendsPageResponse } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { Z_LIMIT } from './tendances.logic'
import { matrixGridHeight, matrixLeftMargin } from './tendancesMatrix.logic'
import { formatWeaponTooltip } from './tendancesWeaponPrecision.logic'
import {
  buildZonesGrid,
  zonesCardShown,
  zonesUnknown,
  zonesWeaponOf,
  zonesWeaponOptions,
} from './tendancesZones.logic'

const VALUE_RANGE: [number, number] = [-Z_LIMIT, Z_LIMIT]
/** Marges de trace communes (hors marge gauche) : haut, bas (axe des colonnes), droite. */
const GRID_MARGINS = { top: 8, bottom: 32, right: 16 } as const
const WEAPON_SELECT_ID = 'tendances-zones-weapon'

export interface TendancesZonesProps {
  locale: Locale
  data: TrendsPageResponse
  /** L'arme choisie dans la page (identifiant vide = « Toutes armes »). */
  weaponId: string
  onWeaponChange: (weaponId: string) => void
}

export function TendancesZones({ locale, data, weaponId, onWeaponChange }: TendancesZonesProps) {
  const t = getTendancesText(locale)
  const text = HIT_ZONES_TEXT[locale]
  const paletteVersion = useColorPaletteVersion()
  const zones = data.weapon_zones
  const grid = useMemo(
    () => buildZonesGrid(zones, data.months, locale, data.weapon_precision),
    [zones, data.months, locale, data.weapon_precision],
  )
  const gridOverride = useMemo(
    () => ({ ...GRID_MARGINS, left: matrixLeftMargin(grid ? [grid] : []) }),
    [grid],
  )
  const legendItems = useMemo<ChartLegendItem[]>(
    () => [
      { label: t.weaponsLegendAbove, color: resolveToken('heatmap-divergent-high') },
      { label: t.weaponsLegendBelow, color: resolveToken('heatmap-divergent-low') },
      { label: t.zonesLegendEmpty, color: getEChartsThemeColors().axisLabel, hatched: true },
    ],
    // `paletteVersion` change quand la palette d'accessibilité change : les pastilles se re-résolvent.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [t, paletteVersion],
  )
  if (!zonesCardShown(zones) || grid === null) return null

  return (
    <SectionCard
      title={text.title}
      titleAdornment={titleWithInfo(t.zonesInfo, {
        trailing: <span className="text-xs font-normal text-muted-foreground">{t.weaponsContext}</span>,
      })}
    >
      <div className="space-y-3 p-3" data-testid="tendances-zones">
        <div className="flex items-center justify-end gap-2">
          <label htmlFor={WEAPON_SELECT_ID} className="text-sm text-muted-foreground">
            {text.weaponList}
          </label>
          <div className="w-48">
            <Select
              id={WEAPON_SELECT_ID}
              value={zonesWeaponOf(zones, weaponId)}
              onChange={(event) => onWeaponChange(event.target.value)}
            >
              {zonesWeaponOptions(zones).map((w) => (
                <option key={w.value} value={w.value}>
                  {w.label}
                </option>
              ))}
            </Select>
          </div>
        </div>
        <div className="overflow-x-auto" data-testid="tendances-zones-scroll">
          <div className="min-w-[40rem]" role="group" aria-label={t.zonesGridAria}>
            <Heatmap2DChart
              series={grid.series}
              height={matrixGridHeight(grid.rows)}
              frameless
              paletteMode="divergent"
              valueRange={VALUE_RANGE}
              showVisualMap={false}
              yAxisInverse
              cellLabelColor={getEChartsThemeColors().text}
              formatTooltip={(p: HeatmapCellPoint) => formatWeaponTooltip(p)}
              gridOverride={gridOverride}
            />
          </div>
        </div>
        {zonesUnknown(zones) && (
          <p
            className="rounded-md border border-dashed border-border px-3 py-2 text-center text-sm text-muted-foreground"
            data-testid="tendances-zones-unknown"
          >
            {text.unknownMessage}
          </p>
        )}
        <ChartLegend items={legendItems} align="start" ariaLabel={t.zonesLegendAria} />
      </div>
    </SectionCard>
  )
}
