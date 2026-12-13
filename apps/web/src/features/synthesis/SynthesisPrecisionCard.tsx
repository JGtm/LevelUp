/**
 * SynthesisPrecisionCard — le bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4) : « Toutes
 * armes » puis vingt armes au plus, la commande de tri dans l'en-tête, la période choisie en contexte. La page est
 * aussi celle de la recherche d'un joueur : le bloc y est le même. L'état du tri est local à la carte.
 */
import { useMemo, useState } from 'react'

import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { PrecisionSortControl } from '@/components/precision/PrecisionSortControl'
import type { PeriodInput, PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { synthesisPrecisionContext, synthesisPrecisionView } from './synthesisPrecision.logic'

interface Props {
  block: PrecisionBlockData
  /** Période validée par « Analyser » (celle des données affichées). */
  period: PeriodInput | undefined
  locale: Locale
}

export function SynthesisPrecisionCard({ block, period, locale }: Props) {
  const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
  const view = useMemo(() => synthesisPrecisionView(block, sort, locale), [block, sort, locale])
  return (
    <div data-testid="synthesis-precision">
      <PrecisionBlock
        headCapable={block.zones_capable}
        total={view.total}
        rows={view.rows}
        context={synthesisPrecisionContext(period, locale)}
        tools={<PrecisionSortControl value={sort} onChange={setSort} />}
      />
    </div>
  )
}
