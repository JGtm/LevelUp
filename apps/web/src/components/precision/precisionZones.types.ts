/** Clés du bloc « Précision » décomposé par zone : les zones affichées d'une ligne, puis « sans zone ». */
import { HIT_ZONE_GROUPS, type HitZoneGroup } from '@/components/hitzones/spartanShape'

/** Les six termes affichés d'une ligne : les cinq zones du corps (bras réunis, jambes réunies), puis « sans zone ». */
export type PrecisionZoneKey = HitZoneGroup | 'none'

export const PRECISION_ZONE_ORDER: readonly PrecisionZoneKey[] = [...HIT_ZONE_GROUPS, 'none']
