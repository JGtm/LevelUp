import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import type { SquadOrientation } from '@/lib/api/types'

vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: { locale: 'fr' | 'en' }) => T) => selector({ locale: 'fr' }),
}))

import { SquadOrientationRows } from './SquadOrientationRows'
import { getSquadObjectivesText } from './squadObjectivesStrings'

const t = getSquadObjectivesText('fr')

const orientation: SquadOrientation = {
  axis: 'survival',
  strongest: 'shooting',
  dimensions: [
    { key: 'shooting', label: 'Tir', value: 70, members: [{ xuid: '1', gamertag: 'Alice', value: 80 }, { xuid: '2', gamertag: 'Bob', value: null }] },
    { key: 'survival', label: 'Survie', value: 30, members: [{ xuid: '1', gamertag: 'Alice', value: 25 }, { xuid: '2', gamertag: 'Bob', value: null }] },
  ],
}

describe('SquadOrientationRows', () => {
  beforeEach(() => cleanup())

  it('une ligne par dimension, marques en texte, un point par membre mesuré', () => {
    render(<SquadOrientationRows orientation={orientation} t={t} />)
    expect(screen.getByTestId('position-shooting')).toBeInTheDocument()
    expect(screen.getByText('Point fort')).toBeInTheDocument()
    expect(screen.getByText('À travailler')).toBeInTheDocument()
    expect(screen.getByTestId('marker-shooting-1')).toHaveAttribute('title', 'Alice : 80')
    expect(screen.queryByTestId('marker-shooting-2')).not.toBeInTheDocument()
    expect(screen.getByTestId('squad-orientation-building')).toHaveTextContent('Bob : profil en construction')
  })

  it('aucune dimension mesurée : bloc en pointillé', () => {
    render(
      <SquadOrientationRows
        orientation={{ axis: '', strongest: '', dimensions: [{ key: 'shooting', label: 'Tir', value: null, members: [{ xuid: '1', gamertag: 'Alice', value: null }] }] }}
        t={t}
      />,
    )
    expect(screen.getByTestId('squad-orientation')).toHaveTextContent('Orientation non disponible')
    expect(screen.queryByTestId('position-shooting')).not.toBeInTheDocument()
  })

  it('réponse absente : rien', () => {
    render(<SquadOrientationRows orientation={undefined} t={t} />)
    expect(screen.queryByTestId('squad-orientation')).not.toBeInTheDocument()
  })
})
