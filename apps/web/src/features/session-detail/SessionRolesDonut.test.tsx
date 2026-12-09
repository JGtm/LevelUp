/**
 * SessionRolesDonut — « MVP / LVP sur la session » : l'anneau, son état vide en pointillé et sa
 * présence (titre qui décode le film seulement, colonne pleine page comme moitié du tiroir).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { SessionCompareEntry } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { SessionColumnBody } from './SessionColumnBody'
import { SessionRolesDonut } from './SessionRolesDonut'
import { session2209 } from './sessionEmprise.fixtures'

vi.mock('echarts-for-react', () => ({ default: () => <div data-testid="echarts-stub" /> }))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'moi' }), useSearch: () => ({}), useNavigate: () => vi.fn() }
})

afterEach(() => useAppShellStore.setState({ locale: 'fr', availableTitles: [], currentTitleSlug: 'halo_infinite' }))

const MESURE = { role_time: { mvp_ms: 300_000, lvp_ms: 100_000, ranked_ms: 1_200_000, matches: 3 } } as unknown as SessionCompareEntry

describe('SessionRolesDonut — la carte', () => {
  it('titre neutre, bouton d’information, anneau et légende des rôles', async () => {
    renderWithProviders(<SessionRolesDonut entry={MESURE} />)
    expect(screen.getByText('MVP / LVP sur la session')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /informations/i })).toBeInTheDocument()
    expect(await screen.findByTestId('echarts-stub')).toBeInTheDocument()
    const legende = screen.getByRole('list', { name: 'Légende des rôles' })
    expect(legende).toHaveTextContent('MVP')
    expect(legende).toHaveTextContent('Aucun des deux')
    expect(legende).toHaveTextContent('LVP')
  })

  it('sans match mesuré : le bloc reste affiché et dit pourquoi, sans anneau ni légende', () => {
    renderWithProviders(<SessionRolesDonut entry={null} />)
    expect(screen.getByText('MVP / LVP sur la session')).toBeInTheDocument()
    expect(screen.getByTestId('chart-card-empty')).toBeInTheDocument()
    expect(screen.getByText(/Pas de rôles à montrer/)).toBeInTheDocument()
    expect(screen.queryByTestId('echarts-stub')).toBeNull()
    expect(screen.queryByTestId('chart-card-legend')).toBeNull()
  })

  it('EN : titre anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<SessionRolesDonut entry={MESURE} />)
    expect(screen.getByText('MVP / LVP over the session')).toBeInTheDocument()
  })
})

describe('SessionColumnBody — la carte Rôles suit la capability du film', () => {
  function titre(capabilities: string[]) {
    useAppShellStore.setState({
      availableTitles: [{ slug: 'halo_infinite', capabilities }] as never,
      currentTitleSlug: 'halo_infinite',
    })
  }

  it('titre qui décode le film : la carte est là, en colonne pleine page et en demi-colonne', () => {
    titre(['replay'])
    renderWithProviders(<SessionColumnBody blocks={session2209()} playerSlug="moi" compact={false} />)
    expect(screen.getByTestId('session-roles-donut')).toBeInTheDocument()
  })

  it('moitié du tiroir : même carte', () => {
    titre(['replay'])
    renderWithProviders(<SessionColumnBody blocks={session2209()} playerSlug="moi" compact />)
    expect(screen.getByTestId('session-roles-donut')).toBeInTheDocument()
  })

  it('titre sans décodeur de film : aucune carte', () => {
    titre(['analytics.timeseries'])
    renderWithProviders(<SessionColumnBody blocks={session2209()} playerSlug="moi" compact={false} />)
    expect(screen.queryByTestId('session-roles-donut')).toBeNull()
  })
})

describe('SessionRolesDonut — la cause du vide', () => {
  const vide = (role_time_status?: string) => ({ role_time_status }) as unknown as SessionCompareEntry

  it('aucune mesure rangée : le texte dit que les films n’ont pas encore été lus, sans affirmer qu’il n’y en a pas', () => {
    renderWithProviders(<SessionRolesDonut entry={vide('no_film')} />)
    expect(screen.getByText(/aucun film de cette session n'a encore été lu/)).toBeInTheDocument()
    expect(screen.queryByText(/n'ont pas de film/)).toBeNull()
  })

  it('matchs mesurés sans ligne du joueur : le texte le dit, sans parler de film illisible', () => {
    renderWithProviders(<SessionRolesDonut entry={vide('player_absent')} />)
    expect(screen.getByText(/le joueur n'y figure pas/)).toBeInTheDocument()
    expect(screen.queryByText(/n'a pas pu être lu/)).toBeNull()
  })

  it('film présent mais illisible : le texte dit qu’il n’a pas pu être lu', () => {
    renderWithProviders(<SessionRolesDonut entry={vide('unmeasured')} />)
    expect(screen.getByText(/n'a pas pu être lu/)).toBeInTheDocument()
    expect(screen.queryByText(/n'ont pas de film/)).toBeNull()
  })

  it('sans cause servie : texte neutre', () => {
    renderWithProviders(<SessionRolesDonut entry={vide(undefined)} />)
    expect(screen.getByText('Pas de rôles à montrer pour cette session.')).toBeInTheDocument()
  })

  it('EN : les trois causes ont leur texte', () => {
    useAppShellStore.setState({ locale: 'en' })
    const { unmount } = renderWithProviders(<SessionRolesDonut entry={vide('unmeasured')} />)
    expect(screen.getByText(/could not be read/)).toBeInTheDocument()
    unmount()
    const { unmount: unmount2 } = renderWithProviders(<SessionRolesDonut entry={vide('no_film')} />)
    expect(screen.getByText(/none of this session's films has been read yet/)).toBeInTheDocument()
    unmount2()
    renderWithProviders(<SessionRolesDonut entry={vide('player_absent')} />)
    expect(screen.getByText(/does not appear in them/)).toBeInTheDocument()
  })
})
