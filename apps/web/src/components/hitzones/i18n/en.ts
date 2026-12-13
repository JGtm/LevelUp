/** Textes de la carte « Zones touchées » en anglais américain (contrat : `HitZonesText`). */
import type { HitZonesText } from '../hitZones.text'

export const EN_HIT_ZONES_TEXT: HitZonesText = {
  title: 'Hit zones',
  info: 'Share of hits taken by each zone of the target’s body, from the film. Left and right are the target’s. Hits whose zone the film does not give are counted apart.',
  weaponList: 'Weapon',
  allWeapons: 'All weapons',
  hits: (count, n) => `${count} ${n === 1 ? 'hit' : 'hits'}`,
  figureAria: (weapon) => `Spartan silhouette, hit zones: ${weapon}`,
  unknownMessage: 'Zones unknown for these matches: film without zone data',
  noneLabel: 'No zone',
  noneTip: (pct, count) => `No zone · ${pct} of hits (${count})\nThe film does not say which zone was hit`,
  frontCaption: 'Front view: the target’s right is on the left of the screen.',
  rampLabel: 'Share of hits',
  zoneTip: (zone, pct, count) => `${zone} · ${pct} of hits (${count})`,
  zoneTipUnknown: (zone) => `${zone} · zone unknown, film without zone data`,
  stepBelow: (edge) => `< ${edge}`,
  stepBetween: (from, to) => `${from}–${to}`,
  stepFrom: (edge) => `≥ ${edge}`,
  zones: {
    head: 'Head',
    chest: 'Torso',
    pelvis: 'Pelvis',
    left_arm: 'Left arm',
    right_arm: 'Right arm',
    left_leg: 'Left leg',
    right_leg: 'Right leg',
  },
}
