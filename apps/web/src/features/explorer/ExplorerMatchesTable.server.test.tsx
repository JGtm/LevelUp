/**
 * ExplorerMatchesTable — tri et pagination TENUS PAR LE SERVEUR (`server`) : le tableau rend la page
 * reçue telle quelle et relaie les demandes de page et de tri, sans trier ni découper lui-même.
 */
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, params, search, ...rest }: { children?: React.ReactNode; to: string; params?: Record<string, string>; search?: unknown } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) href = href.replace(`$${key}`, value)
      return (
        <a href={href} data-search={search ? JSON.stringify(search) : undefined} {...rest}>
          {children}
        </a>
      )
    },
  }
})

import { renderWithProviders } from '@/test/render-utils'
import type { ExplorerMatchRow } from '@/lib/api/types'

import { ExplorerMatchesTable, type ExplorerServerList } from './ExplorerMatchesTable'

function ligne(i: number, over: Partial<ExplorerMatchRow> = {}): ExplorerMatchRow {
  return {
    match_id: `match-${i}`,
    start_time: '2026-05-26T12:00:00Z',
    start_time_label: `2026-05-26 12:0${i}`,
    map_ui: `Carte${i}`,
    mode_ui: 'Slayer',
    playlist_label: 'Partie rapide',
    outcome: 'win',
    outcome_code: 2,
    score_label: '50-30',
    is_with_friends: false,
    experience_type_label: 'PvP',
    kills: 10 + i,
    deaths: 5,
    assists: 3,
    kda: 2.1,
    ...over,
  }
}

function serveur(over: Partial<ExplorerServerList> = {}): ExplorerServerList {
  return {
    page: 1,
    pageSize: 20,
    total: 45,
    onPageChange: vi.fn(),
    sorting: [{ id: 'start_time', desc: true }],
    onSortingChange: vi.fn(),
    sortableColumnIds: ['start_time', 'map_ui', 'kills'],
    ...over,
  }
}

function lignesDuCorps(): HTMLElement[] {
  const tbody = screen.getByTestId('explorer-matches-table').querySelector('tbody') as HTMLElement
  return Array.from(tbody.querySelectorAll('tr'))
}

function enTete(): HTMLElement {
  return screen.getByTestId('explorer-matches-table').querySelector('thead') as HTMLElement
}

describe('ExplorerMatchesTable : liste tenue par le serveur', () => {
  it('rend la page reçue dans l’ordre reçu, sans la trier ni la découper', () => {
    // Un tri client remettrait ces cartes dans l'ordre des dates (égales) puis de l'index : l'ordre reçu est inversé.
    const rows = [ligne(3), ligne(1), ligne(2)]
    renderWithProviders(<ExplorerMatchesTable rows={rows} playerSlug="me" sortable server={serveur()} />)
    expect(lignesDuCorps().map((tr) => /Carte\d/.exec(tr.textContent ?? '')?.[0])).toEqual(['Carte3', 'Carte1', 'Carte2'])
  })

  it('la pagination dit la page du serveur et relaie « Suivant » et « Précédent »', () => {
    const s = serveur({ page: 2 })
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={s} />)
    expect(screen.getByText(/Page 2 \/ 3/)).toBeInTheDocument()
    fireEvent.click(screen.getByText('Suivant'))
    expect(s.onPageChange).toHaveBeenLastCalledWith(3)
    fireEvent.click(screen.getByText('Précédent'))
    expect(s.onPageChange).toHaveBeenLastCalledWith(1)
  })

  it('première page : « Précédent » est inactif ; dernière page : « Suivant » l’est', () => {
    const premiere = renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={serveur()} />)
    expect(screen.getByText('Précédent')).toBeDisabled()
    premiere.unmount()
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={serveur({ page: 3 })} />)
    expect(screen.getByText('Suivant')).toBeDisabled()
  })

  it('une seule page : aucune pagination', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={serveur({ total: 12 })} />)
    expect(screen.queryByText('Suivant')).toBeNull()
  })

  it('un clic sur un en-tête triable relaie le tri demandé au serveur', () => {
    const s = serveur()
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={s} />)
    const boutons = within(enTete()).getAllByRole('button')
    const frags = boutons.find((b) => b.getAttribute('aria-label')?.toLowerCase().includes('frag'))
    expect(frags).toBeDefined()
    fireEvent.click(frags as HTMLElement)
    expect(s.onSortingChange).toHaveBeenCalledWith([{ id: 'kills', desc: true }])
  })

  it('une colonne que le serveur ne trie pas (Rang) a un en-tête passif', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={serveur()} />)
    expect(within(enTete()).queryByRole('button', { name: /Rang/ })).toBeNull()
    expect(within(enTete()).getByText('Rang')).toBeInTheDocument()
  })

  it('le tri affiché est celui du serveur', () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={[ligne(1)]} playerSlug="me" sortable server={serveur({ sorting: [{ id: 'kills', desc: false }] })} />,
    )
    const trie = within(enTete()).getAllByRole('columnheader').find((c) => c.getAttribute('aria-sort') === 'ascending')
    expect(trie?.textContent).toContain('▲')
  })
  it('replayLink : l’icône « Rejeu » ouvre le rejeu à l’instant de la ligne, sous le nom demandé', () => {
    const replayLink = {
      label: 'Voir dans le rejeu',
      search: (row: ExplorerMatchRow) => ({ t: String((row.kills ?? 0) * 1000), clock: 'match' as const }),
    }
    renderWithProviders(
      <ExplorerMatchesTable rows={[ligne(4, { has_replay: true })]} playerSlug="me" sortable server={serveur()} replayLink={replayLink} />,
    )
    const lien = screen.getByRole('link', { name: 'Voir dans le rejeu' })
    expect(lien.getAttribute('data-search')).toBe(JSON.stringify({ t: '14000', clock: 'match' }))
  })

  it('sans replayLink, l’icône garde son nom et son lien d’origine (pas d’instant)', () => {
    renderWithProviders(<ExplorerMatchesTable rows={[ligne(4, { has_replay: true })]} playerSlug="me" sortable server={serveur()} />)
    const lien = screen.getByRole('link', { name: 'Ouvrir le rejeu 2D du match' })
    expect(lien.getAttribute('data-search')).toBeNull()
  })
})
