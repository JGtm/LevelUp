/**
 * SessionRolesDonut — « MVP / LVP sur la session » : l'anneau du temps passé MVP, LVP ou ni l'un ni
 * l'autre sur les matchs de la session dont le film est lu, avec la part MVP au centre.
 *
 * Titre neutre + (i) + anneau + légende des rôles en bas, rien d'autre. Sans match mesuré, la carte
 * garde sa place et dit la cause (bloc en pointillé) : elle ne disparaît pas, ne montre pas de zéros.
 * La même carte sert la colonne pleine page et chaque moitié du tiroir de comparaison.
 */
import { useMemo } from 'react'

import { DonutChart, type ChartPointDonut } from '@/components/charts/DonutChart'
import { RoleLegend } from '@/components/charts/RoleLegend'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import type { SessionCompareEntry } from '@/lib/api/types'
import { formatRoleDuration } from '@/lib/charts/roles/model'
import { useRoleText } from '@/lib/charts/roles/text'

import { useSessionT } from './_shared'
import { sessionRolesModel } from './sessionRoles.logic'

/** Le texte de l'état vide selon la cause servie ; sans cause (lecture en échec), le texte neutre. */
function emptyKey(status: SessionCompareEntry['role_time_status']) {
  if (status === 'no_film') return 'session.roles.empty_no_film'
  if (status === 'unmeasured') return 'session.roles.empty_unmeasured'
  if (status === 'player_absent') return 'session.roles.empty_player_absent'
  return 'session.roles.empty'
}

interface Props {
  entry: SessionCompareEntry | null
  /** Hauteur de l'anneau ; défaut 260. */
  height?: number
}

export function SessionRolesDonut({ entry, height = 260 }: Props) {
  const t = useSessionT()
  const { labels, measuredMatches } = useRoleText()
  const roleTime = entry?.role_time
  const model = useMemo(() => sessionRolesModel(roleTime, labels), [roleTime, labels])
  const series = useMemo(
    () =>
      model
        ? [{ key: 'roles', datapoints: model.slices.map((s): ChartPointDonut => ({ name: s.name, value: s.value })) }]
        : [],
    [model],
  )
  const help = model ? `${t('session.roles.help')} ${measuredMatches(model.matches)}.` : t('session.roles.help')
  return (
    <div data-testid="session-roles-donut">
      <DonutChart
        title={
          <span className="inline-flex items-center gap-2">
            {t('session.roles.title')}
            <InfoTooltip content={help} />
          </span>
        }
        series={series}
        sliceColors={model?.sliceColors}
        height={height}
        showLegend={false}
        centerValue={model?.centerValue}
        centerLabel={model ? t('session.roles.center') : undefined}
        formatValue={formatRoleDuration}
        emptyMessage={t(emptyKey(entry?.role_time_status))}
        legend={model ? <RoleLegend /> : undefined}
      />
    </div>
  )
}
