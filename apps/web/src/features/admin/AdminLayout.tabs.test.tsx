/**
 * AdminLayout — la ligne d'onglets (liens de route et pastilles) est collée en haut au défilement,
 * de bord à bord ; le titre et « Retour » restent au-dessus, non collants.
 */
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

import { useAppShellStore } from '@/stores/appShellStore'
import { AdminLayout } from './AdminLayout'

vi.mock('@tanstack/react-router', () => ({
  Outlet: () => <div data-testid="contenu" />,
  Link: ({ children, to, className }: { children?: ReactNode; to?: string; className?: string }) => (
    <a href={to} className={className}>
      {children}
    </a>
  ),
  useNavigate: () => vi.fn(),
  useMatchRoute: () => ({ to }: { to: string }) => (to === '/admin/sync' ? {} : null),
}))
vi.mock('./monitoring/queries', () => ({ useMonitoringOverview: () => ({ data: undefined }) }))

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr', isAdmin: true, isBootstrapped: true })
})

describe('AdminLayout — onglets collants', () => {
  it('les huit onglets sont des liens de route dans une navigation collée en haut, de bord à bord', () => {
    render(<AdminLayout />)
    const liens = screen.getAllByRole('link')
    expect(liens.map((a) => a.getAttribute('href'))).toEqual([
      '/admin',
      '/admin/detections',
      '/admin/data',
      '/admin/sync',
      '/admin/tasks',
      '/admin/coach',
      '/admin/system',
      '/admin/management',
    ])
    const rangee = liens[0].closest('.sticky') as HTMLElement
    expect(rangee).not.toBeNull()
    expect(rangee).toHaveClass('-mx-6')
    expect(rangee.style.top).toBe('0px')
    expect(rangee.contains(screen.getByRole('navigation'))).toBe(true)
  })

  it('l’onglet de la route active est mis en valeur', () => {
    render(<AdminLayout />)
    const actifs = screen.getAllByRole('link').filter((a) => a.className.includes('border-b-primary'))
    expect(actifs.map((a) => a.getAttribute('href'))).toEqual(['/admin/sync'])
  })

  it('le titre et « Retour » défilent : ni l’un ni l’autre n’est dans la ligne collante', () => {
    render(<AdminLayout />)
    expect(screen.getByRole('heading', { level: 1 }).closest('.sticky')).toBeNull()
    expect(screen.getByRole('button').closest('.sticky')).toBeNull()
  })

  it('le contenu de la sous-route est posé après la ligne d’onglets', () => {
    render(<AdminLayout />)
    const rangee = screen.getAllByRole('link')[0].closest('.sticky') as HTMLElement
    expect(rangee.compareDocumentPosition(screen.getByTestId('contenu')) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})
