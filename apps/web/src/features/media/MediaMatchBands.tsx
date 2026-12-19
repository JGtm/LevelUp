/**
 * MediaMatchBands — LA GALERIE REGROUPÉE PAR MATCH : la même mosaïque (mêmes colonnes, mêmes vignettes), où chaque match porte une
 * bande teintée continue qui comble l'espace entre ses vignettes, sur plusieurs rangées comprises, avec un contour d'1 px.
 * Pas de pastille de libellé : le pied de vignette dit déjà la carte et la date. Les médias sans match, en dernier, n'ont pas de
 * bande.
 *
 * Chaque vignette vit dans une cellule au remplissage de 8 px (qui remplace la gouttière de la grille) ; le contour et les angles
 * arrondis de la bande se calculent sur la position réelle des cellules (`bandEdges`), après chaque mise en page et à chaque
 * changement de largeur, car le nombre de colonnes en dépend. Teintes et géométrie : `matchBands.logic`.
 */
import { useCallback, useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode } from 'react'

import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import type { NormalizedMediaItem } from '@/lib/api/types'
import { useObservedWidth } from '@/lib/layout/useObservedWidth'

import { NO_MATCH_GROUP_KEY, type MediaGroup } from './mediaGroups.logic'
import {
  BAND_FILL_PERCENT,
  BAND_OUTLINE_PERCENT,
  BAND_RADIUS_PX,
  bandEdges,
  bandToken,
  sameEdges,
  type BandEdge,
} from './matchBands.logic'

/** Les colonnes de la galerie : celles de la grille sans regroupement. */
const GRID_CLASS = 'grid grid-cols-2 @grille-sm/page:grid-cols-3 @grille-md/page:grid-cols-4 @grille-lg/page:grid-cols-5 @grille-xl/page:grid-cols-6'

interface Cell {
  item: NormalizedMediaItem
  group: string
  /** Rang de la teinte de la bande ; `null` : pas de bande (médias sans match). */
  tint: number | null
}

function mix(token: ReturnType<typeof bandToken>, percent: number): string {
  return `color-mix(in srgb, ${tokenCssVar(token)} ${percent}%, transparent)`
}

function cellStyle(tint: number | null, edge: BandEdge | undefined): CSSProperties | undefined {
  if (tint === null) return undefined
  const r = (on: boolean | undefined) => (on ? BAND_RADIUS_PX : 0)
  return {
    backgroundColor: mix(bandToken(tint), BAND_FILL_PERCENT),
    borderTopLeftRadius: r(edge?.topLeft),
    borderTopRightRadius: r(edge?.topRight),
    borderBottomLeftRadius: r(edge?.bottomLeft),
    borderBottomRightRadius: r(edge?.bottomRight),
  }
}

/** Le contour d'1 px de la bande, posé sur les côtés de la cellule qui n'ont pas de voisine du même match. */
function Outline({ tint, edge }: { tint: number; edge: BandEdge }) {
  const w = (on: boolean) => (on ? '1px' : '0')
  return (
    <span
      aria-hidden="true"
      data-band-outline=""
      className="pointer-events-none absolute inset-0"
      style={{
        borderStyle: 'solid',
        borderColor: mix(bandToken(tint), BAND_OUTLINE_PERCENT),
        borderWidth: `${w(edge.top)} ${w(edge.right)} ${w(edge.bottom)} ${w(edge.left)}`,
        borderRadius: 'inherit',
      }}
    />
  )
}

export interface MediaMatchBandsProps {
  /** Un groupe par match, puis le groupe des médias sans match (`mediaGroups.logic`). */
  groups: readonly MediaGroup[]
  renderItem: (item: NormalizedMediaItem) => ReactNode
}

export function MediaMatchBands({ groups, renderItem }: MediaMatchBandsProps) {
  const cells = useMemo<Cell[]>(() => {
    let tint = 0
    return groups.flatMap((g) => {
      const t = g.key === NO_MATCH_GROUP_KEY ? null : tint++
      return g.items.map((item) => ({ item, group: g.key, tint: t }))
    })
  }, [groups])

  const list = useRef<HTMLUListElement | null>(null)
  const { width, ref: observeRef } = useObservedWidth()
  // `observeRef` est le setter d'un état : stable, donc le rappel de `ref` ne se rejoue pas à chaque rendu.
  const setList = useCallback(
    (el: HTMLUListElement | null) => {
      list.current = el
      observeRef(el)
    },
    [observeRef],
  )
  const [edges, setEdges] = useState<BandEdge[]>([])

  // Le pourtour se lit sur la mise en page réelle, avant la peinture : à chaque changement des cellules ou de la largeur.
  useLayoutEffect(() => {
    const ul = list.current
    if (!ul) return
    const measured = Array.from(ul.children).map((el, i) => ({
      top: Math.round((el as HTMLElement).offsetTop),
      left: Math.round((el as HTMLElement).offsetLeft),
      group: cells[i]?.group ?? '',
    }))
    const next = bandEdges(measured)
    setEdges((prev) => (sameEdges(prev, next) ? prev : next))
  }, [cells, width])

  return (
    <ul ref={setList} className={GRID_CLASS} data-testid="media-match-bands">
      {cells.map((cell, i) => {
        const edge = edges[i]
        return (
          <li
            key={cell.item.file_path}
            data-band-group={cell.group}
            className="relative min-w-0 p-2"
            style={cellStyle(cell.tint, edge)}
          >
            {renderItem(cell.item)}
            {cell.tint !== null && edge && <Outline tint={cell.tint} edge={edge} />}
          </li>
        )
      })}
    </ul>
  )
}
