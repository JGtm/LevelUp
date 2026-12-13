/** Clés du bloc « Précision » décomposé par zone : les huit termes d'une ligne de l'API (contrat de `lib/api/types.ts`). */
import type { HitZoneKey } from '@/components/hitzones/spartanShape'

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

