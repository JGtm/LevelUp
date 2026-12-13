/**
 * Types PROVISOIRES de la carte « Zones touchées », de même forme que le contrat 3.4 du plan des zones
 * (`PrecisionZones` et `PrecisionZoneState` de l'API). L'API ne les sert pas encore : la page de
 * jonction (F3) les remplace par les réexports de `lib/api/types.ts` et retire ce fichier.
 */

/** `known` : zones lues ; `unknown` : aucun match du périmètre aux zones connues ; `unavailable` : titre sans zones. */
export type PrecisionZoneState = 'known' | 'unknown' | 'unavailable'

/** Touches par zone d'une ligne, sur les matchs aux zones connues. `hits` = somme des huit termes. */
export interface PrecisionZones {
  state: PrecisionZoneState
  hits?: number
  head?: number
  chest?: number
  pelvis?: number
  left_arm?: number
  right_arm?: number
  left_leg?: number
  right_leg?: number
  none?: number
}
