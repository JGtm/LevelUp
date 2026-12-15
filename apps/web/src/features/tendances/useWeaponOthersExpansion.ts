/**
 * useWeaponOthersExpansion — l'état déplié de « Autres armes » de la carte « Précision par arme » : replié au
 * départ, basculé à la main, et déplié d'office chaque fois que l'arme choisie pour « Zones touchées » change
 * pour une arme repliée (décision : `expandedAfterChoice`).
 */
import { useState } from 'react'

import { expandedAfterChoice } from './tendancesWeaponPrecision.logic'

export function useWeaponOthersExpansion(chosenWeapon: string, others: readonly string[]) {
  const [expanded, setExpanded] = useState(false)
  const [lastChosen, setLastChosen] = useState('')
  if (chosenWeapon !== lastChosen) {
    setLastChosen(chosenWeapon)
    setExpanded(expandedAfterChoice(expanded, lastChosen, chosenWeapon, others))
  }
  return { expanded, toggle: () => setExpanded((v) => !v) }
}
