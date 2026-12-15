/**
 * SynthesisPrecisionCard — le bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4) : « Toutes
 * armes » puis une ligne par rôle d'arme, dépliable sur ses armes (comme la page Sessions), la commande de tri dans
 * l'en-tête, la période choisie en contexte. La page est aussi celle de la recherche d'un joueur : le bloc y est le
 * même. Les états du tri et des rôles dépliés sont locaux à la carte.
 *
 * Quand le titre a les zones, la carte « Zones touchées » se pose à côté du bloc (grille à colonnes d'au moins 380 px,
 * l'une sous l'autre en dessous) : la ligne choisie dans le bloc (rôle ou arme) et celle choisie dans la liste de la
 * carte sont la même (`usePrecisionZoneLink`) ; choisir dans la liste une arme repliée déplie son rôle. Titre
 * sans zones : le bloc seul, pleine largeur.
 */
import { useMemo, useState } from 'react'

import { HitZonesCard } from '@/components/hitzones/HitZonesCard'
import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { toggleExpanded } from '@/components/precision/precisionRoles.logic'
import { groupKeyOf, showsZonesCard } from '@/components/precision/precisionZoneLink.logic'
import { usePrecisionZoneLink } from '@/components/precision/usePrecisionZoneLink'
import { PrecisionSortControl } from '@/components/precision/PrecisionSortControl'
import type { PeriodInput, PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { synthesisPrecisionContext, synthesisPrecisionView } from './synthesisPrecision.logic'

/** Deux cartes côte à côte dès que chacune a 380 px, l'une sous l'autre sinon (maquette, `.grid2`). */
const ZONES_GRID_CLASS = 'grid grid-cols-[repeat(auto-fit,minmax(min(100%,380px),1fr))] gap-4'

interface Props {
  block: PrecisionBlockData
  /** Période validée par « Analyser » (celle des données affichées). */
  period: PeriodInput | undefined
  locale: Locale
}

export function SynthesisPrecisionCard({ block, period, locale }: Props) {
  const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
  const [expanded, setExpanded] = useState<ReadonlySet<string>>(new Set())
  const view = useMemo(() => synthesisPrecisionView(block, sort, locale, expanded), [block, sort, locale, expanded])
  const link = usePrecisionZoneLink(view)
  const withZones = showsZonesCard(block)
  const onSelectWeapon = (key: string) => {
    link.card.onSelectWeapon?.(key)
    const role = groupKeyOf(view.rows, key)
    if (role) setExpanded((open) => new Set(open).add(role))
  }
  const precision = (
    <PrecisionBlock
      zonesCapable={block.zones_capable}
      total={view.total}
      rows={view.rows}
      context={synthesisPrecisionContext(period, locale)}
      tools={<PrecisionSortControl value={sort} onChange={setSort} />}
      onToggleGroup={(key) => setExpanded((open) => toggleExpanded(open, key))}
      {...(withZones ? link.block : {})}
    />
  )
  return (
    <div data-testid="synthesis-precision">
      {withZones ? (
        <div className={ZONES_GRID_CLASS} data-testid="synthesis-precision-grid">
          {precision}
          <HitZonesCard {...link.card} onSelectWeapon={onSelectWeapon} />
        </div>
      ) : (
        precision
      )}
    </div>
  )
}
