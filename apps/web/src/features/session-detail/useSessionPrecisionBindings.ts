/**
 * useSessionPrecisionBindings — l'état du tri et des rôles dépliés du bloc « Précision » de la page Sessions, tenu au niveau de la page pour
 * que la commande de la colonne principale range aussi la colonne comparée (plan de l'affichage de la précision, 4.3).
 * En comparaison chaque colonne reçoit le bloc de l'autre ; seule la principale reçoit la commande de tri.
 */
import { useCallback, useMemo, useState } from 'react'

import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'

import type { SessionColumnBlocks } from './sessionEmprise.logic'
import type { SessionPrecisionBinding } from './sessionPrecision.logic'
import { toggleExpanded } from '@/components/precision/precisionRoles.logic'

export function useSessionPrecisionBindings(
  current: SessionColumnBlocks | null,
  compare: SessionColumnBlocks | null,
  comparing: boolean,
): { main: SessionPrecisionBinding; compare: SessionPrecisionBinding } {
  const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
  const [expanded, setExpanded] = useState<ReadonlySet<string>>(new Set())
  const onToggleRole = useCallback((key: string) => setExpanded((open) => toggleExpanded(open, key)), [])
  const mainBlock = current?.entry?.precision
  const compareBlock = compare?.entry?.precision
  return useMemo(
    () => ({
      main: {
        sort,
        onSortChange: setSort,
        counterpart: comparing ? compareBlock : undefined,
        isMain: true,
        expanded,
        onToggleRole,
      },
      compare: { sort, counterpart: comparing ? mainBlock : undefined, isMain: false, expanded, onToggleRole },
    }),
    [sort, expanded, onToggleRole, comparing, mainBlock, compareBlock],
  )
}
