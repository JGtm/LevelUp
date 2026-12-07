/**
 * RoleLegend.test.tsx — légende commune des rôles : trois entrées dans l'ordre de lecture,
 * pastilles aux jetons de couleur, textes du manifest dans la langue du shell, nom accessible.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { render, screen, within } from '@testing-library/react'

import { useAppShellStore } from '@/stores/appShellStore'

import { RoleLegend } from './RoleLegend'

afterEach(() => {
  useAppShellStore.setState({ locale: 'fr' })
})

describe('RoleLegend', () => {
  it('rend MVP, Aucun des deux, LVP dans cet ordre', () => {
    useAppShellStore.setState({ locale: 'fr' })
    render(<RoleLegend />)
    const items = within(screen.getByTestId('chart-legend')).getAllByRole('listitem')
    expect(items.map((li) => li.textContent)).toEqual(['MVP', 'Aucun des deux', 'LVP'])
  })

  it('colore chaque pastille par le jeton du rôle, sans hex', () => {
    render(<RoleLegend />)
    const dots = screen
      .getByTestId('chart-legend')
      .querySelectorAll<HTMLElement>('li > span[aria-hidden]')
    expect(Array.from(dots).map((d) => d.style.backgroundColor)).toEqual([
      'var(--ac-outcome-win)',
      'var(--ac-role-none)',
      'var(--ac-outcome-loss)',
    ])
  })

  it('suit la langue du shell', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(<RoleLegend />)
    const items = within(screen.getByTestId('chart-legend')).getAllByRole('listitem')
    expect(items.map((li) => li.textContent)).toEqual(['MVP', 'Neither', 'LVP'])
  })

  it('porte un nom accessible, que l’appelant peut remplacer', () => {
    const { rerender } = render(<RoleLegend />)
    expect(screen.getByRole('list', { name: 'Légende des rôles' })).toBeInTheDocument()
    rerender(<RoleLegend ariaLabel="Rôles de la session" />)
    expect(screen.getByRole('list', { name: 'Rôles de la session' })).toBeInTheDocument()
  })
})
