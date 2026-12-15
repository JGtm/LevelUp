/**
 * useWeaponPrecisionChartProps — ce que la carte « Précision par arme » passe au wrapper de grille en plus des
 * séries : l'accord des étiquettes d'ordonnée (« Toutes armes » en gras, l'arme de « Zones touchées » marquée),
 * le clic d'une ligne qui choisit l'arme, et les pastilles de la légende.
 */
import { useMemo } from 'react'

import type { ChartLegendItem } from '@/components/charts/ChartLegend'
import { getEChartsThemeColors } from '@/components/charts/_utils'
import { resolveToken } from '@/lib/accessibility'
import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { TrendsWeaponPrecision, TrendsWeaponZones } from '@/lib/api/types'

import type { TendancesText } from './i18n'
import { precisionRowOfWeapon, weaponOfPrecisionRow, zonesWeaponOf } from './tendancesZones.logic'

/**
 * Les lignes ne se choisissent que quand la carte « Zones touchées » (`zones`) est là pour montrer le choix.
 * `onWeaponChange` absent : les lignes restent inertes.
 */
export function useWeaponPrecisionChartProps(
  precision: TrendsWeaponPrecision | null | undefined,
  zones: TrendsWeaponZones | undefined,
  zonesWeaponId: string,
  boldRows: string[] | undefined,
  onWeaponChange: ((weaponId: string) => void) | undefined,
) {
  const selectedRow = zones ? precisionRowOfWeapon(precision, zonesWeaponOf(zones, zonesWeaponId)) : undefined
  const axisTuning = useMemo(() => ({ yLabelBold: boldRows, yLabelSelected: selectedRow }), [boldRows, selectedRow])
  const onRowClick = useMemo(() => {
    if (!zones || !onWeaponChange) return undefined
    return (label: string) => {
      const id = weaponOfPrecisionRow(precision, label)
      if (id !== undefined) onWeaponChange(id)
    }
  }, [zones, onWeaponChange, precision])
  return { axisTuning, onRowClick }
}

/** Les pastilles de la légende, résolues de nouveau quand la palette d'accessibilité change. */
export function useWeaponLegendItems(t: TendancesText): ChartLegendItem[] {
  const paletteVersion = useColorPaletteVersion()
  return useMemo<ChartLegendItem[]>(
    () => [
      { label: t.weaponsLegendAbove, color: resolveToken('heatmap-divergent-high') },
      { label: t.weaponsLegendBelow, color: resolveToken('heatmap-divergent-low') },
      { label: t.weaponsLegendUnused, color: getEChartsThemeColors().axisLabel, hatched: true },
    ],
    // `paletteVersion` change quand la palette d'accessibilité change : les pastilles se re-résolvent.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [t, paletteVersion],
  )
}
