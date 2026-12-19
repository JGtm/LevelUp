/**
 * ProfilHistory — « Évolution des dimensions » : une petite courbe par dimension (petits multiples),
 * position de 0 à 100 par tranche de la période, échelle et axe de temps communs. Sans tranche pour
 * aucune dimension, un seul bloc en pointillé le dit ; un historique non servi n'a pas de bloc.
 */
import { useMemo } from 'react'
import { HistoryLines, type HistoryLineRow } from '@/components/charts/HistoryLines'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import type { AscensionDimensionHistory } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildHistoryRows, historyIsEmpty } from './history_logic'
import { useProfilI18n } from './useProfilI18n'

export function ProfilHistory({ history }: { history: AscensionDimensionHistory[] | null }) {
  const { t, intlTag } = useProfilI18n()
  const rows = useMemo(
    () =>
      buildHistoryRows(history, intlTag, (vars) => t('ascension_profil.history.tip', vars)),
    [history, intlTag, t],
  )
  // Non servi (titre sans la fonction) : rien. Servi mais vide : le bloc reste, en pointillé.
  if (history == null) return null
  const empty = rows.length === 0 || historyIsEmpty(rows)
  const lines: HistoryLineRow[] = rows.map((r) => ({
    key: r.key,
    label: r.label,
    points: r.points,
    valueText: r.lastText,
  }))
  return (
    <ChartCard
      testId="profil-history"
      title={t('ascension_profil.history.title')}
      info={t('ascension_profil.history.info')}
      legend={
        empty
          ? undefined
          : [
              { key: 'position', label: t('ascension_profil.history.legend_position'), color: tokenCssVar('chart-series-1') },
              { key: 'median', label: t('ascension_profil.history.legend_median'), color: tokenCssVar('zone-neutral') },
            ]
      }
    >
      {empty ? (
        <EmptyStateNotice
          title={t('ascension_profil.history.empty_title')}
          description={t('ascension_profil.history.empty')}
          size="compact"
        />
      ) : (
        <HistoryLines
          rows={lines}
          ariaLabel={t('ascension_profil.history.aria')}
          emptyText={t('ascension_profil.history.empty')}
        />
      )}
    </ChartCard>
  )
}
