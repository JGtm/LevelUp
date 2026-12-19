/**
 * ExplorerMatchesTable — colonne Carte : vignette en fond de cellule (`MapNameCell`, traitement
 * `dense`) quand la ligne porte `map_thumb_url`, cellule d'avant sinon.
 */
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, screen } from '@testing-library/react'

// TanStack Router : <Link> exige un RouterProvider, absent en test unitaire (patron de
// ExplorerMatchesTable.test.tsx).
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  type LinkStubProps = { children?: React.ReactNode; to: string } & React.AnchorHTMLAttributes<HTMLAnchorElement>
  return {
    ...actual,
    Link: ({ children, to, ...rest }: LinkStubProps) => (
      <a href={to} {...rest}>
        {children}
      </a>
    ),
  }
})

import { renderWithProviders } from '@/test/render-utils'
import type { ExplorerMatchRow } from '@/lib/api/types'

import { ExplorerMatchesTable } from './ExplorerMatchesTable'

function makeRow(i: number, overrides: Partial<ExplorerMatchRow> = {}): ExplorerMatchRow {
  return {
    match_id: `match-${i}`,
    start_time: '2026-05-26T12:00:00Z',
    start_time_label: `2026-05-26 12:0${i}`,
    map_ui: `Map${i}`,
    mode_ui: 'Slayer',
    playlist_label: 'Quick Play',
    outcome: 'win',
    outcome_code: 2,
    score_label: '50-30',
    is_with_friends: false,
    experience_type_label: 'PvP',
    kills: 10,
    deaths: 5,
    assists: 3,
    kda: 2.1,
    ...overrides,
  }
}

/** Ordre des lignes du tbody, identifiées par le nom de carte qu'elles contiennent. */
function bodyMapOrder(names: string[]): string[] {
  const tbody = screen.getByTestId('explorer-matches-table').querySelector('tbody')
  return Array.from(tbody?.querySelectorAll('tr') ?? []).map((tr) => names.find((n) => tr.textContent?.includes(n)) ?? '?')
}

describe('ExplorerMatchesTable — colonne Carte (vignette en fond de cellule)', () => {
  const THUMB = '/api/v1/assets/maps/halo_infinite/streets/thumb'

  it('la ligne porte map_thumb_url : image décorative sous voile, nom lisible et tronqué comme avant', () => {
    const row = makeRow(1, { map_ui: 'Une carte au nom très long', map_thumb_url: THUMB })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    const img = document.querySelector(`tbody img[src="${THUMB}"]`) as HTMLImageElement
    expect(img).not.toBeNull()
    expect(img).toHaveAttribute('alt', '')
    expect(img).toHaveAttribute('aria-hidden', 'true')
    const td = img.closest('td') as HTMLElement
    // Cellule positionnée (l'image et le voile la remplissent), sans arrondi ajouté.
    expect(td).toHaveClass('relative')
    expect(td.className).not.toMatch(/rounded/)
    // Traitement `dense` : voile 55 % et nom sur voile ; troncature et infobulle inchangées.
    expect(td.querySelector('span[aria-hidden][class*="bg-scrim/55"]')).not.toBeNull()
    // Survol : la ligne est un groupe NOMMÉ, le voile s'allège quand elle est survolée. Le groupe
    // anonyme `group` est celui des icônes des cellules voisines : la ligne ne doit pas le porter.
    const tr = td.closest('tr') as HTMLElement
    expect(tr).toHaveClass('group/row')
    expect(tr).not.toHaveClass('group')
    expect(td.querySelector('span[aria-hidden]')?.className).toContain('group-hover/row:bg-scrim/45')
    expect(td.querySelector('span[aria-hidden]')?.className).not.toMatch(/(^|\s)group-hover:/)
    expect(td).toHaveTextContent('Une carte a...')
    expect(td.querySelector('[title="Une carte au nom très long"]')).toHaveClass('text-on-scrim')
  })

  it('les icônes des cellules gardent leur propre groupe : aucune ne dépend du groupe de la ligne', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { map_thumb_url: THUMB })]} playerSlug="me" />)
    const tr = document.querySelector('tbody tr') as HTMLElement
    const icones = Array.from(tr.querySelectorAll('[class*="group-hover:opacity-100"]'))
    expect(icones.length).toBeGreaterThan(0)
    for (const icone of icones) {
      // Le plus proche ancêtre `group` de l'icône est dans sa cellule, jamais la ligne.
      const hote = icone.closest('.group')
      expect(hote).not.toBeNull()
      expect(hote).not.toBe(tr)
      expect(tr.contains(hote)).toBe(true)
    }
  })

  it('sans map_thumb_url : cellule d’avant, sans image ni voile ni positionnement', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { map_ui: 'Alpha' })]} playerSlug="me" />)
    const nom = screen.getByText('Alpha')
    expect(nom).toHaveAttribute('title', 'Alpha')
    expect(nom).not.toHaveClass('text-on-scrim')
    const td = nom.closest('td') as HTMLElement
    expect(td.querySelector('img')).toBeNull()
    expect(td.querySelector('span[aria-hidden]')).toBeNull()
  })

  it('image en erreur : la cellule retombe sur le nom seul', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1, { map_ui: 'Alpha', map_thumb_url: THUMB })]} playerSlug="me" />)
    fireEvent.error(document.querySelector(`tbody img[src="${THUMB}"]`) as HTMLImageElement)
    const td = screen.getByText('Alpha').closest('td') as HTMLElement
    expect(td.querySelector('img')).toBeNull()
    expect(td.querySelector('span[aria-hidden]')).toBeNull()
  })

  it('seule la colonne Carte porte une vignette, et le tri par carte reste alphabétique', () => {
    const rows = [
      makeRow(1, { map_ui: 'Charlie', map_thumb_url: THUMB }),
      makeRow(2, { map_ui: 'Alpha', map_thumb_url: THUMB }),
    ]
    renderWithProviders(<ExplorerMatchesTable rows={rows} playerSlug="me" sortable />)
    expect(document.querySelectorAll('tbody img[alt=""][aria-hidden="true"][loading="lazy"]')).toHaveLength(2)
    fireEvent.click(screen.getByRole('button', { name: /carte/i }))
    expect(bodyMapOrder(['Alpha', 'Charlie'])).toEqual(['Alpha', 'Charlie'])
  })
})
