import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import type { CoachTracking } from '@/lib/api/types'
import { AdminCoachPage } from './AdminCoachPage'

const H = vi.hoisted(() => ({
  search: { period: undefined as string | undefined },
  navigate: vi.fn(),
  query: { data: undefined as unknown, isLoading: false, isError: false },
  period: vi.fn(),
}))

vi.mock('@tanstack/react-router', () => ({
  useSearch: () => H.search,
  useNavigate: () => H.navigate,
}))
vi.mock('./queries', () => ({
  useCoachTracking: (period: string) => {
    H.period(period)
    return H.query
  },
}))

const DATA: CoachTracking = {
  by_measure: [
    { key: 'survie', kind: 'profile', label: 'Durée de vie', proposed: 14, accepted: 7, ignored: 5, succeeded: 5 },
    { key: 'precision', kind: 'profile', label: 'Précision', proposed: 11, accepted: 5, ignored: 4, succeeded: 2 },
    { key: 'autres', kind: 'other', label: 'Autres mesures', proposed: 9, accepted: 0, ignored: 1, succeeded: 0 },
  ],
  funnel: { proposed: 64, accepted: 21, succeeded: 12, ignored: 25, expired: 12, superseded: 3, obsoleted: 1, pending: 2 },
  period: '90d',
  players_scanned: 3,
  reach_filter: { candidates: 140, kept: 64, too_easy: 48, too_hard: 28 },
  since: '2026-09-14T00:00:00Z',
  title_slug: 'halo_infinite',
}

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr', currentTitleSlug: 'halo_infinite' })
  H.search = { period: undefined }
  H.navigate.mockReset()
  H.period.mockReset()
  H.query = { data: DATA, isLoading: false, isError: false }
})

describe('AdminCoachPage', () => {
  it('lit 90 jours par défaut et change de période par l\'adresse', () => {
    renderWithProviders(<AdminCoachPage />)
    expect(H.period).toHaveBeenLastCalledWith('90d')
    expect(screen.getByRole('button', { name: '90 jours' })).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: '12 mois' }))
    expect(H.navigate).toHaveBeenCalledWith({ search: { period: '12m' }, replace: true })
  })

  it('une période de l\'adresse est transmise à la requête', () => {
    H.search = { period: '30d' }
    renderWithProviders(<AdminCoachPage />)
    expect(H.period).toHaveBeenLastCalledWith('30d')
  })

  it('l\'entonnoir montre les états servis, sans « vues »', () => {
    renderWithProviders(<AdminCoachPage />)
    const funnel = screen.getByTestId('coach-funnel')
    for (const label of ['Proposées', 'Acceptées', 'Réussies', 'Ignorées', 'Expirées sans réponse', 'Remplacées', 'Obsolètes', 'En attente']) {
      expect(within(funnel).getAllByText(label).length).toBeGreaterThan(0)
    }
    expect(within(funnel).queryByText('Vues')).toBeNull()
    expect(within(funnel).getByTestId('fill-proposed')).toHaveStyle({ width: '100%' })
  })

  it('la règle d\'atteignabilité donne les candidates, la part proposée et la piste empilée', () => {
    renderWithProviders(<AdminCoachPage />)
    expect(screen.getByTestId('coach-reach-candidates')).toHaveTextContent('140')
    expect(screen.getByTestId('coach-reach-share')).toHaveTextContent('46')
    expect(screen.getByRole('img', { name: 'Trop faciles : 48 sur 140 candidates' })).toBeInTheDocument()
  })

  it('le tableau par mesure : « aucune acceptée » à zéro, tri par clic', () => {
    renderWithProviders(<AdminCoachPage />)
    const table = screen.getByTestId('coach-measures')
    expect(within(screen.getByTestId('coach-measure-autres')).getByText('aucune acceptée')).toBeInTheDocument()
    expect(within(screen.getByTestId('coach-measure-survie')).getByRole('progressbar', { name: '5 réussies sur 7 acceptées' })).toBeInTheDocument()
    const order = () => within(table).getAllByTestId(/^coach-measure-/).map((r) => r.getAttribute('data-testid'))
    expect(order()).toEqual(['coach-measure-survie', 'coach-measure-precision', 'coach-measure-autres'])
    fireEvent.click(within(table).getByRole('button', { name: /Mesure/ }))
    expect(order()).toEqual(['coach-measure-autres', 'coach-measure-survie', 'coach-measure-precision'])
  })

  it('chargement, erreur et vide gardent le sélecteur de période', () => {
    H.query = { data: undefined, isLoading: true, isError: false }
    const { unmount } = renderWithProviders(<AdminCoachPage />)
    expect(screen.getByText('Chargement du suivi du coach…')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Période' })).toBeInTheDocument()
    unmount()

    H.query = { data: undefined, isLoading: false, isError: true }
    const second = renderWithProviders(<AdminCoachPage />)
    expect(screen.getByText('Suivi du coach indisponible')).toBeInTheDocument()
    second.unmount()

    H.query = {
      data: { ...DATA, by_measure: null, funnel: { proposed: 0, accepted: 0, succeeded: 0, ignored: 0, expired: 0, superseded: 0, obsoleted: 0, pending: 0 }, reach_filter: { candidates: 0, kept: 0, too_easy: 0, too_hard: 0 } },
      isLoading: false,
      isError: false,
    }
    renderWithProviders(<AdminCoachPage />)
    expect(screen.getByText('Aucune proposition sur la période')).toBeInTheDocument()
  })

  it('en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<AdminCoachPage />)
    expect(screen.getByRole('button', { name: '90 days' })).toBeInTheDocument()
    expect(screen.getByText('Reachability rule')).toBeInTheDocument()
    expect(within(screen.getByTestId('coach-measure-autres')).getByText('none accepted')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Too hard: 28 of 140 candidates' })).toBeInTheDocument()
  })
})
