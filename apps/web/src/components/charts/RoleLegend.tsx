/**
 * RoleLegend — la légende commune des graphes de rôles : MVP, Aucun des deux, LVP.
 *
 * Les graphes de rôles (page du match, session, séries temporelles, escouade) n'ont QUE cette
 * légende sous eux, pour qu'ils se lisent pareil. Les pastilles prennent la couleur du rôle par
 * variable CSS de jeton (`ROLE_TOKENS`) : elles suivent la palette et le thème sans recalcul ni
 * valeur de couleur codée ici. Les textes viennent du manifest `common.roles.*`.
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { ROLE_KEYS, ROLE_TOKENS } from '@/lib/charts/roles/model'
import { commonManifest } from '@/lib/i18n/generated/common'
import { formatMessage } from '@/lib/i18n/format'
import { useAppShellStore } from '@/stores/appShellStore'

import { ChartLegend, type ChartLegendItem } from './ChartLegend'

export interface RoleLegendProps {
  /** Nom accessible de la liste ; défaut : « Légende des rôles ». */
  ariaLabel?: string
  className?: string
}

export function RoleLegend({ ariaLabel, className }: RoleLegendProps) {
  const locale = useAppShellStore((s) => s.locale)
  const items: ChartLegendItem[] = ROLE_KEYS.map((role) => ({
    key: role,
    label: formatMessage(commonManifest, `common.roles.${role}`, locale),
    color: tokenCssVar(ROLE_TOKENS[role]),
  }))
  return (
    <ChartLegend
      items={items}
      ariaLabel={ariaLabel ?? formatMessage(commonManifest, 'common.roles.legend_aria', locale)}
      className={className}
    />
  )
}
