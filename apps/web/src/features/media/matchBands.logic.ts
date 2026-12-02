/**
 * matchBands.logic — LA GÉOMÉTRIE DES BANDES du regroupement « Par match » de la galerie, hors de tout composant.
 *
 * LA MOSAÏQUE NE CHANGE PAS : les vignettes gardent leur gabarit et leurs colonnes. Chaque vignette vit dans une cellule dont le
 * remplissage de 8 px remplace la gouttière de 16 px de la grille ; les cellules d'un même match, sans espace entre elles,
 * forment une bande teintée continue, qui comble l'espace entre les vignettes, sur plusieurs rangées comprises. Un contour d'1 px
 * suit le pourtour de la bande, et ses angles extérieurs sont arrondis.
 *
 * LE POURTOUR SE CALCULE SUR LA POSITION RÉELLE DES CELLULES (`bandEdges`) : le nombre de colonnes dépend de la largeur, donc
 * c'est le navigateur qui dit quelle cellule a une voisine du même match au-dessus, en dessous, à gauche ou à droite.
 *
 * LES TEINTES tournent sur cinq jetons de la palette catégorielle des graphes (ni vert ni rouge de résultat, ni couleur d'équipe),
 * dans un ordre qui évite deux voisines proches : fond à 10 %, contour à 40 %.
 */
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'

/** Les teintes des bandes, dans l'ordre où elles tournent. */
export const BAND_TOKENS: readonly SemanticToken[] = ['chart-series-7', 'chart-series-2', 'chart-series-8', 'chart-series-1', 'bonus']

/** Part du jeton dans le fond d'une bande, et dans son contour. */
export const BAND_FILL_PERCENT = 10
export const BAND_OUTLINE_PERCENT = 40

/** Rayon des angles extérieurs d'une bande, en pixels. */
export const BAND_RADIUS_PX = 12

/** Le jeton de la bande d'un rang de groupe : les cinq teintes tournent. */
export function bandToken(index: number): SemanticToken {
  return BAND_TOKENS[((index % BAND_TOKENS.length) + BAND_TOKENS.length) % BAND_TOKENS.length]
}

/** Une cellule de la grille : où elle est, et à quel groupe (match) elle appartient. */
export interface BandCell {
  top: number
  left: number
  group: string
}

/**
 * Ce qu'une cellule dessine de sa bande : les côtés où le contour passe (aucune voisine du même groupe de ce côté), et les
 * angles arrondis (ceux dont les deux côtés sont ouverts).
 */
export interface BandEdge {
  top: boolean
  right: boolean
  bottom: boolean
  left: boolean
  topLeft: boolean
  topRight: boolean
  bottomLeft: boolean
  bottomRight: boolean
}

/** Deux positions à moins d'un pixel appartiennent à la même rangée ou à la même colonne. */
function rank(values: readonly number[]): Map<number, number> {
  const sorted = [...values].sort((a, b) => a - b)
  const ranks = new Map<number, number>()
  let last = Number.NEGATIVE_INFINITY
  let n = -1
  for (const v of sorted) {
    if (v - last > 1) n += 1
    ranks.set(v, n)
    last = v
  }
  return ranks
}

/** bandEdges rend, pour chaque cellule dans l'ordre reçu, ce que sa bande dessine. */
export function bandEdges(cells: readonly BandCell[]): BandEdge[] {
  const rows = rank(cells.map((c) => c.top))
  const cols = rank(cells.map((c) => c.left))
  const at = new Map<string, BandCell>()
  for (const c of cells) at.set(`${rows.get(c.top)},${cols.get(c.left)}`, c)

  return cells.map((c) => {
    const r = rows.get(c.top) ?? 0
    const k = cols.get(c.left) ?? 0
    const same = (dr: number, dk: number): boolean => at.get(`${r + dr},${k + dk}`)?.group === c.group
    const up = same(-1, 0)
    const down = same(1, 0)
    const left = same(0, -1)
    const right = same(0, 1)
    return {
      top: !up,
      bottom: !down,
      left: !left,
      right: !right,
      topLeft: !up && !left,
      topRight: !up && !right,
      bottomLeft: !down && !left,
      bottomRight: !down && !right,
    }
  })
}

/** Deux calculs donnent-ils le même pourtour ? Évite de redessiner quand rien n'a bougé. */
export function sameEdges(a: readonly BandEdge[], b: readonly BandEdge[]): boolean {
  return a.length === b.length && a.every((e, i) => (Object.keys(e) as (keyof BandEdge)[]).every((key) => e[key] === b[i][key]))
}
