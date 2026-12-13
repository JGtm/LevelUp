/** Textes du bloc « Précision » en anglais américain (contrat : `PrecisionText`). */
import type { PrecisionText } from '../precisionBlock.text'

/** Anglais : 1 seul au singulier. */
const enPlural = (n: number, one: string, many: string) => (n === 1 ? one : many)

export const EN_PRECISION_TEXT: PrecisionText = {
  title: 'Accuracy',
  allWeapons: 'All weapons',
  infoHeadCapable:
    'Accuracy: hits over shots, all weapons from the game’s counter. Head share: headshot hits over hits from weapons that can headshot; slightly underestimated (about 7% of headshots are not seen), never inflated.',
  infoNoHead: 'Accuracy: hits over shots, from the game’s counter.',
  shots: (count, n) => `${count} ${enPlural(n, 'shot', 'shots')}`,
  hits: (count, n) => `${count} ${enPlural(n, 'hit', 'hits')}`,
  matches: (count, n) => `${count} ${enPlural(n, 'match', 'matches')}`,
  legendHead: 'Head',
  legendBody: 'Body',
  legendMiss: 'Missed',
  legendUnknown: 'Head or body unknown',
  legendApprox: '≈ estimated',
  legendHit: 'Hit',
  captionHeadShare: (pct) => `heads ${pct} of hits`,
  captionNoHead: 'no headshots',
  captionHeadUnknown: 'heads —',
  tipAccuracy: (pct, hits, approximate) => `Accuracy ${approximate ? '≈ ' : ''}${pct} (${hits})`,
  tipHeadWeapon: (pct, headHits) => `Heads ${pct} of hits (${headHits})`,
  tipHeadTotal: (pct, headHits) => `Heads ${pct} of hits from headshot weapons (${headHits})`,
  tipNoHead: 'Weapon cannot headshot',
  tipHeadUnknown: 'Heads unknown: incomplete film',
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
