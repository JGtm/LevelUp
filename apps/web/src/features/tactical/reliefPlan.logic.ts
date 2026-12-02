/**
 * reliefPlan.logic — CE QUE LA COUPE PAR ÉTAGE FAIT DES CALQUES du plan de l'onglet Tactique, et ce que la légende en dit.
 *
 * Deux calques seulement portent une hauteur et suivent la coupe : les zones nommées de la lecture de placement et
 * celles de la lecture des réapparitions (`zonesInCut`, par `z_bottom` et `z_top`, conception §7). Tous les autres
 * restent ENTIERS — le contrat du serveur ne leur donne aucune hauteur —, et une seule infobulle, posée près du choix
 * d'étage, les liste quand une coupe est choisie et que le calque est à l'écran.
 *
 * Pur : aucun React, aucune langue (les noms viennent de `TacticalText`).
 */
import { nearestChip, type ViewFloorState } from '@/lib/replay/reliefViewLogic'

import type { TacticalText } from './i18n'

/** Les calques dessinés qui ne portent pas la hauteur, dans l'ordre de leur mention. */
export type CalqueSansHauteur = 'chaleur' | 'tueurs' | 'coequipiers'

/** Ce qui est à l'écran et ne porte pas la hauteur. */
export interface CalquesAffiches {
  /** La chaleur lissée de la lecture de placement est peinte. */
  chaleur: boolean
  /** La couche des tueurs et victimes de la zone choisie est peinte. */
  tueurs: boolean
  /** La scène des coéquipiers (nuage, instantané, séquence, cercle du radar) est peinte. */
  coequipiers: boolean
}

/**
 * calquesSansHauteur : les calques à nommer dans la légende. Rien sans coupe (`cut === null`) : « Tout » montre
 * tous les étages, aucun calque n'est alors trompeur.
 */
export function calquesSansHauteur(cut: number | null, affiches: CalquesAffiches): CalqueSansHauteur[] {
  if (cut === null) return []
  const ordre: CalqueSansHauteur[] = ['chaleur', 'tueurs', 'coequipiers']
  return ordre.filter((calque) => affiches[calque])
}

/** Le nom d'un calque sans hauteur, dans la langue de la page. */
function nomDuCalque(t: TacticalText, calque: CalqueSansHauteur): string {
  const noms: Record<CalqueSansHauteur, string> = {
    chaleur: t.noHeightHeat,
    tueurs: t.noHeightKillers,
    coequipiers: t.noHeightMates,
  }
  return noms[calque]
}

/** L'infobulle du choix d'étage : une phrase, les calques concernés en liste. `null` sans calque à nommer. */
export function noteSansHauteur(t: TacticalText, calques: readonly CalqueSansHauteur[]): string | null {
  if (calques.length === 0) return null
  return t.floorNote(calques.map((calque) => nomDuCalque(t, calque)).join(', '))
}

/** Le nom de l'étage que la coupe désigne (le plus proche : « Bas », « Étage 1 »…) ; `null` sans coupe ou sans étage détecté. La pastille du plan le dit. */
export function nomDeLEtage(floor: { state: ViewFloorState; cut: number | null }, rankFmt: (rank: number) => string): string | null {
  if (floor.cut === null || floor.state.state !== 'ready') return null
  const chip = nearestChip(floor.state.chips, floor.cut)
  return chip === null ? null : rankFmt(chip.rank)
}
