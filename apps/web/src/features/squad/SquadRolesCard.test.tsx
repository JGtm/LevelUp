/**
 * SquadRolesCard — « MVP / LVP par membre » : la carte, son état vide en pointillé, et sa présence
 * dans la section Dynamique (titre qui décode le film seulement, sur la rangée de la Mainmise).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'

vi.mock('echarts-for-react', () => ({ default: () => <div data-testid="echarts-stub" /> }))

import { renderWithProviders } from '@/test/render-utils'
import type { SquadMemberRoleTime } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { SquadRolesCard } from './SquadRolesCard'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const MEMBRES: SquadMemberRoleTime[] = [
  { xuid: '1000000000000001', gamertag: 'Alice', mvp_ms: 120_000, lvp_ms: 0, ranked_ms: 600_000, matches: 2 },
  { xuid: '1000000000000002', gamertag: 'Bob', mvp_ms: 0, lvp_ms: 60_000, ranked_ms: 600_000, matches: 2 },
]

describe('SquadRolesCard', () => {
  it('titre neutre, bouton d’information, barres et légende des rôles', async () => {
    renderWithProviders(<SquadRolesCard members={MEMBRES} />)
    expect(screen.getByText('MVP / LVP par membre')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /informations/i })).toBeInTheDocument()
    expect(await screen.findByTestId('echarts-stub')).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Légende des rôles' })).toBeInTheDocument()
  })

  it('liste vide ou membre sans mesure : bloc en pointillé, sans graphique ni légende', () => {
    renderWithProviders(<SquadRolesCard members={[{ xuid: '1000000000000003', gamertag: 'Cléo', mvp_ms: 0, lvp_ms: 0, ranked_ms: 0, matches: 0 }]} />)
    expect(screen.getByTestId('chart-card-empty')).toBeInTheDocument()
    expect(screen.getByText(/Pas de rôles à montrer/)).toBeInTheDocument()
    expect(screen.queryByTestId('echarts-stub')).toBeNull()
    expect(screen.queryByTestId('chart-card-legend')).toBeNull()
  })

  it('EN : titre anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<SquadRolesCard members={undefined} />)
    expect(screen.getByText('MVP / LVP by member')).toBeInTheDocument()
  })
})
