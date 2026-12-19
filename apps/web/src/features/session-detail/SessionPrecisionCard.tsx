/**
 * SessionPrecisionCard — le bloc « Précision » d'une colonne de la page Sessions (plan de l'affichage de la précision,
 * 4.3) : « Toutes armes » puis une ligne par rôle d'arme, dépliable sur ses armes, la note des films incomplets, le contexte « session du … ».
 *
 * Pleine page : la commande de tri est dans l'en-tête. Comparaison (vue compacte et tiroir) : un bloc par colonne, les
 * mêmes rôles et armes dans le même ordre des deux côtés, un rôle déplié l'est des deux côtés ; seule la colonne
 * principale porte la commande, qui range les deux (les états du tri et du dépliage vivent dans
 * `SessionDetailPage`, `SessionPrecisionBinding`).
 */
import { useMemo, useState } from 'react'

import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { PrecisionSortControl } from '@/components/precision/PrecisionSortControl'
import type { PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import {
  sessionPrecisionContext,
  sessionPrecisionNote,
  sessionPrecisionView,
  type SessionPrecisionBinding,
} from './sessionPrecision.logic'
import { toggleExpanded } from '@/components/precision/precisionRoles.logic'

interface Props {
  block: PrecisionBlockData
  binding: SessionPrecisionBinding
  /** Début de la session, pour le contexte d'en-tête. */
  startTime: string | null | undefined
  /** Colonne de la comparaison (vue compacte) ou pleine page. */
  compact: boolean
  locale: Locale
}

export function SessionPrecisionCard({ block, binding, startTime, compact, locale }: Props) {
  const { sort, onSortChange, counterpart, isMain } = binding
  // Hors de la page (pas d'état partagé), la carte tient elle-même les rôles dépliés.
  const [localOpen, setLocalOpen] = useState<ReadonlySet<string>>(new Set())
  const expanded = binding.expanded ?? localOpen
  const onToggleRole = binding.onToggleRole ?? ((key: string) => setLocalOpen((open) => toggleExpanded(open, key)))
  const view = useMemo(
    () => sessionPrecisionView({ block, counterpart, isMain, sort, expanded }, locale),
    [block, counterpart, isMain, sort, expanded, locale],
  )
  const note = sessionPrecisionNote(block, locale)
  return (
    <div data-testid="session-precision" className="h-full">
      <PrecisionBlock
        zonesCapable={block.zones_capable}
        total={view.total}
        rows={view.rows}
        context={sessionPrecisionContext(startTime, locale)}
        tools={onSortChange ? <PrecisionSortControl value={sort} onChange={onSortChange} /> : undefined}
        layout={compact ? 'compare' : 'full'}
        footnote={note}
        onToggleGroup={onToggleRole}
      />
    </div>
  )
}
