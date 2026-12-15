/**
 * SynthesisPrecisionCard — le bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4) : « Toutes
 * armes » puis toutes les armes servies, la commande de tri dans l'en-tête, la période choisie en contexte, une rangée
 * de puces pour ne garder qu'un rôle d'arme (la ligne de tête en est alors la somme). La page est aussi celle de la
 * recherche d'un joueur : le bloc y est le même. Les états du tri et du rôle sont locaux à la carte.
 *
 * Quand le titre a les zones, la carte « Zones touchées » se pose à côté du bloc (grille à colonnes d'au moins 380 px,
 * l'une sous l'autre en dessous) : la ligne choisie dans le bloc ou l'arme choisie dans la liste de la carte est la
 * même (`usePrecisionZoneLink`). Titre sans zones : le bloc seul, pleine largeur.
 */
import { useMemo, useState } from 'react'

import { HitZonesCard } from '@/components/hitzones/HitZonesCard'
import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { PRECISION_TEXT } from '@/components/precision/precisionBlock.text'
import { showsZonesCard } from '@/components/precision/precisionZoneLink.logic'
import { usePrecisionZoneLink } from '@/components/precision/usePrecisionZoneLink'
import { PrecisionSortControl } from '@/components/precision/PrecisionSortControl'
import { Segmented } from '@/components/ui/segmented'
import type { PeriodInput, PrecisionBlock as PrecisionBlockData } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import {
  resolveSynthesisRole,
  synthesisPrecisionContext,
  synthesisPrecisionView,
  synthesisRoleOptions,
} from './synthesisPrecision.logic'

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
  const [chosenRole, setChosenRole] = useState('')
  const role = resolveSynthesisRole(block, chosenRole)
  const view = useMemo(() => synthesisPrecisionView(block, sort, locale, role), [block, sort, locale, role])
  const options = useMemo(() => synthesisRoleOptions(block, locale), [block, locale])
  const link = usePrecisionZoneLink(view)
  const withZones = showsZonesCard(block)
  const onRoleChange = (next: string) => {
    setChosenRole(next)
    link.block.onSelect(view.total.key)
  }
  const precision = (
    <PrecisionBlock
      zonesCapable={block.zones_capable}
      total={view.total}
      rows={view.rows}
      context={synthesisPrecisionContext(period, locale)}
      tools={<PrecisionSortControl value={sort} onChange={setSort} />}
      filter={
        options.length > 1 ? (
          <Segmented wrap ariaLabel={PRECISION_TEXT[locale].filterLabel} options={options} value={role} onChange={onRoleChange} />
        ) : undefined
      }
      {...(withZones ? link.block : {})}
    />
  )
  return (
    <div data-testid="synthesis-precision">
      {withZones ? (
        <div className={ZONES_GRID_CLASS} data-testid="synthesis-precision-grid">
          {precision}
          <HitZonesCard {...link.card} />
        </div>
      ) : (
        precision
      )}
    </div>
  )
}
