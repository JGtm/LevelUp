/**
 * État partagé du bloc « Précision » et de la carte « Zones touchées » : la ligne choisie vit ici, dans la page, et
 * les deux la lisent. Les propriétés rendues se passent telles quelles au bloc (`block`) et à la carte (`card`).
 */
import { useState } from 'react'

import type { HitZonesCardProps } from '@/components/hitzones/HitZonesCard'

import {
  blockKeyOf,
  cardKeyOf,
  selectedLine,
  selectedZones,
  zoneLinkWeapons,
  type ZoneLinkRows,
} from './precisionZoneLink.logic'

export interface PrecisionZoneLink {
  block: { selectedKey: string; onSelect: (key: string) => void }
  card: Pick<HitZonesCardProps, 'zones' | 'weapons' | 'selectedKey' | 'allWeaponsLabel' | 'onSelectWeapon'>
}

export function usePrecisionZoneLink(link: ZoneLinkRows): PrecisionZoneLink {
  const [chosen, setChosen] = useState(link.total.key)
  const key = selectedLine(link, chosen).key
  return {
    block: { selectedKey: key, onSelect: setChosen },
    card: {
      zones: selectedZones(link, key),
      weapons: zoneLinkWeapons(link),
      selectedKey: cardKeyOf(key, link.total.key),
      allWeaponsLabel: link.total.label,
      onSelectWeapon: (cardKey) => setChosen(blockKeyOf(cardKey, link.total.key)),
    },
  }
}
