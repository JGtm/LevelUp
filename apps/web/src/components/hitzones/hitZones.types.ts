/**
 * Types de la carte « Zones touchées » : `PrecisionZones` est le contrat de l'API (`lib/api/types.ts`) ;
 * `PrecisionZoneState` en nomme les trois valeurs d'état.
 */
import type { PrecisionZones } from '@/lib/api/types'

export type { PrecisionZones }

/** `known` : zones lues ; `unknown` : aucun match du périmètre aux zones connues ; `unavailable` : titre sans zones. */
export type PrecisionZoneState = 'known' | 'unknown' | 'unavailable'
