/**
 * SquadRolesCard — « MVP / LVP par membre » de la section Dynamique : la part du temps de jeu de
 * chaque membre passée MVP, LVP ou ni l'un ni l'autre, sur les matchs du périmètre, une barre à
 * 100 % par membre. Posée à côté de la Mainmise ; n'existe que sur un titre qui décode le film.
 */
import { useMemo } from 'react'

import { RoleStackedBars } from '@/components/charts/RoleStackedBars'
import type { SquadMemberRoleTime } from '@/lib/api/types'
import { useRoleText } from '@/lib/charts/roles/text'
import { formatMessage } from '@/lib/i18n/format'
import { squadManifest } from '@/lib/i18n/generated/squad'
import { useAppShellStore } from '@/stores/appShellStore'

import { squadRolesHeight, squadRolesPoints } from './squadRoles.logic'

interface Props {
  members: readonly SquadMemberRoleTime[] | null | undefined
}

export function SquadRolesCard({ members }: Props) {
  const locale = useAppShellStore((s) => s.locale)
  const { labels } = useRoleText()
  const points = useMemo(() => squadRolesPoints(members, labels), [members, labels])
  const t = (key: 'title' | 'help' | 'empty') => formatMessage(squadManifest, `squad.roles.${key}`, locale)
  return (
    <RoleStackedBars
      title={t('title')}
      help={t('help')}
      points={points}
      emptyMessage={t('empty')}
      orientation="horizontal"
      height={squadRolesHeight(points.length)}
    />
  )
}
