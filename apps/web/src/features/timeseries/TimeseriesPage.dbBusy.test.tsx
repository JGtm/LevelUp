/**
 * TimeseriesPage — lecture en échec : une base occupée (503 db_busy) affiche « Données en cours de
 * mise à jour » (la page se relance seule), toute autre erreur garde l'erreur générique et son bouton.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

import { useAppShellStore } from '@/stores/appShellStore'
import { TimeseriesPage } from './TimeseriesPage'

const hoisted = vi.hoisted(() => ({ error: null as unknown }))

vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({ playerSlug: 'p' }),
  useSearch: () => ({}),
  useNavigate: () => vi.fn(() => Promise.resolve()),
}))
vi.mock('./queries', () => ({
  useTimeseriesPage: () => ({
    data: undefined,
    isLoading: false,
    isError: true,
    status: 'error',
    error: hoisted.error,
    failureReason: hoisted.error,
    errorUpdatedAt: 1,
    refetch: vi.fn(),
  }),
}))
vi.mock('@/features/explorer/queries', () => ({ useExplorerMatches: () => ({ data: undefined }) }))
vi.mock('@/features/explorer/explorerTableRows', () => ({ normalizeExplorerTableRows: () => [] }))
vi.mock('@/lib/i18n/fieldMappings', () => ({ useFieldMappings: () => ({ data: undefined }) }))
vi.mock('@/features/_shared/SessionBriefing', () => ({ SessionBriefing: () => <div /> }))

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr' })
})

describe('TimeseriesPage — lecture en échec', () => {
  it('base occupée (503 db_busy) : message de mise à jour, ni erreur générique ni bouton', () => {
    hoisted.error = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }
    render(<TimeseriesPage />)
    expect(screen.getByTestId('timeseries-data-updating')).toHaveTextContent('Données en cours de mise à jour')
    expect(screen.getByTestId('timeseries-data-updating')).toHaveTextContent('Nouvel essai automatique')
    expect(screen.queryByText('Erreur lors du chargement des séries')).toBeNull()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it.each([
    { status: 500, code: 'internal_error', message: 'boom', retryable: true },
    { status: 503, code: 'capability_not_supported', message: 'non supporté', retryable: false },
    new TypeError('Failed to fetch'),
  ])('autre erreur %#: erreur générique et bouton de nouvel essai inchangés', (error) => {
    hoisted.error = error
    render(<TimeseriesPage />)
    expect(screen.queryByTestId('timeseries-data-updating')).toBeNull()
    expect(screen.getByText('Erreur lors du chargement des séries')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Réessayer' })).toBeInTheDocument()
  })
})
