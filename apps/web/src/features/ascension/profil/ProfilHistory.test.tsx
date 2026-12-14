import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'

vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: { locale: 'fr' | 'en' }) => T) => selector({ locale: 'fr' }),
}))

import { ProfilHistory } from './ProfilHistory'

const label = (key: string) => ({ key, label: key })

describe('ProfilHistory', () => {
  beforeEach(() => cleanup())

  it('une courbe par dimension, période, valeur et matchs au survol', () => {
    render(
      <ProfilHistory
        history={[
          {
            dimension: label('shooting'),
            points: [
              { from: '2026-01-01T00:00:00Z', to: '2026-01-15T00:00:00Z', value: 61, matches: 24 },
              { from: '2026-01-15T00:00:00Z', to: '2026-01-29T00:00:00Z', value: 66, matches: 27 },
            ],
          },
          { dimension: label('survival'), points: [] },
        ]}
      />,
    )
    expect(screen.getByTestId('history-shooting')).toBeInTheDocument()
    const point = screen.getByTestId('history-point-shooting-2026-01-15T00:00:00Z')
    expect(point).toHaveAttribute('aria-label', expect.stringMatching(/position 66 sur 27 matchs/))
    expect(screen.getByTestId('history-survival')).toHaveTextContent('Pas assez de matchs sur la période')
  })

  it('historique entièrement vide : un bloc en pointillé, pas de légende', () => {
    render(<ProfilHistory history={[{ dimension: label('shooting'), points: null }]} />)
    expect(screen.getByTestId('profil-history')).toHaveTextContent('Évolution non disponible')
    expect(screen.getByTestId('profil-history')).toHaveTextContent('Pas assez de matchs sur la période')
    expect(screen.queryByTestId('history-shooting')).not.toBeInTheDocument()
  })

  it('historique servi mais sans dimension : le bloc reste, en pointillé', () => {
    render(<ProfilHistory history={[]} />)
    expect(screen.getByTestId('profil-history')).toHaveTextContent('Évolution non disponible')
  })

  it('aucune dimension servie : rien', () => {
    render(<ProfilHistory history={null} />)
    expect(screen.queryByTestId('profil-history')).not.toBeInTheDocument()
  })
})
