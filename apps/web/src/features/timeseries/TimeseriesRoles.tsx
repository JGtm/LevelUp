/**
 * TimeseriesRoles — « MVP / LVP par session » : la part du temps de jeu passée MVP, LVP ou ni l'un
 * ni l'autre, une barre à 100 % par session, par semaine ou par mois selon le nombre de sessions.
 * Posée juste après la Mainmise par mois, sur la même population (l'historique solo, sans le filtre
 * de période de la page) ; n'existe que sur un titre qui décode le film.
 */
import { useMemo } from 'react'

import { RoleStackedBars } from '@/components/charts/RoleStackedBars'
import type { RolesOverTime } from '@/lib/api/types'
import { useRoleText } from '@/lib/charts/roles/text'
import { formatMessage } from '@/lib/i18n/format'
import { timeseriesManifest } from '@/lib/i18n/generated/timeseries'
import { useAppShellStore } from '@/stores/appShellStore'

import { rolesGranularity, timeseriesRolesPoints } from './timeseriesRoles.logic'

interface Props {
  roles: RolesOverTime | null | undefined
}

export function TimeseriesRoles({ roles }: Props) {
  const locale = useAppShellStore((s) => s.locale)
  const { labels } = useRoleText()
  const points = useMemo(() => timeseriesRolesPoints(roles, labels, locale), [roles, labels, locale])
  const t = (key: 'title_session' | 'title_week' | 'title_month' | 'help' | 'empty') =>
    formatMessage(timeseriesManifest, `timeseries.roles.${key}`, locale)
  return <RoleStackedBars title={t(`title_${rolesGranularity(roles)}`)} help={t('help')} points={points} emptyMessage={t('empty')} />
}
