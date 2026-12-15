/** Textes du bloc « Précision » en français (contrat : `PrecisionText`). */
import type { PrecisionText } from '../precisionBlock.text'

/** Français : 0 et 1 au singulier. */
const frPlural = (n: number, one: string, many: string) => (n < 2 ? one : many)

export const FR_PRECISION_TEXT: PrecisionText = {
  title: 'Précision',
  infoZones:
    'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Zones : part des touches par zone du corps de la cible, d’après le film, sur les matchs dont le film donne les zones.',
  infoNoZones: 'Précision : touches sur tirs, d’après le compteur du jeu.',
  shots: (count, n) => `${count} ${frPlural(n, 'tir', 'tirs')}`,
  hits: (count, n) => `${count} ${frPlural(n, 'touche', 'touches')}`,
  matches: (count, n) => `${count} ${frPlural(n, 'match', 'matchs')}`,
  weapons: (count, n) => `${count} ${frPlural(n, 'arme', 'armes')}`,
  otherRoles: 'Autres',
  filterAll: 'Tous',
  filterLabel: 'Filtrer par rôle d’arme',
  classesLegend: 'Classes d’armes',
  zones: {
    head: 'Tête',
    chest: 'Torse',
    pelvis: 'Bassin',
    arms: 'Bras',
    legs: 'Jambes',
    none: 'Sans zone',
  },
  legendMiss: 'Manqué',
  legendApprox: '≈ estimé',
  legendHit: 'Touché',
  captionHeadShare: (pct) => `têtes ${pct} des touches`,
  captionHeadUnknown: 'têtes —',
  captionNoZone: 'sans zone',
  tipAccuracy: (pct, hits, approximate) => `Précision ${approximate ? '≈ ' : ''}${pct} (${hits})`,
  tipHead: (pct, headHits) => `Têtes ${pct} des touches (${headHits})`,
  tipHeadUnknown: 'Têtes inconnues : film incomplet',
  tipHeadNoZone: 'Têtes : sans zone',
  ariaZones: (list) => `Zones touchées : ${list}`,
  tipSegmentTitle: (label, zone) => `${label} · ${zone}`,
  tipSegmentBody: (hits, pctOfHits, pctOfShots) => `${hits} : ${pctOfHits} des touches, ${pctOfShots} des tirs`,
  tipMiss: (count, n, pctOfShots) => `${count} ${frPlural(n, 'tir manqué', 'tirs manqués')} : ${pctOfShots} des tirs`,
  offNotInSession: 'non utilisée dans cette session',
  offWeaponUnused: 'arme non utilisée',
  offFilmIncomplete: 'film incomplet',
  sortBy: 'Trier par',
  sortShots: 'Nombre de tirs',
  sortAccuracy: 'Précision',
  sortDescAria: 'Décroissant, passer en croissant',
  sortAscAria: 'Croissant, passer en décroissant',
  sortDescTitle: 'Décroissant',
  sortAscTitle: 'Croissant',
  noticeIncomplete:
    'Le film de ce match est incomplet : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
  noticeUnread:
    'Le film de ce match n’est pas lu : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
}
