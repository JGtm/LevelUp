/**
 * ProfilTier — « Ce qui sépare du palier suivant » : palier actuel et suivant, écart, et les barres de
 * gain de note par composante. Sert aussi la lecture sur les parties classées (`ranked`), même forme.
 */
import { ReferenceBars } from '@/components/charts/ReferenceBars'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import { formatNumber } from '@/lib/formatters'
import type { AscensionNextTier } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildTierModel } from './profil_logic'
import { Figure } from '../Figure'
import { useProfilI18n } from './useProfilI18n'

interface ProfilTierProps {
  tier: AscensionNextTier | undefined
  ranked?: boolean
}

export function ProfilTier({ tier, ranked = false }: ProfilTierProps) {
  const { t, intlTag } = useProfilI18n()
  const title = t(ranked ? 'ascension_profil.tier.title_ranked' : 'ascension_profil.tier.title')
  const info = t(ranked ? 'ascension_profil.tier.info_ranked' : 'ascension_profil.tier.info')
  if (!tier) {
    const suffix = ranked ? '_ranked' : ''
    return (
      <ChartCard testId={ranked ? 'profil-tier-ranked' : 'profil-tier'} title={title} info={info}>
        <EmptyStateNotice
          title={t(`ascension_profil.tier.empty_title${suffix}`)}
          description={t(`ascension_profil.tier.empty_description${suffix}`)}
          size="compact"
        />
      </ChartCard>
    )
  }
  const model = buildTierModel(tier)
  const points = (n: number) => formatNumber(n, intlTag, n < 10 ? 1 : 0)
  const gapText = t(model.scale === 'csr' ? 'ascension_profil.tier.gap_csr' : 'ascension_profil.tier.gap_lusr', {
    n: points(model.gap),
  })
  const rows = model.gains.map((g) => {
    const text = t('ascension_profil.tier.gain', { n: points(g.gain) })
    return { key: g.key, label: g.label, value: g.gain, valueText: text, tooltip: `${g.label} : ${text}` }
  })
  return (
    <ChartCard
      testId={ranked ? 'profil-tier-ranked' : 'profil-tier'}
      title={title}
      info={info}
      legend={
        rows.length > 0
          ? [{ key: 'gain', label: t('ascension_profil.tier.legend'), color: tokenCssVar('chart-series-1') }]
          : undefined
      }
    >
      <div className="mb-3 flex flex-wrap gap-x-8 gap-y-2">
        <Figure large label={t('ascension_profil.tier.current')} value={model.currentLabel} />
        <Figure large label={t('ascension_profil.tier.next')} value={model.nextLabel} />
        <Figure large label={t('ascension_profil.tier.gap')} value={gapText} />
      </div>
      {rows.length > 0 ? (
        <ReferenceBars rows={rows} max={model.maxGain > 0 ? model.maxGain : 1} ariaLabel={title} />
      ) : (
        !ranked && (
          <div data-testid="profil-tier-components-empty">
            <EmptyStateNotice
              title={t('ascension_profil.tier.components_empty_title')}
              description={t('ascension_profil.tier.components_empty_description')}
              size="compact"
            />
          </div>
        )
      )}
    </ChartCard>
  )
}
