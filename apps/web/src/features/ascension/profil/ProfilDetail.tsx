/**
 * ProfilDetail — « Détail d'une dimension » : un bouton par dimension, puis le tableau de ses mesures
 * (joueur, autres joueurs des mêmes matchs, écart, nombre de matchs mesurés). Une mesure sans position
 * affiche la valeur du joueur seule. Sur la dimension Tir, le bloc de la distance des frags par arme
 * suit le tableau.
 */
import { useState } from 'react'
import { DivergingTrack } from '@/components/charts/DivergingBars'
import { Segmented } from '@/components/ui/segmented'
import { SortableTh } from '@/components/ui/sortable-th'
import { tokenCssVar } from '@/lib/accessibility'
import { formatSignedFixed } from '@/lib/formatters/number'
import { useColumnSort } from '@/lib/table/useColumnSort'
import type { AscensionDimension, AscensionWeaponRange } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildDetailRows, GAP_SATURATION, resolveSelectedDimension, type DetailRow } from './profil_logic'
import { SHOOTING_DIMENSION_KEY } from './history_logic'
import { ProfilWeaponRanges } from './ProfilWeaponRanges'
import { useProfilI18n, type ProfilT } from './useProfilI18n'

const SORT_COLUMNS = {
  measure: { value: (r: DetailRow) => r.label, firstDir: 'asc' },
  gap: { value: (r: DetailRow) => r.gap },
  matches: { value: (r: DetailRow) => r.matches },
} as const

function gapTooltip(row: DetailRow, t: ProfilT): string {
  if (row.gapBar == null) return ''
  return t(row.gapBar.side === 'better' ? 'ascension_profil.detail.gap_better' : 'ascension_profil.detail.gap_worse', {
    n: row.gapBar.percent,
  })
}

function MeasureRow({ row, t }: { row: DetailRow; t: ProfilT }) {
  const tip = gapTooltip(row, t)
  return (
    <tr className="border-t border-border" data-testid={`measure-${row.key}`}>
      <td className="px-3 py-2 text-foreground">{row.label}</td>
      <td className="px-3 py-2 text-right font-medium tabular-nums text-foreground">{row.valueText}</td>
      <td className="px-3 py-2 text-right tabular-nums text-muted-foreground">{row.referenceText ?? ''}</td>
      <td className="w-[28%] min-w-36 px-3 py-2">
        {row.gap != null && (
          <DivergingTrack
            value={Math.max(-GAP_SATURATION, Math.min(GAP_SATURATION, row.gap))}
            max={GAP_SATURATION}
            tooltip={`${tip} (${formatSignedFixed(row.gap * 100, 0)} %)`}
            testId={`gap-${row.key}`}
          />
        )}
      </td>
      <td className="px-3 py-2 text-xs text-muted-foreground">
        {t(row.source === 'film' ? 'ascension_profil.detail.matches_film' : 'ascension_profil.detail.matches_all', {
          n: row.matches,
        })}
      </td>
    </tr>
  )
}

interface ProfilDetailProps {
  dimensions: AscensionDimension[]
  weaponRanges: AscensionWeaponRange[] | null
  /** Le titre sert des mesures tirées du film (la distance des frags par arme en dépend). */
  hasFilmMeasures: boolean
}

export function ProfilDetail({ dimensions, weaponRanges, hasFilmMeasures }: ProfilDetailProps) {
  const { t, intlTag } = useProfilI18n()
  const [choice, setChoice] = useState<string | null>(null)
  const dimension = resolveSelectedDimension(dimensions, choice)
  const rows = dimension ? buildDetailRows(dimension, intlTag) : []
  const sort = useColumnSort(rows, SORT_COLUMNS)
  return (
    <>
      <ChartCard
        testId="profil-detail"
        title={t('ascension_profil.detail.title')}
        info={t('ascension_profil.detail.info')}
        trailing={
          <Segmented
            options={dimensions.map((d) => ({ value: d.key, label: d.label }))}
            value={dimension?.key ?? ''}
            onChange={setChoice}
            ariaLabel={t('ascension_profil.detail.choose')}
          />
        }
        legend={[
          { key: 'better', label: t('ascension_profil.detail.legend_better'), color: tokenCssVar('outcome-win') },
          { key: 'worse', label: t('ascension_profil.detail.legend_worse'), color: tokenCssVar('outcome-loss') },
        ]}
      >
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs text-muted-foreground">
                <SortableTh label={t('ascension_profil.detail.col_measure')} {...sort.header('measure')} className="px-3 py-2" />
                <th className="px-3 py-2 text-right font-medium">{t('ascension_profil.detail.col_player')}</th>
                <th className="px-3 py-2 text-right font-medium">{t('ascension_profil.detail.col_others')}</th>
                <SortableTh label={t('ascension_profil.detail.col_gap')} {...sort.header('gap')} className="px-3 py-2" />
                <SortableTh label={t('ascension_profil.detail.col_matches')} {...sort.header('matches')} className="px-3 py-2" />
              </tr>
            </thead>
            <tbody>
              {sort.rows.map((row) => (
                <MeasureRow key={row.key} row={row} t={t} />
              ))}
            </tbody>
          </table>
        </div>
      </ChartCard>
      {dimension?.key === SHOOTING_DIMENSION_KEY && (
        <ProfilWeaponRanges ranges={weaponRanges} available={hasFilmMeasures} />
      )}
    </>
  )
}
