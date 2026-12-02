/**
 * MediaMatchBands — les bandes teintées du regroupement « Par match » : une cellule par vignette, une teinte par match (qui
 * tourne), pas de bande pour les médias sans match, et le contour calculé sur la mise en page réelle. jsdom ne fait pas de mise en
 * page : les positions des cellules sont simulées (trois colonnes).
 */
import { render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import type { NormalizedMediaItem } from '@/lib/api/types'

import { MediaMatchBands } from './MediaMatchBands'
import { NO_MATCH_GROUP_KEY, type MediaGroup } from './mediaGroups.logic'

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

const GROUPS: MediaGroup[] = [
  { key: 'match:m1', label: '', items: [media('a1', 'm1'), media('a2', 'm1'), media('a3', 'm1'), media('a4', 'm1')] },
  { key: 'match:m2', label: '', items: [media('b1', 'm2')] },
  { key: NO_MATCH_GROUP_KEY, label: '', items: [media('x', null)] },
]

const COLUMNS = 3
const original = {
  top: Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetTop'),
  left: Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetLeft'),
}

/** Place les enfants d'une liste sur une grille de trois colonnes. */
function layOutInColumns() {
  const index = (el: HTMLElement) => Array.from(el.parentElement?.children ?? []).indexOf(el)
  Object.defineProperty(HTMLElement.prototype, 'offsetTop', { configurable: true, get(this: HTMLElement) { return Math.floor(index(this) / COLUMNS) * 220 } })
  Object.defineProperty(HTMLElement.prototype, 'offsetLeft', { configurable: true, get(this: HTMLElement) { return (index(this) % COLUMNS) * 310 } })
}

beforeEach(layOutInColumns)
afterEach(() => {
  if (original.top) Object.defineProperty(HTMLElement.prototype, 'offsetTop', original.top)
  else delete (HTMLElement.prototype as unknown as Record<string, unknown>).offsetTop
  if (original.left) Object.defineProperty(HTMLElement.prototype, 'offsetLeft', original.left)
  else delete (HTMLElement.prototype as unknown as Record<string, unknown>).offsetLeft
})

/** Les épaisseurs du contour, haut, droite, bas, gauche. */
function sides(outline: HTMLElement): string[] {
  const { borderTopWidth, borderRightWidth, borderBottomWidth, borderLeftWidth } = outline.style
  return [borderTopWidth, borderRightWidth, borderBottomWidth, borderLeftWidth]
}

function renderBands() {
  render(<MediaMatchBands groups={GROUPS} renderItem={(item) => <div data-testid={`card-${item.basename}`}>{item.basename}</div>} />)
  return within(screen.getByTestId('media-match-bands'))
}

describe('MediaMatchBands', () => {
  it('pose chaque vignette dans une cellule, dans l’ordre des groupes, sans pastille de libellé', () => {
    const list = renderBands()
    expect(list.getAllByRole('listitem').map((li) => li.textContent)).toEqual(['a1', 'a2', 'a3', 'a4', 'b1', 'x'])
    expect(list.queryByRole('heading')).toBeNull()
  })

  it('teinte chaque match d’une teinte de la palette des graphes (fond à 10 %), qui tourne ; rien pour les médias sans match', () => {
    const list = renderBands()
    const items = list.getAllByRole('listitem')
    expect(items[0].style.backgroundColor).toContain('var(--ac-chart-series-7) 10%')
    expect(items[3].style.backgroundColor).toContain('var(--ac-chart-series-7) 10%')
    expect(items[4].style.backgroundColor).toContain('var(--ac-chart-series-2) 10%')
    expect(items[5].style.backgroundColor).toBe('')
    expect(items[5].querySelector('[data-band-outline]')).toBeNull()
  })

  it('dessine le contour à 40 % sur les côtés sans voisine du même match, et arrondit les angles extérieurs', () => {
    const list = renderBands()
    const items = list.getAllByRole('listitem')
    // Cellule 0 : coin haut-gauche de la bande de quatre sur trois colonnes.
    const outline0 = items[0].querySelector('[data-band-outline]') as HTMLElement
    expect(outline0.style.borderColor).toContain('var(--ac-chart-series-7) 40%')
    expect(sides(outline0)).toEqual(['1px', '0px', '0px', '1px'])
    expect(items[0].style.borderTopLeftRadius).toBe('12px')
    expect(items[0].style.borderBottomLeftRadius).toBe('0px')
    // Cellule 1 : milieu de la rangée du haut, la voisine du dessous n'existe pas (colonne 1 de la rangée 2 est « b1 »).
    const outline1 = items[1].querySelector('[data-band-outline]') as HTMLElement
    expect(sides(outline1)).toEqual(['1px', '0px', '1px', '0px'])
    // Cellule 3 : seule de la rangée du bas pour son match, au-dessous de la 0, et voisine du match suivant à sa droite.
    const outline3 = items[3].querySelector('[data-band-outline]') as HTMLElement
    expect(sides(outline3)).toEqual(['0px', '1px', '1px', '1px'])
    expect(items[3].style.borderBottomLeftRadius).toBe('12px')
    // Cellule 4 : un match d'une vignette, contour complet.
    const outline4 = items[4].querySelector('[data-band-outline]') as HTMLElement
    expect(sides(outline4)).toEqual(['1px', '1px', '1px', '1px'])
  })
})
