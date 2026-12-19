/**
 * MatchPrecisionCard — le bloc « Précision » de l'onglet Arsenal du match (plan de l'affichage de la précision,
 * 4.2) : « Toutes armes » puis une ligne par arme, ou « Toutes armes » seule avec son cadre d'état. Contexte
 * d'en-tête « carte · mode », aucun outil de tri (D-19). Les décisions vivent dans `matchPrecision.logic.ts`.
 *
 * Quand le film donne le détail et que le titre a les zones, la carte compacte « Zones touchées » du joueur de la
 * page se pose à droite du bloc (colonne de 200 à 240 px ; dessous quand le conteneur `page` fait moins de 560 px).
 * Film incomplet ou non lu : pas de carte, le bloc garde ses deux messages.
 */
import { useMemo } from 'react'

import { HitZonesCard } from '@/components/hitzones/HitZonesCard'
import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { usePrecisionZoneLink } from '@/components/precision/usePrecisionZoneLink'
import type { PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { matchPrecisionContext, matchPrecisionView, matchShowsZonesCard } from './matchPrecision.logic'

/** Bloc à gauche, carte compacte à droite (200 à 240 px) ; l'une sous l'autre sous 560 px de conteneur. */
const ZONES_ROW_CLASS = 'grid grid-cols-1 gap-4 @min-[35rem]/page:grid-cols-[minmax(0,1fr)_minmax(200px,240px)]'

interface Props {
  block: PrecisionBlockData
  mapUI: string | null | undefined
  modeUI: string | null | undefined
  /** Joueur de la page, nommé dans le contexte de la carte compacte. */
  playerName: string
  locale: Locale
}

export function MatchPrecisionCard({ block, mapUI, modeUI, playerName, locale }: Props) {
  const view = useMemo(() => matchPrecisionView(block, locale), [block, locale])
  const link = usePrecisionZoneLink(view)
  const withZones = matchShowsZonesCard(block, view)
  const precision = (
    <PrecisionBlock
      zonesCapable={block.zones_capable}
      total={view.total}
      rows={view.rows}
      context={matchPrecisionContext(mapUI, modeUI)}
      notice={view.notice}
      {...(withZones ? link.block : {})}
    />
  )
  return (
    <div data-testid="match-precision" className="@container/page">
      {withZones ? (
        <div className={ZONES_ROW_CLASS} data-testid="match-precision-row">
          {precision}
          <HitZonesCard compact playerName={playerName} zones={link.card.zones} weapons={link.card.weapons} selectedKey={link.card.selectedKey} />
        </div>
      ) : (
        precision
      )}
    </div>
  )
}
