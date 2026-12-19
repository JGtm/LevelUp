/**
 * CareerRivalsSection et CareerTopEncountersSection — deux cartes de section grises (titre neutre,
 * aide en ⓘ). « Rivalités » : graphe en papillon (némésis à gauche, souffre-douleur à droite) ;
 * « Joueurs les plus croisés » : tableau posé bord à bord dans la carte. Bloc pointillé à l'état vide.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { CareerRival } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { CareerRivalsSection } from './CareerRivalsSection'
import { CareerTopEncountersSection } from './CareerTopEncountersSection'

const state: {
  rivals: { nemeses: CareerRival[] | null; victims: CareerRival[] | null } | undefined
  encounters: { items: unknown[] } | undefined
} = { rivals: undefined, encounters: undefined }

const navigateMock = vi.fn()

vi.mock('./queries', () => ({
  useCareerRivals: () => ({ data: state.rivals, isLoading: false, isError: false }),
  useCareerTopEncounters: () => ({ data: state.encounters, isLoading: false, isError: false }),
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'p' }), useNavigate: () => navigateMock }
})

afterEach(() => {
  state.rivals = undefined
  state.encounters = undefined
  navigateMock.mockReset()
  useAppShellStore.setState({ locale: 'fr' })
})

const rival = (gamertag: string, frags: number, deaths: number, match_count: number): CareerRival => ({
  gamertag,
  frags,
  deaths,
  match_count,
  ratio: deaths === 0 ? Number.POSITIVE_INFINITY : frags / deaths,
})

describe('CareerRivalsSection', () => {
  it('une carte « Rivalités » avec son aide ⓘ, le papillon nomme ses deux côtés', () => {
    state.rivals = {
      nemeses: [rival('Alpha', 3, 9, 5), rival('Bravo', 4, 6, 4)],
      victims: [rival('Charlie', 12, 2, 6)],
    }
    renderWithProviders(<CareerRivalsSection />)
    const carte = screen.getByRole('region', { name: 'Rivalités' })
    expect(within(carte).getByRole('button', { name: /plus d.info/i })).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-nemeses-title')).getByText(/Top némésis/)).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-victims-title')).getByText(/Top souffre-douleur/)).toBeInTheDocument()
    // Némésis à gauche, souffre-douleur à droite : le papillon n'est pas un tableau.
    expect(within(carte).queryByRole('table')).toBeNull()
    for (const nom of ['Alpha', 'Bravo', 'Charlie']) {
      expect(within(carte).getByRole('button', { name: nom })).toBeInTheDocument()
    }
  })

  it('le papillon est dans la carte, avec une marge intérieure, et le rang a le fond de la carte', () => {
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5)], victims: [rival('Charlie', 12, 2, 6)] }
    renderWithProviders(<CareerRivalsSection />)
    const carte = screen.getByRole('region', { name: 'Rivalités' })
    const papillon = within(carte).getByTestId('career-rivals-butterfly')
    expect(papillon).toHaveClass('p-3')
    const rang = within(papillon).getByText('1')
    expect(rang).toHaveClass('bg-card')
    expect(rang).not.toHaveClass('bg-background')
  })

  it('les deux listes sont indépendantes : le rang les met en regard, le côté court est vide', () => {
    state.rivals = {
      nemeses: [rival('Alpha', 3, 9, 5), rival('Bravo', 4, 6, 4)],
      victims: [rival('Charlie', 12, 2, 6)],
    }
    renderWithProviders(<CareerRivalsSection />)
    const papillon = screen.getByTestId('career-rivals-butterfly')
    // Deux lignes (la plus longue des deux listes) ; la seconde n'a rien à droite.
    expect(within(papillon).getByText('2').parentElement?.parentElement?.textContent).toContain('—')
  })

  it('un clic sur un gamertag ouvre Explorer en mode joueur, de chaque côté', () => {
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5)], victims: [rival('Charlie', 12, 2, 6)] }
    renderWithProviders(<CareerRivalsSection />)
    fireEvent.click(screen.getByRole('button', { name: 'Alpha' }))
    expect(navigateMock).toHaveBeenLastCalledWith(
      expect.objectContaining({
        to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer',
        search: { mode: 'player', target: 'Alpha' },
      }),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Charlie' }))
    expect(navigateMock).toHaveBeenLastCalledWith(
      expect.objectContaining({ search: { mode: 'player', target: 'Charlie' } }),
    )
  })

  it('sans duel : le bloc pointillé dit la cause, la carte reste affichée', () => {
    state.rivals = { nemeses: null, victims: null }
    renderWithProviders(<CareerRivalsSection />)
    expect(screen.getByRole('region', { name: 'Rivalités' })).toBeInTheDocument()
    expect(screen.getByText('Pas encore assez de duels enregistrés.')).toBeInTheDocument()
    expect(screen.queryByTestId('career-rivals-butterfly')).toBeNull()
  })

  it('EN : titre et côtés dans la langue de la page', () => {
    useAppShellStore.setState({ locale: 'en' })
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5)], victims: [] }
    renderWithProviders(<CareerRivalsSection />)
    expect(screen.getByRole('region', { name: 'Rivalries' })).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-nemeses-title')).getByText(/Top nemeses/)).toBeInTheDocument()
  })
})

describe('CareerTopEncountersSection', () => {
  it('sans rencontre : carte « Joueurs les plus croisés » avec aide ⓘ et bloc pointillé', () => {
    state.encounters = { items: [] }
    renderWithProviders(<CareerTopEncountersSection />)
    const carte = screen.getByRole('region', { name: 'Joueurs les plus croisés' })
    expect(within(carte).getByRole('button', { name: /plus d.info/i })).toBeInTheDocument()
    expect(within(carte).getByText('Aucun joueur récurrent rencontré.')).toBeInTheDocument()
    // L'ancienne mention grise à côté du titre n'existe plus : elle est dans l'aide.
    expect(screen.queryByText('Hors amis configurés')).toBeNull()
  })

  it('avec des rencontres : le tableau est posé bord à bord dans la carte, sans grille de cellules', () => {
    state.encounters = {
      items: [{ xuid: 'x1', gamertag: 'Alpha', is_ally: true, count_together: 5 }],
    }
    renderWithProviders(<CareerTopEncountersSection />)
    const carte = screen.getByRole('region', { name: 'Joueurs les plus croisés' })
    const table = within(carte).getByRole('table')
    // Aucune marge entre le bandeau de titre et le tableau : seul le défilement horizontal l'enveloppe.
    expect(table.parentElement?.parentElement).toBe(carte)
    for (const cell of table.querySelectorAll('th, td')) {
      expect(cell).not.toHaveClass('border')
    }
  })
})
