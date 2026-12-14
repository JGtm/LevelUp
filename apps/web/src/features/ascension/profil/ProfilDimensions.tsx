/**
 * ProfilDimensions — « Six dimensions du jeu » : une ligne par dimension, sa position et celle de la
 * période précédente, repère de la médiane à 50.
 */
import { PositionRows, type PositionRowData } from '@/components/charts/PositionRows'
import { tokenCssVar } from '@/lib/accessibility'
import type { AscensionDimension } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildPositionRows, formatPosition } from './profil_logic'
import { useProfilI18n } from './useProfilI18n'

export function ProfilDimensions({ dimensions }: { dimensions: AscensionDimension[] }) {
  const { t, intlTag } = useProfilI18n()
  const rows: PositionRowData[] = buildPositionRows(dimensions).map((r) => {
    const position = r.position == null ? null : formatPosition(r.position, intlTag)
    const previous = r.previous == null ? null : formatPosition(r.previous, intlTag)
    const tooltip =
      position == null
        ? `${r.label} : ${t('ascension_profil.dims.not_ranked')}`
        : previous == null
          ? t('ascension_profil.dims.tip', { label: r.label, position })
          : `${t('ascension_profil.dims.tip', { label: r.label, position })} (${t('ascension_profil.dims.tip_previous', { label: r.label, position, previous })})`
    return {
      key: r.key,
      label: r.label,
      position: r.position,
      previous: r.previous,
      valueText: position ?? '',
      tooltip,
    }
  })
  return (
    <ChartCard
      testId="profil-dimensions"
      title={t('ascension_profil.dims.title')}
      info={t('ascension_profil.dims.info')}
      legend={[
        { key: 'current', label: t('ascension_profil.dims.legend_current'), color: tokenCssVar('chart-series-1') },
        { key: 'previous', label: t('ascension_profil.dims.legend_previous'), color: tokenCssVar('zone-neutral') },
        { key: 'median', label: t('ascension_profil.dims.legend_median'), color: tokenCssVar('zone-neutral') },
      ]}
    >
      <PositionRows
        rows={rows}
        ariaLabel={t('ascension_profil.dims.aria')}
        notRankedText={t('ascension_profil.dims.not_ranked')}
      />
    </ChartCard>
  )
}
