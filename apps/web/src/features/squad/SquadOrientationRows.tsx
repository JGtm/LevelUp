/**
 * SquadOrientationRows — l'orientation de l'escouade sur les six dimensions du Profil : une ligne par
 * dimension (valeur de l'escouade de 0 à 100, un petit point par membre mesuré), la dimension à travailler
 * et la dimension forte marquées par un texte. Membres sans profil listés sans point ; aucune dimension
 * mesurée : bloc en pointillé.
 */
import { useMemo } from 'react'
import { ChartLegend } from '@/components/charts/ChartLegend'
import { PositionRows } from '@/components/charts/PositionRows'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { tokenCssVar } from '@/lib/accessibility'
import { formatNumber, intlLocale } from '@/lib/formatters'
import type { SquadOrientation } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { buildOrientationView } from './squadOrientation_logic'
import type { SquadObjectivesText } from './squadObjectivesStrings'

export function SquadOrientationRows({ orientation, t }: { orientation: SquadOrientation | undefined; t: SquadObjectivesText }) {
  const locale = useAppShellStore((s) => s.locale)
  const view = useMemo(() => {
    const tag = intlLocale(locale)
    return buildOrientationView(
      orientation,
      {
        work: t.orientationWork,
        strong: t.orientationStrong,
        squadTip: ({ label, value }) => t.orientationTipSquad(label, value),
        memberTip: ({ player, value }) => t.orientationTipMember(player, value),
        notRankedTip: ({ label }) => t.orientationTipNotRanked(label),
      },
      (v) => formatNumber(v, tag, 0),
    )
  }, [orientation, locale, t])
  if (view.rows.length === 0) return null
  return (
    <div data-testid="squad-orientation" className="space-y-2">
      <p className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        {t.orientationTitle}
        <InfoTooltip content={t.orientationInfo} />
      </p>
      {view.measured ? (
        <>
          <PositionRows rows={view.rows} ariaLabel={t.orientationAria} notRankedText={t.orientationNotRanked} />
          <ChartLegend
            ariaLabel={t.orientationTitle}
            items={[
              { key: 'squad', label: t.orientationLegendSquad, color: tokenCssVar('chart-series-1') },
              { key: 'member', label: t.orientationLegendMember, color: tokenCssVar('chart-series-2') },
            ]}
          />
        </>
      ) : (
        <EmptyStateNotice title={t.orientationEmptyTitle} description={t.orientationEmptyDescription} size="compact" />
      )}
      {view.unmeasured.length > 0 && (
        <ul className="text-xs text-muted-foreground" data-testid="squad-orientation-building">
          {view.unmeasured.map((name) => (
            <li key={name}>{t.orientationBuilding(name)}</li>
          ))}
        </ul>
      )}
    </div>
  )
}
