/** Textes du bloc « Précision » en anglais américain (contrat : `PrecisionText`). */
import type { PrecisionText } from '../precisionBlock.text'

/** Anglais : 1 seul au singulier. */
const enPlural = (n: number, one: string, many: string) => (n === 1 ? one : many)

export const EN_PRECISION_TEXT: PrecisionText = {
  title: 'Accuracy',
  infoZones:
    'Accuracy: hits over shots, all weapons from the game’s counter. Zones: share of hits per body zone of the target, from the film, over the matches whose film gives the zones.',
  infoNoZones: 'Accuracy: hits over shots, from the game’s counter.',
  shots: (count, n) => `${count} ${enPlural(n, 'shot', 'shots')}`,
  hits: (count, n) => `${count} ${enPlural(n, 'hit', 'hits')}`,
  matches: (count, n) => `${count} ${enPlural(n, 'match', 'matches')}`,
  weapons: (count, n) => `${count} ${enPlural(n, 'weapon', 'weapons')}`,
  otherRoles: 'Other',
  filterAll: 'All',
  filterLabel: 'Filter by weapon role',
  classesLegend: 'Weapon classes',
  zones: {
    head: 'Head',
    chest: 'Torso',
    pelvis: 'Pelvis',
    arms: 'Arms',
    legs: 'Legs',
    none: 'No zone',
  },
  legendMiss: 'Missed',
  legendApprox: '≈ estimated',
  legendHit: 'Hit',
  captionHeadShare: (pct) => `heads ${pct} of hits`,
  captionHeadUnknown: 'heads —',
  captionNoZone: 'no zone',
  tipAccuracy: (pct, hits, approximate) => `Accuracy ${approximate ? '≈ ' : ''}${pct} (${hits})`,
  tipHead: (pct, headHits) => `Heads ${pct} of hits (${headHits})`,
  tipHeadUnknown: 'Heads unknown: incomplete film',
  tipHeadNoZone: 'Heads: no zone',
  ariaZones: (list) => `Hit zones: ${list}`,
  tipSegmentTitle: (label, zone) => `${label} · ${zone}`,
  tipSegmentBody: (hits, pctOfHits, pctOfShots) => `${hits}: ${pctOfHits} of hits, ${pctOfShots} of shots`,
  tipMiss: (count, n, pctOfShots) => `${count} missed ${enPlural(n, 'shot', 'shots')}: ${pctOfShots} of shots`,
  offNotInSession: 'not used in this session',
  offWeaponUnused: 'weapon not used',
  offFilmIncomplete: 'incomplete film',
  sortBy: 'Sort by',
  sortShots: 'Number of shots',
  sortAccuracy: 'Accuracy',
  sortDescAria: 'Descending, switch to ascending',
  sortAscAria: 'Ascending, switch to descending',
  sortDescTitle: 'Descending',
  sortAscTitle: 'Ascending',
  noticeIncomplete:
    'This match’s film is incomplete: no per-weapon detail, no head share. Accuracy comes from the game’s counter.',
  noticeUnread:
    'This match’s film has not been read: no per-weapon detail, no head share. Accuracy comes from the game’s counter.',
}
