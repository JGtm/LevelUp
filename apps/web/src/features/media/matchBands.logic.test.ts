/**
 * La géométrie des bandes du regroupement « Par match » et le regroupement lui-même : les teintes tournent, le pourtour se lit sur
 * la position réelle des cellules (plusieurs rangées comprises), les médias sans match forment un dernier groupe sans bande.
 */
import { describe, expect, it } from 'vitest'

import type { NormalizedMediaItem } from '@/lib/api/types'

import { getMediaText } from './i18n'
import { buildGroups, GROUP_BY_MATCH, NO_MATCH_GROUP_KEY } from './mediaGroups.logic'
import { BAND_TOKENS, bandEdges, bandToken, sameEdges, type BandCell } from './matchBands.logic'

/** Des cellules rangées en `columns` colonnes, un groupe par entrée de `groups` (nombre de cellules du groupe). */
function grid(columns: number, groups: readonly number[]): BandCell[] {
  const cells: BandCell[] = []
  groups.forEach((count, g) => {
    for (let i = 0; i < count; i++) {
      const n = cells.length
      cells.push({ top: Math.floor(n / columns) * 220, left: (n % columns) * 310, group: `g${g}` })
    }
  })
  return cells
}

describe('bandToken', () => {
  it('fait tourner les cinq teintes de la palette des graphes, dans l’ordre voulu', () => {
    expect(BAND_TOKENS).toEqual(['chart-series-7', 'chart-series-2', 'chart-series-8', 'chart-series-1', 'bonus'])
    expect([0, 1, 2, 3, 4, 5, 6].map(bandToken)).toEqual([...BAND_TOKENS, 'chart-series-7', 'chart-series-2'])
  })
})

describe('bandEdges', () => {
  it('une cellule seule dessine tout son pourtour et ses quatre angles', () => {
    const [e] = bandEdges(grid(5, [1]))
    expect(e).toEqual({ top: true, right: true, bottom: true, left: true, topLeft: true, topRight: true, bottomLeft: true, bottomRight: true })
  })

  it('une bande sur une rangée : le contour passe en haut et en bas, les extrémités ferment la bande', () => {
    const e = bandEdges(grid(5, [3, 2]))
    expect(e[0]).toMatchObject({ top: true, bottom: true, left: true, right: false, topLeft: true, bottomLeft: true, topRight: false })
    expect(e[1]).toMatchObject({ top: true, bottom: true, left: false, right: false, topLeft: false, bottomRight: false })
    expect(e[2]).toMatchObject({ right: true, topRight: true, bottomRight: true, left: false })
  })

  it('une bande sur plusieurs rangées : les cellules intérieures n’ont pas de contour, et la rangée partielle ferme la bande', () => {
    // 4 colonnes : sept cellules du même match = une rangée pleine et trois cellules dessous.
    const e = bandEdges(grid(4, [7]))
    // Rangée du haut : contour en haut, jamais en bas au-dessus d'une voisine du même match.
    expect(e[0]).toMatchObject({ top: true, bottom: false, left: true, topLeft: true, bottomLeft: false })
    expect(e[1]).toMatchObject({ top: true, bottom: false, left: false, right: false })
    // Au-dessus du vide (colonne 3) : le contour passe en bas, l'angle est arrondi.
    expect(e[3]).toMatchObject({ top: true, bottom: true, right: true, topRight: true, bottomRight: true })
    // Rangée du bas : contour en bas, angle bas-gauche arrondi sur la première, bas-droite sur la dernière.
    expect(e[4]).toMatchObject({ top: false, bottom: true, left: true, bottomLeft: true, topLeft: false })
    expect(e[6]).toMatchObject({ top: false, bottom: true, right: true, bottomRight: true, topRight: false })
  })

  it('deux bandes voisines gardent chacune leur contour sur la frontière', () => {
    const e = bandEdges(grid(5, [2, 2]))
    expect(e[1].right).toBe(true)
    expect(e[2].left).toBe(true)
  })

  it('lit la même rangée à un pixel près', () => {
    const cells: BandCell[] = [
      { top: 100, left: 0, group: 'a' },
      { top: 100.4, left: 300, group: 'a' },
    ]
    const e = bandEdges(cells)
    expect(e[0].right).toBe(false)
    expect(e[1].left).toBe(false)
  })

  it('ne rend rien sans cellule', () => {
    expect(bandEdges([])).toEqual([])
  })
})

describe('sameEdges', () => {
  it('compare deux pourtours', () => {
    const a = bandEdges(grid(3, [2]))
    expect(sameEdges(a, bandEdges(grid(3, [2])))).toBe(true)
    expect(sameEdges(a, bandEdges(grid(3, [3])))).toBe(false)
    expect(sameEdges(a, bandEdges(grid(1, [2])))).toBe(false)
  })
})

function media(file: string, matchId: string | null): NormalizedMediaItem {
  return {
    basename: file,
    file_path: `/media/${file}`,
    kind: 'screenshot',
    thumbnail_path: null,
    match_id: matchId,
    capture_end_utc: null,
    match_start_time: null,
    section: 'mine',
    owner_gamertag: null,
    map_name: null,
    mode_name: null,
    liked: false,
    like_count: 0,
  }
}

describe('buildGroups — par match', () => {
  const text = getMediaText('fr')

  it('rassemble les médias d’un match, dans l’ordre où les matchs apparaissent, sans libellé', () => {
    const groups = buildGroups(
      [media('a1', 'm1'), media('b1', 'm2'), media('a2', 'm1'), media('c1', 'm3'), media('b2', 'm2')],
      GROUP_BY_MATCH,
      text,
      'fr',
    )
    expect(groups.map((g) => [g.key, g.items.map((i) => i.basename)])).toEqual([
      ['match:m1', ['a1', 'a2']],
      ['match:m2', ['b1', 'b2']],
      ['match:m3', ['c1']],
    ])
    expect(groups.every((g) => g.label === '')).toBe(true)
  })

  it('met les médias sans match dans un dernier groupe, sans bande', () => {
    const groups = buildGroups([media('x', null), media('a1', 'm1'), media('y', null)], GROUP_BY_MATCH, text, 'fr')
    expect(groups.map((g) => g.key)).toEqual(['match:m1', NO_MATCH_GROUP_KEY])
    expect(groups[1].items.map((i) => i.basename)).toEqual(['x', 'y'])
  })

  it('ne change pas les autres regroupements', () => {
    expect(buildGroups([media('a', 'm1')], '', text, 'fr')).toEqual([{ key: '__all__', label: '', items: [media('a', 'm1')] }])
    expect(buildGroups([], GROUP_BY_MATCH, text, 'fr')).toEqual([{ key: '__all__', label: '', items: [] }])
  })
})
