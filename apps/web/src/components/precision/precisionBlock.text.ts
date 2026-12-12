/**
 * Textes du bloc « Précision » : chaque langue de `config/locales.toml` figure ici, la parité est tenue
 * par le typage `Record<Locale, PrecisionText>`. Les textes de l'aide (i) et des infobulles sont ceux
 * du plan de l'affichage de la précision (4.1 et 4.8) ; l'anglais est américain.
 *
 * Les nombres arrivent déjà formatés (`count`, `pct`) : les fonctions ne choisissent que le singulier
 * ou le pluriel, sur la valeur brute `n`.
 */
import type { Locale } from '@/lib/i18n/locale'

export interface PrecisionText {
  title: string
  allWeapons: string
  /** Aide (i) : titre qui fournit la tête (Halo Infinite), titre qui ne la fournit pas (Halo 5). */
  infoHeadCapable: string
  infoNoHead: string
  shots: (count: string, n: number) => string
  hits: (count: string, n: number) => string
  matches: (count: string, n: number) => string
  /** Légende. */
  legendHead: string
  legendBody: string
  legendMiss: string
  legendUnknown: string
  legendApprox: string
  legendHit: string
  /** Petit texte sous la valeur. */
  captionHeadShare: (pct: string) => string
  captionNoHead: string
  captionHeadUnknown: string
  /** Infobulle d'une ligne. */
  tipAccuracy: (pct: string, hits: string, approximate: boolean) => string
  tipHeadWeapon: (pct: string, headHits: string) => string
  tipHeadTotal: (pct: string, headHits: string) => string
  tipNoHead: string
  tipHeadUnknown: string
  /** Ligne grisée : à la place de la barre. */
  offNotInSession: string
  offWeaponUnused: string
  offFilmIncomplete: string
  /** Commande de tri. */
  sortBy: string
  sortShots: string
  sortAccuracy: string
  sortDescAria: string
  sortAscAria: string
  sortDescTitle: string
  sortAscTitle: string
  /** Cadre pointillé d'un match sans détail par arme (4.2). */
  noticeIncomplete: string
  noticeUnread: string
}

/** Français : 0 et 1 au singulier. */
const frPlural = (n: number, one: string, many: string) => (n < 2 ? one : many)
/** Anglais : 1 seul au singulier. */
const enPlural = (n: number, one: string, many: string) => (n === 1 ? one : many)

export const PRECISION_TEXT: Record<Locale, PrecisionText> = {
  fr: {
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
  },
  en: {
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
  },
}
