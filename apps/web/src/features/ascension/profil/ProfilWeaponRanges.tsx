/**
 * ProfilWeaponRanges — « Distance des frags par arme », sous le tableau de la dimension Tir : une ligne
 * par arme (pictogramme, nom, nombre de frags), intervalle du premier au troisième quartile et repère de
 * médiane sur une échelle commune en mètres. Titre sans donnée : bloc absent ; donnée présente mais
 * trop peu de frags mesurés : bloc en pointillé.
 */
import { useMemo } from 'react'
import { RangeBars, type RangeBarData } from '@/components/charts/RangeBars'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { WeaponIcon } from '@/components/ui/WeaponIcon'
import { tokenCssVar } from '@/lib/accessibility'
import type { AscensionWeaponRange } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildWeaponRangeRows, buildWeaponRangeScale } from './history_logic'
import { useProfilI18n } from './useProfilI18n'

const ICON_SIZE = 20

interface ProfilWeaponRangesProps {
  ranges: AscensionWeaponRange[] | null
  /** Le titre sert des mesures tirées du film ; sans, le bloc n'existe pas. */
  available: boolean
}

export function ProfilWeaponRanges({ ranges, available }: ProfilWeaponRangesProps) {
  const { t, intlTag } = useProfilI18n()
  const rows = useMemo(
    () => buildWeaponRangeRows(ranges, intlTag, (vars) => t('ascension_profil.ranges.tip', vars)),
    [ranges, intlTag, t],
  )
  if (!available) return null
  const scale = buildWeaponRangeScale(rows, intlTag)
  const bars: RangeBarData[] = rows.map((r) => ({
    key: r.key,
    label: r.label,
    leading: r.image ? <WeaponIcon imageUrl={r.image} label={r.label} width={ICON_SIZE} height={ICON_SIZE} /> : undefined,
    low: r.low,
    high: r.high,
    median: r.median,
    valueText: r.medianText,
    sideText: t('ascension_profil.ranges.kills', { n: r.kills }),
    tooltip: r.tooltip,
  }))
  return (
    <ChartCard
      testId="profil-weapon-ranges"
      title={t('ascension_profil.ranges.title')}
      info={t('ascension_profil.ranges.info')}
      legend={
        rows.length > 0
          ? [
              { key: 'range', label: t('ascension_profil.ranges.legend_range'), color: tokenCssVar('chart-series-1') },
              { key: 'median', label: t('ascension_profil.ranges.legend_median'), color: tokenCssVar('chart-series-2') },
            ]
          : undefined
      }
    >
      {rows.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_profil.ranges.empty_title')}
          description={t('ascension_profil.ranges.empty_description')}
          size="compact"
        />
      ) : (
        <RangeBars rows={bars} max={scale.max} ticks={scale.ticks} ariaLabel={t('ascension_profil.ranges.aria')} />
      )}
    </ChartCard>
  )
}
