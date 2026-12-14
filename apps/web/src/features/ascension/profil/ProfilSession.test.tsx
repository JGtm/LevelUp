import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'

vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: { locale: 'fr' | 'en' }) => T) => selector({ locale: 'fr' }),
}))
vi.mock('@/components/charts/BarGroupedChart', () => ({ BarGroupedChart: () => <div data-testid="session-chart" /> }))

import { ProfilSession } from './ProfilSession'

describe('ProfilSession', () => {
  beforeEach(() => cleanup())

  it('courbe servie : le graphique et sa légende', () => {
    render(<ProfilSession curve={[{ rank: 1, fda: 1.2 }]} />)
    expect(screen.getByTestId('session-chart')).toBeInTheDocument()
  })

  it('courbe servie mais vide : le bloc reste, en pointillé, sans graphique', () => {
    render(<ProfilSession curve={[]} />)
    expect(screen.getByTestId('profil-session')).toHaveTextContent('Courbe non disponible')
    expect(screen.queryByTestId('session-chart')).not.toBeInTheDocument()
  })

  it('courbe non servie : aucun bloc', () => {
    render(<ProfilSession curve={null} />)
    expect(screen.queryByTestId('profil-session')).not.toBeInTheDocument()
  })
})
