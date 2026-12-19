/**
 * ReplayObjectiveGlyph — LE GLYPHE D'OBJECTIF PORTÉ d'une fiche de joueur : l'icône que la cellule d'objectif de la
 * fiche pose à l'encre courante (drapeau, crâne, couronne du VIP, colline, base, bombe).
 *
 * LES GLYPHES REPRENNENT CEUX DE LA CARTE, forme pour forme : hampe + fanion pour le drapeau, boule à deux orbites
 * pour le crâne (cf. `skullGlyph.ts`), couronne pour le VIP. La couronne est PARTAGÉE avec la carte
 * (`layers/crownGlyph.ts`, qui publie son chemin SVG) ; les autres sont RÉÉCRITES en SVG parce que leurs calques tracent
 * sur un canvas impératif sans exposer de géométrie. Deux écritures d'une même forme, donc — la limite de la règle
 * « ≤ 2 copies », à ne pas franchir sans publier un chemin SVG commun, comme la couronne.
 *
 * Le nom de l'objectif n'est jamais écrit sur la fiche : la phrase est en infobulle (`playerCardFx.titleOf`).
 */
import { CROWN_SVG_PATH } from '../layers/crownGlyph'
import type { ObjectiveMarkKind } from '../model/objectiveMark'

/**
 * Les six glyphes, en repère 16×16.
 *
 * LE CRÂNE ET LA BASE SE CREUSENT PAR `fill-rule="evenodd"` plutôt qu'en repeignant leurs trous
 * à la couleur du fond : un trou peint tiendrait de la couleur exacte de la fiche, qui varie
 * (aplat en vie, teinte rouge en mort, verre du camouflage par-dessus). Évidé, le glyphe
 * laisse voir CE QU'IL Y A derrière, quel que soit ce que les autres effets y ont mis.
 */
const GLYPH_PATHS: Record<ObjectiveMarkKind, string> = {
  // Hampe + fanion — la silhouette du drapeau porté de la carte (cf. flagCarriesLayer).
  flag: 'M4 15.2V1.6a.8.8 0 0 1 1.6 0v13.6a.8.8 0 0 1-1.6 0Z M5.6 2.4h7.6l-1.9 2.9 1.9 2.9H5.6Z',
  // Boule + deux orbites creusées — la forme canonique du crâne (cf. skullGlyph.ts).
  skull: 'M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13Z M5.7 6.2a1.6 1.6 0 1 0 0 3.2 1.6 1.6 0 0 0 0-3.2Z M10.3 6.2a1.6 1.6 0 1 0 0 3.2 1.6 1.6 0 0 0 0-3.2Z',
  // Couronne — le chemin de la couronne de la carte, publié par crownGlyph.ts.
  vip: CROWN_SVG_PATH,
  // Colline : un mamelon posé sur son socle, distinct de la couronne à petite taille.
  hill: 'M1.4 12.6 6.4 3.9a1.8 1.8 0 0 1 3.2 0l5 8.7Z',
  // Base : hexagone évidé, la forme des zones du calque d'objectifs.
  zone: 'M8 1.4l5.7 3.3v6.6L8 14.6 2.3 11.3V4.7Z M8 4.6l3 1.7v3.4L8 11.4 5 9.7V6.3Z',
  // Bombe : corps rond, collier, et mèche partant en biais. La mèche est ce qui la distingue
  // du crâne à cette taille — c'est elle, pas le corps, qui porte l'identification.
  bomb: 'M7.4 5.9a4.6 4.6 0 1 0 0 9.2 4.6 4.6 0 0 0 0-9.2Z M6.3 4.3h2.2v1.6H6.3Z M8.5 4.9c1.4-.6 2.5-1.5 2.9-2.9l1.5.5c-.6 2-2 3.2-3.7 3.9Z',
}

/**
 * Les glyphes faits de pièces qui se CHEVAUCHENT (les perles de la couronne sur ses pointes) :
 * `evenodd` y creuserait les recouvrements. Ils se remplissent en `nonzero`, toutes leurs pièces
 * tracées dans le même sens.
 */
const NONZERO_KINDS: ReadonlySet<ObjectiveMarkKind> = new Set(['vip'])

/** Le glyphe d'un objectif, à l'encre courante, dans un carré de `sizePx`. */
export function ReplayObjectiveGlyph({ kind, sizePx }: { kind: ObjectiveMarkKind; sizePx: number }) {
  return (
    <svg width={sizePx} height={sizePx} viewBox="0 0 16 16" fill="currentColor">
      <path d={GLYPH_PATHS[kind]} fillRule={NONZERO_KINDS.has(kind) ? 'nonzero' : 'evenodd'} />
    </svg>
  )
}
