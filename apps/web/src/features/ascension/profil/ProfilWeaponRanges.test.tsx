/**
 * Distance des frags par arme : bloc absent sans mesure tirée du film, vide en pointillé sans assez de
 * frags, une ligne par arme sinon ; affiché seulement dans le détail de la dimension Tir.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import type { AscensionDimension, AscensionWeaponRange } from '../types'

vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: { locale: 'fr' | 'en' }) => T) => selector({ locale: 'fr' }),
}))

import { ProfilDetail } from './ProfilDetail'
import { ProfilWeaponRanges } from './ProfilWeaponRanges'

const ranges: AscensionWeaponRange[] = [
  { weapon: { key: 'br75', label: 'BR75', image: '/br75.png' }, kills: 42, p25: 5, median: 10, p75: 20 },
  { weapon: { key: 'sidekick', label: 'Sidekick' }, kills: 31, p25: 2, median: 4, p75: 8 },
]

const dim = (key: string): AscensionDimension => ({
  key,
  label: key === 'shooting' ? 'Tir' : 'Survie',
  position: 55,
  measures: [{ key: 'm', label: 'Mesure', value: 1, reference: 1, position: 50, higher_is_better: true, matches: 30, source: 'api', unit: 'count' }],
})

describe('ProfilWeaponRanges', () => {
  beforeEach(() => cleanup())

  it('une ligne par arme, valeurs en mètres, image seulement si servie', () => {
    render(<ProfilWeaponRanges ranges={ranges} available />)
    expect(screen.getByTestId('profil-weapon-ranges')).toHaveTextContent('Distance des frags par arme')
    expect(screen.getByTestId('range-br75')).toHaveAttribute('aria-label', expect.stringContaining('médiane 30m'))
    expect(screen.getByText('42 frags')).toBeInTheDocument()
    expect(screen.getByText('31 frags')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'BR75' })).toBeInTheDocument()
    expect(screen.queryByRole('img', { name: 'Sidekick' })).not.toBeInTheDocument()
  })

  it('titre avec la donnée mais sans assez de frags : bloc en pointillé', () => {
    render(<ProfilWeaponRanges ranges={[]} available />)
    expect(screen.getByTestId('profil-weapon-ranges')).toHaveTextContent('Pas assez de frags')
  })

  it('titre sans la donnée : bloc absent', () => {
    render(<ProfilWeaponRanges ranges={[]} available={false} />)
    expect(screen.queryByTestId('profil-weapon-ranges')).not.toBeInTheDocument()
  })

  it('le détail le montre sur la dimension Tir seulement', () => {
    render(<ProfilDetail dimensions={[dim('survival'), dim('shooting')]} weaponRanges={ranges} hasFilmMeasures />)
    expect(screen.queryByTestId('profil-weapon-ranges')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Tir' }))
    expect(screen.getByTestId('profil-weapon-ranges')).toBeInTheDocument()
  })
})
