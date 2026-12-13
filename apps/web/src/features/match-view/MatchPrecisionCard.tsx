/**
 * MatchPrecisionCard — le bloc « Précision » de l'onglet Arsenal du match (plan de l'affichage de la précision,
 * 4.2) : « Toutes armes » puis une ligne par arme, ou « Toutes armes » seule avec son cadre d'état. Contexte
 * d'en-tête « carte · mode », aucun outil de tri (D-19). Les décisions vivent dans `matchPrecision.logic.ts`.
 */
import { useMemo } from 'react'

import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import type { PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { matchPrecisionContext, matchPrecisionView } from './matchPrecision.logic'

interface Props {
  block: PrecisionBlockData
  mapUI: string | null | undefined
  modeUI: string | null | undefined
  locale: Locale
}

export function MatchPrecisionCard({ block, mapUI, modeUI, locale }: Props) {
  const view = useMemo(() => matchPrecisionView(block, locale), [block, locale])
  return (
    <div data-testid="match-precision">
      <PrecisionBlock
        headCapable={block.zones_capable}
        total={view.total}
        rows={view.rows}
        context={matchPrecisionContext(mapUI, modeUI)}
        notice={view.notice}
      />
    </div>
  )
}
