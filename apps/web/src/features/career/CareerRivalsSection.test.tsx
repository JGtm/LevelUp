/**
 * CareerRivalsSection et CareerTopEncountersSection — dans la norme des tableaux de l'application :
 * carte de section au titre neutre avec aide en ⓘ, tableaux pleine largeur aux en-têtes triables,
 * aucun titre de groupe au-dessus des colonnes, état vide en bloc pointillé.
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

vi.mock('./queries', () => ({
  useCareerRivals: () => ({ data: state.rivals, isLoading: false, isError: false }),
  useCareerTopEncounters: () => ({ data: state.encounters, isLoading: false, isError: false }),
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'p' }), useNavigate: () => vi.fn() }
})

afterEach(() => {
  state.rivals = undefined
  state.encounters = undefined
  useAppShellStore.setState({ locale: 'fr' })
})

const rival = (gamertag: string, frags: number, deaths: number, match_count: number): CareerRival => ({
  gamertag,
  frags,
  deaths,
  match_count,
  ratio: deaths === 0 ? Number.POSITIVE_INFINITY : frags / deaths,
})

/** Gamertags des lignes d'un tableau, dans l'ordre affiché. */
function ordre(tableId: string): string[] {
  const table = screen.getByTestId(tableId)
  return within(table)
    .getAllByRole('button')
    .filter((b) => b.closest('tbody'))
    .map((b) => b.textContent ?? '')
}

describe('CareerRivalsSection', () => {
  it('une carte « Rivalités » avec son aide ⓘ, deux tableaux dont l’en-tête de joueur nomme la liste', () => {
    state.rivals = {
      nemeses: [rival('Alpha', 3, 9, 5), rival('Bravo', 4, 6, 4)],
      victims: [rival('Charlie', 12, 2, 6)],
    }
    renderWithProviders(<CareerRivalsSection />)
    const carte = screen.getByRole('region', { name: 'Rivalités' })
    expect(within(carte).getByRole('button', { name: /plus d.info/i })).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-nemeses')).getByText('Top némésis')).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-victims')).getByText('Top souffre-douleur')).toBeInTheDocument()
    expect(ordre('career-rivals-nemeses')).toEqual(['Alpha', 'Bravo'])
  })

  it('un clic sur « Morts » trie, le rang reste celui de la liste servie', () => {
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5), rival('Bravo', 4, 6, 4)], victims: [] }
    renderWithProviders(<CareerRivalsSection />)
    const table = screen.getByTestId('career-rivals-nemeses')
    fireEvent.click(within(table).getByRole('button', { name: 'Morts' }))
    // Premier clic sur une colonne numérique : décroissant ; second : croissant.
    expect(ordre('career-rivals-nemeses')).toEqual(['Alpha', 'Bravo'])
    fireEvent.click(within(table).getByRole('button', { name: /Morts/ }))
    expect(ordre('career-rivals-nemeses')).toEqual(['Bravo', 'Alpha'])
    const rangs = Array.from(table.querySelectorAll('tbody tr')).map((tr) => tr.querySelector('td')?.textContent)
    expect(rangs).toEqual(['2', '1'])
  })

  it('aucun titre de groupe au-dessus des colonnes : une seule rangée d’en-têtes par tableau', () => {
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5)], victims: [rival('Charlie', 12, 2, 6)] }
    renderWithProviders(<CareerRivalsSection />)
    for (const id of ['career-rivals-nemeses', 'career-rivals-victims']) {
      expect(screen.getByTestId(id).querySelectorAll('thead tr')).toHaveLength(1)
      expect(screen.getByTestId(id).querySelector('[colspan]')).toBeNull()
    }
  })

  it('sans duel : le bloc pointillé dit la cause, la carte reste affichée', () => {
    state.rivals = { nemeses: null, victims: null }
    renderWithProviders(<CareerRivalsSection />)
    expect(screen.getByRole('region', { name: 'Rivalités' })).toBeInTheDocument()
    expect(screen.getByText('Pas encore assez de duels enregistrés.')).toBeInTheDocument()
    expect(screen.queryByTestId('career-rivals-nemeses')).toBeNull()
  })

  it('EN : titre et en-têtes dans la langue de la page', () => {
    useAppShellStore.setState({ locale: 'en' })
    state.rivals = { nemeses: [rival('Alpha', 3, 9, 5)], victims: [] }
    renderWithProviders(<CareerRivalsSection />)
    expect(screen.getByRole('region', { name: 'Rivalries' })).toBeInTheDocument()
    expect(within(screen.getByTestId('career-rivals-nemeses')).getByText('Top nemeses')).toBeInTheDocument()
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
})
