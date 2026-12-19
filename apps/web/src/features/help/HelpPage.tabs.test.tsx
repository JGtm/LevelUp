/**
 * HelpPage — onglets collés en haut (de bord à bord), et barre de recherche du glossaire collée juste
 * dessous, jamais à la même ordonnée (sans cela elle recouvrirait les onglets).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import { STICKY_BELOW_TABS_CLASS } from '@/components/foundations/pageHeaderLogic'
import { useAppShellStore } from '@/stores/appShellStore'
import { HelpPage } from './HelpPage'

const navigate = vi.fn(() => Promise.resolve())
let search = ''

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  useRouterState: () => ({ location: { search } }),
}))
vi.mock('./ReleaseNotesTab', () => ({ ReleaseNotesTab: () => <div data-testid="notes" /> }))

beforeEach(() => {
  vi.stubGlobal(
    'IntersectionObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
  navigate.mockClear()
  search = ''
  useAppShellStore.setState({ locale: 'fr' })
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('HelpPage — onglets collants', () => {
  it('deux onglets dans une liste nommée « Aide », Glossaire sélectionné par défaut', () => {
    render(<HelpPage />)
    const liste = screen.getByRole('tablist', { name: 'Aide' })
    expect(liste).toBeInTheDocument()
    expect(screen.getAllByRole('tab').map((o) => o.textContent)).toEqual(['Glossaire & Concepts', 'Notes de version'])
    expect(screen.getByRole('tab', { name: 'Glossaire & Concepts' })).toHaveAttribute('aria-selected', 'true')
  })

  it('la ligne est collante en haut et déborde sur le remplissage de la page', () => {
    render(<HelpPage />)
    const rangee = screen.getByRole('tablist').parentElement as HTMLElement
    expect(rangee).toHaveClass('sticky', '-mx-6')
    expect(rangee.style.top).toBe('0px')
  })

  it('la recherche du glossaire se colle sous la ligne d’onglets, pas à top-0', () => {
    render(<HelpPage />)
    const recherche = screen.getByRole('searchbox').closest('.sticky') as HTMLElement
    expect(recherche).toHaveClass(STICKY_BELOW_TABS_CLASS)
    expect(recherche).not.toHaveClass('top-0')
  })

  it('un clic sur « Notes de version » change l’onglet dans l’URL', () => {
    render(<HelpPage />)
    fireEvent.click(screen.getByRole('tab', { name: 'Notes de version' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/help', search: { tab: 'release-notes' }, replace: true })
  })

  it('l’onglet de l’URL décide du contenu', () => {
    search = '?tab=release-notes'
    render(<HelpPage />)
    expect(screen.getByTestId('notes')).toBeInTheDocument()
    expect(screen.queryByRole('searchbox')).toBeNull()
  })
})
