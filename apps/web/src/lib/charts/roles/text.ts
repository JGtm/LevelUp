/**
 * text.ts — LES TEXTES COMMUNS DES GRAPHES DE RÔLES (libellés des trois rôles, nombre de matchs
 * mesurés), résolus dans la langue de l'application depuis `common.roles.*`.
 */
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

import { ROLE_KEYS, type RoleLabels } from './model'

export interface RoleText {
  /** Libellé de chaque rôle. */
  labels: RoleLabels
  /** « 12 matchs avec film » : le nombre de matchs qui entrent dans la mesure. */
  measuredMatches: (n: number) => string
}

export function useRoleText(): RoleText {
  const locale = useAppShellStore((s) => s.locale)
  const labels = Object.fromEntries(
    ROLE_KEYS.map((k) => [k, formatMessage(commonManifest, `common.roles.${k}`, locale)]),
  ) as RoleLabels
  return {
    labels,
    measuredMatches: (n) => formatMessage(commonManifest, 'common.roles.measured_matches', locale, { n }),
  }
}
