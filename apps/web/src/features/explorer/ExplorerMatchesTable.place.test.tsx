/**
 * Tests ExplorerMatchesTable — colonne « Placement » : cellule à largeur fixe (place « 3/8 », case réservée au
 * titre MVP ou LVP, vide sans titre), colonne après « Résultat », masquée quand aucune ligne n'a de place, tri
 * sur la place (première place d'abord, lignes sans place en bas).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, ...rest }: { children?: React.ReactNode; to: string } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => (
      <a href={to} {...rest}>
        {children}
      </a>
    ),
  }
})

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { ExplorerMatchesTable } from './ExplorerMatchesTable'
import { makeRow, resetTitleAndWaypointPref } from './ExplorerMatchesTable.fixtures'
import { PLACE_CELL_COLUMNS } from './ExplorerMatchesTable.logic'
import { PlaceCell } from './ExplorerMatchesTable.place'

beforeEach(() => {
  resetTitleAndWaypointPref()
  useAppShellStore.setState({ locale: 'fr' })
})
afterEach(resetTitleAndWaypointPref)

describe('PlaceCell — place au tableau des scores et titre de fin de match', () => {
  it('écrit la place et la taille du lobby : « 3/8 »', () => {
    render(<PlaceCell rank={3} size={8} role={undefined} />)
    expect(screen.getByTestId('place-cell-rank').textContent).toBe('3/8')
  })

  it('écrit la seule place quand la taille du lobby manque', () => {
    render(<PlaceCell rank={3} size={undefined} role={undefined} />)
    expect(screen.getByTestId('place-cell-rank').textContent).toBe('3')
  })

  it('écrit un tiret sans place', () => {
    render(<PlaceCell rank={undefined} size={8} role={undefined} />)
    expect(screen.getByTestId('place-cell-rank').textContent).toBe('-')
  })

  it('pose le badge MVP aux jetons du tableau des scores', () => {
    render(<PlaceCell rank={1} size={8} role="mvp" />)
    const badge = screen.getByTestId('place-cell-badge')
    expect(badge.textContent).toBe('MVP')
    expect(badge.style.backgroundColor).toContain('var(--ac-outcome-win)')
  })

  it('pose le badge LVP aux jetons du tableau des scores', () => {
    render(<PlaceCell rank={8} size={8} role="lvp" />)
    const badge = screen.getByTestId('place-cell-badge')
    expect(badge.textContent).toBe('LVP')
    expect(badge.style.backgroundColor).toContain('var(--ac-outcome-loss)')
  })

  it('suit la langue du shell pour le texte du badge', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(<PlaceCell rank={1} size={8} role="mvp" />)
    expect(screen.getByTestId('place-cell-badge').textContent).toBe('MVP')
  })

  it('sans titre : pas de badge, mais la case qui lui est réservée reste là', () => {
    render(<PlaceCell rank={4} size={8} role={undefined} />)
    expect(screen.queryByTestId('place-cell-badge')).toBeNull()
    expect(screen.getByTestId('place-cell-badge-slot')).toBeInTheDocument()
    expect(screen.getByTestId('place-cell-badge-slot').textContent).toBe('')
  })

  it('largeur fixe : la cellule a la même grille avec ou sans badge, et pour une place à deux chiffres', () => {
    const { container: avec } = render(<PlaceCell rank={1} size={8} role="mvp" />)
    const { container: sans } = render(<PlaceCell rank={12} size={24} role={undefined} />)
    const a = avec.firstElementChild as HTMLElement
    const s = sans.firstElementChild as HTMLElement
    expect(a.style.gridTemplateColumns).toBe(PLACE_CELL_COLUMNS)
    expect(s.style.gridTemplateColumns).toBe(PLACE_CELL_COLUMNS)
    expect(a.className).toBe(s.className)
  })

  it('la place est en chiffres à chasse fixe, alignée à droite, pour que les lignes s’alignent', () => {
    render(<PlaceCell rank={3} size={8} role={undefined} />)
    const rank = screen.getByTestId('place-cell-rank')
    expect(rank.className).toContain('tabular-nums')
    expect(rank.className).toContain('text-right')
  })
})

const RANGS = [
  makeRow(1, { map_ui: 'Alpha', outcome_code: 2, lobby_rank: 3, lobby_size: 8, final_role: undefined }),
  makeRow(2, { map_ui: 'Bravo', outcome_code: 2, lobby_rank: 1, lobby_size: 8, final_role: 'mvp' }),
  makeRow(3, { map_ui: 'Charlie', outcome_code: 3, lobby_rank: 8, lobby_size: 8, final_role: 'lvp' }),
  makeRow(4, { map_ui: 'Delta', outcome_code: 2 }),
]

function bodyMapOrder(names: string[]): string[] {
  const tbody = screen.getByTestId('explorer-matches-table').querySelector('tbody')
  return Array.from(tbody?.querySelectorAll('tr') ?? []).map((tr) => {
    const txt = tr.textContent ?? ''
    return names.find((n) => txt.includes(n)) ?? '?'
  })
}

describe('ExplorerMatchesTable — colonne « Placement »', () => {
  it('s’appelle « Placement » et suit « Résultat »', () => {
    renderWithProviders(<ExplorerMatchesTable rows={RANGS} playerSlug="me" />)
    const heads = screen.getAllByRole('columnheader').map((h) => h.textContent)
    expect(heads.indexOf('Placement')).toBeGreaterThan(-1)
    expect(heads.indexOf('Placement')).toBe(heads.indexOf('Résultat') + 1)
  })

  it('rend la place et le titre de chaque ligne', () => {
    renderWithProviders(<ExplorerMatchesTable rows={RANGS} playerSlug="me" />)
    const ranks = screen.getAllByTestId('place-cell-rank').map((r) => r.textContent)
    expect(new Set(ranks)).toEqual(new Set(['3/8', '1/8', '8/8', '-']))
    expect(screen.getAllByTestId('place-cell-badge').map((b) => b.textContent).sort()).toEqual(['LVP', 'MVP'])
  })

  it('est masquée quand aucune ligne n’a de place (titre sans tableaux finaux, tableau d’un autre écran)', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[RANGS[3]!]} playerSlug="me" />)
    expect(screen.queryByRole('columnheader', { name: 'Placement' })).toBeNull()
    expect(screen.queryByTestId('place-cell-rank')).toBeNull()
  })

  it('la prop columnVisibility du consommateur garde priorité', () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={RANGS} playerSlug="me" columnVisibility={{ lobby_rank: false }} />,
    )
    expect(screen.queryByRole('columnheader', { name: 'Placement' })).toBeNull()
  })

  it('ne trie pas sans `sortable` : en-tête passif', () => {
    renderWithProviders(<ExplorerMatchesTable rows={RANGS} playerSlug="me" />)
    const head = screen.getByRole('columnheader', { name: 'Placement' })
    expect(within(head).queryByRole('button')).toBeNull()
  })

  it('trie sur la place : première place d’abord au 1er clic, lignes sans place toujours en bas', () => {
    const names = ['Alpha', 'Bravo', 'Charlie', 'Delta']
    renderWithProviders(<ExplorerMatchesTable rows={RANGS} playerSlug="me" sortable />)
    const btn = screen.getByRole('button', { name: 'Trier par Placement' })
    fireEvent.click(btn)
    expect(bodyMapOrder(names)).toEqual(['Bravo', 'Alpha', 'Charlie', 'Delta'])
    fireEvent.click(btn)
    expect(bodyMapOrder(names)).toEqual(['Charlie', 'Alpha', 'Bravo', 'Delta'])
  })

  it('trie numériquement : 10e place après 2e, pas avant', () => {
    const names = ['Alpha', 'Bravo', 'Charlie']
    const rows = [
      makeRow(1, { map_ui: 'Alpha', lobby_rank: 10, lobby_size: 24 }),
      makeRow(2, { map_ui: 'Bravo', lobby_rank: 2, lobby_size: 24 }),
      makeRow(3, { map_ui: 'Charlie', lobby_rank: 1, lobby_size: 24 }),
    ]
    renderWithProviders(<ExplorerMatchesTable rows={rows} playerSlug="me" sortable />)
    fireEvent.click(screen.getByRole('button', { name: 'Trier par Placement' }))
    expect(bodyMapOrder(names)).toEqual(['Charlie', 'Bravo', 'Alpha'])
  })

  it('un tableau en pagination serveur ne propose pas ce tri : la place ne vaut que pour la page servie', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={RANGS}
        playerSlug="me"
        sortable
        server={{
          page: 1,
          pageSize: 20,
          total: 4,
          sorting: [{ id: 'start_time', desc: true }],
          sortableColumnIds: ['start_time'],
          onPageChange: () => {},
          onSortingChange: () => {},
        }}
      />,
    )
    const head = screen.getByRole('columnheader', { name: 'Placement' })
    expect(within(head).queryByRole('button')).toBeNull()
  })
})
