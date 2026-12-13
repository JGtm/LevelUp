/** Textes du bloc « Précision » en français (contrat : `PrecisionText`). */
import type { PrecisionText } from '../precisionBlock.text'

/** Français : 0 et 1 au singulier. */
const frPlural = (n: number, one: string, many: string) => (n < 2 ? one : many)

export const FR_PRECISION_TEXT: PrecisionText = {
  title: 'Précision',
  allWeapons: 'Toutes armes',
  infoHeadCapable:
    'Précision : touches sur tirs, toutes armes d’après le compteur du jeu. Part des têtes : touches à la tête sur touches des armes qui peuvent toucher la tête ; un peu sous-estimée (environ 7 % des têtes ne sont pas vues), jamais gonflée.',
  infoNoHead: 'Précision : touches sur tirs, d’après le compteur du jeu.',
  shots: (count, n) => `${count} ${frPlural(n, 'tir', 'tirs')}`,
  hits: (count, n) => `${count} ${frPlural(n, 'touche', 'touches')}`,
  matches: (count, n) => `${count} ${frPlural(n, 'match', 'matchs')}`,
  legendHead: 'Tête',
  legendBody: 'Corps',
  legendMiss: 'Manqué',
  legendUnknown: 'Tête ou corps inconnu',
  legendApprox: '≈ estimé',
  legendHit: 'Touché',
  captionHeadShare: (pct) => `têtes ${pct} des touches`,
  captionNoHead: 'sans tête',
  captionHeadUnknown: 'têtes —',
  tipAccuracy: (pct, hits, approximate) => `Précision ${approximate ? '≈ ' : ''}${pct} (${hits})`,
  tipHeadWeapon: (pct, headHits) => `Têtes ${pct} des touches (${headHits})`,
  tipHeadTotal: (pct, headHits) => `Têtes ${pct} des touches d’armes à tête (${headHits})`,
  tipNoHead: 'Arme sans tir à la tête',
  tipHeadUnknown: 'Têtes inconnues : film incomplet',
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
