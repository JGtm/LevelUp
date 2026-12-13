/**
 * Types PROVISOIRES du bloc « Précision » décomposé par zone : une ligne de l'API qui porte en plus le champ
 * `zones` du contrat 3.4 du plan des zones. L'API ne le sert pas encore ; la page de jonction (F3) les
 * remplace par les réexports de `lib/api/types.ts` (`PrecisionLine.zones`) et retire ce fichier.
 */
import type { PrecisionZones } from '@/components/hitzones/hitZones.types'
import type { HitZoneKey } from '@/components/hitzones/spartanShape'
import type { PrecisionLine } from '@/lib/api/types'

/** Les huit termes d'une ligne, dans l'ordre du contrat (3.1) : les sept zones du corps, puis « sans zone ». */
export type PrecisionZoneKey = HitZoneKey | 'none'

export const PRECISION_ZONE_ORDER: readonly PrecisionZoneKey[] = [
  'head',
  'chest',
  'pelvis',
  'left_arm',
  'right_arm',
  'left_leg',
  'right_leg',
  'none',
]

/** Une ligne du bloc : la ligne de l'API et ses zones (absentes tant que l'API ne les sert pas). */
export type PrecisionZonedLine = PrecisionLine & { zones?: PrecisionZones }
