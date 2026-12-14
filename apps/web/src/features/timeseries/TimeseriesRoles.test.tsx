/**
 * TimeseriesRoles — « MVP / LVP par session » : la carte, son état vide en pointillé, et sa
 * présence sur l'onglet Résumé (titre qui décode le film seulement, après la Mainmise par mois).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'

vi.mock('echarts-for-react', () => ({ default: () => <div data-testid="echarts-stub" /> }))

import { renderWithProviders } from '@/test/render-utils'
import type { RolesOverTime } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { TimeseriesRoles } from './TimeseriesRoles'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const ROLES: RolesOverTime = {
  granularity: 'month',
  points: [{ period_label: '2026-01', started_at_utc: '2026-01-01T00:00:00Z', mvp_ms: 60_000, lvp_ms: 60_000, ranked_ms: 600_000, matches: 2 }],
}

describe('TimeseriesRoles', () => {
  it('titre neutre, bouton d’information, barres et légende des rôles', async () => {
    renderWithProviders(<TimeseriesRoles roles={ROLES} />)
    expect(screen.getByText('MVP / LVP par mois')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /informations/i })).toBeInTheDocument()
    expect(await screen.findByTestId('echarts-stub')).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Légende des rôles' })).toBeInTheDocument()
  })

  it('aucune période mesurée : bloc en pointillé qui dit la cause, sans graphique ni légende', () => {
    renderWithProviders(<TimeseriesRoles roles={{ granularity: 'month', points: [] }} />)
    expect(screen.getByTestId('chart-card-empty')).toBeInTheDocument()
    expect(screen.getByText(/Pas de rôles à montrer/)).toBeInTheDocument()
    expect(screen.queryByTestId('echarts-stub')).toBeNull()
    expect(screen.queryByTestId('chart-card-legend')).toBeNull()
  })

  it('champ absent : même état vide, sous le titre par session', () => {
    renderWithProviders(<TimeseriesRoles roles={undefined} />)
    expect(screen.getByTestId('chart-card-empty')).toBeInTheDocument()
    expect(screen.getByText('MVP / LVP par session')).toBeInTheDocument()
  })

  it('EN : titre anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<TimeseriesRoles roles={ROLES} />)
    expect(screen.getByText('MVP / LVP per month')).toBeInTheDocument()
  })
})
