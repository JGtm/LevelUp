/**
 * ProfilContexts — « Cartes et modes » : l'écart de taux de victoire de chaque carte ou mode avec le
 * taux global, en barres divergentes.
 */
import { DivergingBars } from '@/components/charts/DivergingBars'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import type { AscensionContext } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildContextRows, contextScaleMax } from './profil_logic'
import { useProfilI18n } from './useProfilI18n'

export function ProfilContexts({ contexts }: { contexts: AscensionContext[] | null }) {
  const { t } = useProfilI18n()
  const rows = buildContextRows(contexts)
  const title = t('ascension_profil.contexts.title')
  return (
    <ChartCard
      testId="profil-contexts"
      title={title}
      info={t('ascension_profil.contexts.info')}
      legend={
        rows.length > 0
          ? [
              { key: 'above', label: t('ascension_profil.contexts.legend_above'), color: tokenCssVar('outcome-win') },
              { key: 'below', label: t('ascension_profil.contexts.legend_below'), color: tokenCssVar('outcome-loss') },
            ]
          : undefined
      }
    >
      {rows.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_profil.contexts.empty_title')}
          description={t('ascension_profil.contexts.empty_description')}
          size="compact"
        />
      ) : (
        <DivergingBars
          ariaLabel={title}
          max={contextScaleMax(rows)}
          rows={rows.map((r) => {
            const value = t('ascension_profil.contexts.points', { value: r.pointsText })
            return {
              key: r.key,
              label: r.label,
              value: r.points,
              valueText: value,
              sideText: t('ascension_profil.contexts.matches', { n: r.matches }),
              tooltip: t('ascension_profil.contexts.tip', { label: r.label, value, n: r.matches }),
            }
          })}
        />
      )}
    </ChartCard>
  )
}
