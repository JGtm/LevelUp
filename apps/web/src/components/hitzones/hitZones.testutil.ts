import type { PrecisionZones } from './hitZones.types'

/** Espaces insécables et fines : l'écran en met, les attentes écrivent des espaces. */
export const plain = (s: string): string => s.replace(/[\u00a0\u202f]/g, ' ')

/** Un BR75 : 2 067 touches, 703 à la tête (34 %), 144 sans zone (7 %). */
export const BR75: PrecisionZones = {
  state: 'known',
  hits: 2067,
  head: 703,
  chest: 480,
  pelvis: 110,
  left_arm: 170,
  right_arm: 180,
  left_leg: 140,
  right_leg: 140,
  none: 144,
}
