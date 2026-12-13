/** Textes de la carte « Zones touchées » en français (contrat : `HitZonesText`). */
import type { HitZonesText } from '../hitZones.text'

export const FR_HIT_ZONES_TEXT: HitZonesText = {
  title: 'Zones touchées',
  info: 'Part des touches reçue par chaque zone du corps de la cible, d’après le film. Gauche et droite sont celles de la cible. Les touches dont le film ne donne pas la zone sont comptées à part.',
  weaponList: 'Arme',
  allWeapons: 'Toutes armes',
  hits: (count, n) => `${count} ${n < 2 ? 'touche' : 'touches'}`,
  figureAria: (weapon) => `Silhouette d’un Spartan, zones touchées : ${weapon}`,
  unknownMessage: 'Zones inconnues pour ces matchs : film sans zone',
  noneLabel: 'Sans zone',
  noneTip: (pct, count) => `Sans zone · ${pct} des touches (${count})\nLe film ne dit pas quelle zone a été touchée`,
  frontCaption: 'Vue de face : la droite de la cible est à gauche de l’écran.',
  rampLabel: 'Part des touches',
  zoneTip: (zone, pct, count) => `${zone} · ${pct} des touches (${count})`,
  zoneTipUnknown: (zone) => `${zone} · zone inconnue, film sans zone`,
  stepBelow: (edge) => `< ${edge}`,
  stepBetween: (from, to) => `${from}–${to}`,
  stepFrom: (edge) => `≥ ${edge}`,
  zones: {
    head: 'Tête',
    chest: 'Torse',
    pelvis: 'Bassin',
    left_arm: 'Bras gauche',
    right_arm: 'Bras droit',
    left_leg: 'Jambe gauche',
    right_leg: 'Jambe droite',
  },
}
