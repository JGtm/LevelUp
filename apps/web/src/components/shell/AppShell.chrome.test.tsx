/**
 * Tests — AppShell selon la capacité `can_use_compact_chrome` (ADR 0044 : la capacité, jamais le
 * nom du profil). Capacité vraie : barre latérale, ni barre haute ni pied de page. Capacité fausse
 * (le site hébergé) : barre haute et pied de page, comme avant.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { act, screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { AppShell } from './AppShell'

// Chaîne de routes vue par la coquille : le test de largeur y déclare le gabarit de la route.
let mockMatches: Array<{ staticData?: { gabarit?: 'lecture' | 'tableau' | 'pleine'; piedDePage?: boolean } }> = []
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Outlet: () => <div data-testid="outlet" />,
    useMatches: ({ select }: { select?: (matches: typeof mockMatches) => unknown } = {}) =>
      select ? select(mockMatches) : mockMatches,
  }
})

vi.mock('./NavL1', () => ({ NavL1: () => <nav data-testid="nav-l1" /> }))
vi.mock('./SidebarNav', () => ({ SidebarNav: () => <aside data-testid="sidebar-nav" /> }))
vi.mock('./AppFooter', () => ({ AppFooter: () => <footer data-testid="app-footer" /> }))
let mockBanner = false
vi.mock('./ReauthBanner', () => ({ ReauthBanner: () => (mockBanner ? <div data-testid="banner" /> : null) }))
vi.mock('./OAuthRefusalBanner', () => ({ OAuthRefusalBanner: () => null }))
vi.mock('./PoolSharingBanner', () => ({ PoolSharingBanner: () => null }))
vi.mock('./TopProgressBar', () => ({
  TopProgressBar: ({ placement }: { placement?: string }) => (
    <div data-testid="progress" data-placement={placement ?? 'defaut'} />
  ),
}))
vi.mock('@/features/notifications/toastBridge', () => ({ NotificationsToastBridge: () => null }))
let mockDockedInset = 0
vi.mock('@/features/asset-drawer', () => ({
  AssetDrawer: () => <div data-testid="asset-drawer" />,
  AssetDockedPanel: () => <aside data-testid="asset-docked" />,
  useDockedPanelInset: () => mockDockedInset,
}))
vi.mock('sonner', () => ({
  Toaster: ({ offset }: { offset?: unknown }) => <div data-testid="toaster" data-offset={JSON.stringify(offset)} />,
}))
vi.mock('@/features/feedback-drawer', () => ({ FeedbackDrawer: () => null }))

function setCapabilities(desktop: boolean) {
  act(() => {
    useAppShellStore.setState({ capabilities: testCapabilities(desktop ? desktopCapabilities() : {}) })
  })
}

describe('AppShell — chrome selon la capacité', () => {
  afterEach(() => {
    mockDockedInset = 0
    mockBanner = false
    act(() => {
      useAppShellStore.setState({ capabilities: null })
    })
  })

  it('capacité vraie : barre latérale, ni barre haute ni pied de page, contenu rendu', () => {
    setCapabilities(true)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('sidebar-nav')).toBeInTheDocument()
    expect(screen.queryByTestId('nav-l1')).not.toBeInTheDocument()
    expect(screen.queryByTestId('app-footer')).not.toBeInTheDocument()
    expect(screen.getByTestId('outlet')).toBeInTheDocument()
    // La barre de progression est rangée DANS la colonne du contenu (position relative) : elle ne
    // couvre ni la barre latérale ni le volet des référentiels.
    const progress = screen.getByTestId('progress')
    expect(progress).toHaveAttribute('data-placement', 'absolute inset-x-0 top-0')
    expect(progress.parentElement?.className).toContain('relative')
    expect(progress.parentElement).toContainElement(screen.getByTestId('outlet'))
    expect(progress.parentElement).not.toContainElement(screen.getByTestId('asset-docked'))
  })

  it('capacité vraie : l’écart sous le haut de la fenêtre n’existe que si un bandeau est affiché', () => {
    setCapabilities(true)
    const { unmount } = renderWithProviders(<AppShell />)
    const zone = screen.getByTestId('progress').nextElementSibling as HTMLElement
    // Sans bandeau, la zone est vide et se masque : elle ne prend pas sa part de l’écart de la colonne.
    expect(zone.matches(':empty')).toBe(true)
    expect(zone).toHaveClass('empty:hidden')
    unmount()

    mockBanner = true
    renderWithProviders(<AppShell />)
    const avec = screen.getByTestId('banner').parentElement as HTMLElement
    expect(avec.matches(':empty')).toBe(false)
  })

  it('capacité vraie : les toasts restent à gauche du volet épinglé, contre le bord quand il est fermé ou superposé', () => {
    setCapabilities(true)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('toaster')).toHaveAttribute('data-offset', JSON.stringify({ top: 16, right: 16 }))
  })

  it('capacité vraie : le décalage des toasts suit la largeur du volet ouvert et épinglé', () => {
    mockDockedInset = 420
    setCapabilities(true)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('toaster')).toHaveAttribute('data-offset', JSON.stringify({ top: 16, right: 436 }))
  })

  it('capacité vraie : le volet des référentiels est un frère du contenu dans la rangée, à sa droite', () => {
    setCapabilities(true)
    renderWithProviders(<AppShell />)
    const docked = screen.getByTestId('asset-docked')
    const row = docked.parentElement as HTMLElement
    // Même rangée horizontale que la barre latérale et le contenu, à droite du contenu : sa fente y prend sa place.
    expect(row.className).toContain('flex-row')
    const kids = Array.from(row.children)
    expect(kids.indexOf(screen.getByTestId('sidebar-nav'))).toBeLessThan(
      kids.indexOf(screen.getByTestId('outlet').closest('main')!.parentElement!),
    )
    expect(kids.indexOf(screen.getByTestId('outlet').closest('main')!.parentElement!)).toBeLessThan(kids.indexOf(docked))
    // Le panneau coulissant du site n'est pas monté.
    expect(screen.queryByTestId('asset-drawer')).not.toBeInTheDocument()
  })

  it('capacité fausse (site) : panneau coulissant des référentiels, aucun volet ancré', () => {
    setCapabilities(false)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('asset-drawer')).toBeInTheDocument()
    expect(screen.queryByTestId('asset-docked')).not.toBeInTheDocument()
  })

  it('capacité fausse (site) : barre haute et pied de page, aucune barre latérale', () => {
    setCapabilities(false)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('nav-l1')).toBeInTheDocument()
    expect(screen.getByTestId('app-footer')).toBeInTheDocument()
    expect(screen.queryByTestId('sidebar-nav')).not.toBeInTheDocument()
    expect(screen.getByTestId('outlet')).toBeInTheDocument()
    expect(screen.getByTestId('progress')).toHaveAttribute('data-placement', 'defaut')
  })

  it('capacité fausse (site) : toasts sous la barre haute, jamais décalés par un volet', () => {
    mockDockedInset = 420
    setCapabilities(false)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('toaster')).toHaveAttribute('data-offset', '56')
  })

  it('avant l’hydratation du bootstrap : la disposition du site', () => {
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('nav-l1')).toBeInTheDocument()
    expect(screen.queryByTestId('sidebar-nav')).not.toBeInTheDocument()
  })
})

describe('AppShell — largeur du contenu', () => {
  afterEach(() => {
    mockMatches = []
    act(() => {
      useAppShellStore.setState({ capabilities: null })
    })
  })

  // Les trois gabarits se posent à l'identique au bureau et sur le site : la coquille
  // marque la boîte de contenu par `data-gabarit`, les plafonds vivent dans `globals.css`.
  const cas = [
    { nom: 'lecture', staticData: { gabarit: 'lecture' as const }, motif: 'déclaré' },
    { nom: 'tableau', staticData: { gabarit: 'tableau' as const }, motif: 'déclaré' },
    { nom: 'pleine', staticData: { gabarit: 'pleine' as const }, motif: 'déclaré' },
    { nom: 'tableau', staticData: {}, motif: 'défaut sans déclaration' },
  ]

  describe.each([false, true])('bureau : %s', (desktop) => {
    it.each(cas)('gabarit $nom ($motif)', ({ nom, staticData }) => {
      mockMatches = [{ staticData }]
      setCapabilities(desktop)
      const { container } = renderWithProviders(<AppShell />)

      const main = container.querySelector('main')
      expect(main).not.toBeNull()
      expect(main).toHaveClass('coquille')

      const boite = screen.getByTestId('outlet').closest('[data-gabarit]')
      expect(boite).not.toBeNull()
      expect(boite).toHaveAttribute('data-gabarit', nom)
      expect(boite).toHaveClass('gabarit-contenu')
      expect(main).toContainElement(boite as HTMLElement)

      // Plus de plafond unique : seul le gabarit de la route borne la boîte.
      expect(container.querySelector('.app-shell-width')).toBeNull()
    })
  })

  it('le pied de page du site suit le gabarit de la route, dans sa propre boîte', () => {
    mockMatches = [{ staticData: { gabarit: 'lecture' } }]
    setCapabilities(false)
    renderWithProviders(<AppShell />)
    const boitePied = screen.getByTestId('app-footer').closest('[data-gabarit]')
    expect(boitePied).not.toBeNull()
    expect(boitePied).toHaveAttribute('data-gabarit', 'lecture')
    expect(boitePied).not.toHaveClass('gabarit-contenu')
    expect(boitePied).not.toContainElement(screen.getByTestId('outlet'))
  })

  it('la route la plus profonde qui déclare un gabarit l’emporte sur la coquille', () => {
    mockMatches = [{ staticData: { gabarit: 'lecture' } }, { staticData: { gabarit: 'pleine' } }]
    setCapabilities(true)
    renderWithProviders(<AppShell />)
    expect(screen.getByTestId('outlet').closest('[data-gabarit]')).toHaveAttribute('data-gabarit', 'pleine')
  })
})
