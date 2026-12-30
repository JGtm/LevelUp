/**
 * useRognageDesZones — l'image plan DÉCODÉE qui rogne les contours des zones nommées sur le plan de la Tactique
 * (`peindreLePlan`) : une zone n'est dessinée que là où le sol existe, comme au rejeu et dans les réapparitions.
 *
 * Carte sans vue plan, image en échec ou fond sans calage : pas de rognage, zones entières. Tant que l'image n'est
 * pas tranchée, `pret` est faux et l'appelant ne peint pas les zones : elles se montreraient entières un instant.
 */
import { useMemo } from 'react'

import type { MapFrame } from '@/lib/replay/heatPaint'

import type { RognageDuPlan } from './planPaint'
import { usePlanDuRognage } from './queriesReapparitions'
import { useTacticalBackgroundElement } from './queriesRelief'

export interface RognageDesZones {
  pret: boolean
  rognage: RognageDuPlan | null
}

export function useRognageDesZones(playerSlug: string, mapId: string, cadre: MapFrame | null): RognageDesZones {
  const { href, decide } = usePlanDuRognage(playerSlug, mapId)
  const { element, failed } = useTacticalBackgroundElement(mapId, 'plan', href, href !== null)
  return useMemo(() => {
    if (!decide) return { pret: false, rognage: null }
    if (href === null || failed) return { pret: true, rognage: null }
    if (!element) return { pret: false, rognage: null }
    return { pret: true, rognage: cadre ? { image: element, cadre } : null }
  }, [decide, href, element, failed, cadre])
}
