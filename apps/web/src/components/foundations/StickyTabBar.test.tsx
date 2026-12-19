/**
 * StickyTabBar / StickyTabRow : rôles d'onglet, sélection, clic, collage (`top`, `bleed`).
 */
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import { StickyTabBar, StickyTabRow } from './StickyTabBar'
import { PAGE_HEADER_TABS_HEIGHT_CLASS } from './pageHeaderLogic'

type Id = 'a' | 'b' | 'c'
const TABS = [
  { id: 'a' as Id, label: 'Premier' },
  { id: 'b' as Id, label: 'Deuxième' },
  { id: 'c' as Id, label: 'Troisième' },
]

describe('StickyTabBar', () => {
  it('rend une liste d’onglets nommée, un onglet par entrée, un seul sélectionné', () => {
    render(<StickyTabBar tabs={TABS} active="b" onChange={() => {}} ariaLabel="Onglets de test" />)
    const liste = screen.getByRole('tablist', { name: 'Onglets de test' })
    const onglets = screen.getAllByRole('tab')
    expect(onglets.map((o) => o.textContent)).toEqual(['Premier', 'Deuxième', 'Troisième'])
    expect(liste.contains(onglets[0])).toBe(true)
    expect(onglets.map((o) => o.getAttribute('aria-selected'))).toEqual(['false', 'true', 'false'])
  })

  it('le clic sur un onglet appelle onChange avec son identifiant', () => {
    const onChange = vi.fn()
    render(<StickyTabBar tabs={TABS} active="a" onChange={onChange} ariaLabel="x" />)
    fireEvent.click(screen.getByRole('tab', { name: 'Troisième' }))
    expect(onChange).toHaveBeenCalledWith('c')
  })

  it('suit l’onglet actif quand la page change d’état', () => {
    function Page() {
      const [active, setActive] = useState<Id>('a')
      return <StickyTabBar tabs={TABS} active={active} onChange={setActive} ariaLabel="x" />
    }
    render(<Page />)
    fireEvent.click(screen.getByRole('tab', { name: 'Deuxième' }))
    expect(screen.getByRole('tab', { name: 'Deuxième' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'Premier' })).toHaveAttribute('aria-selected', 'false')
  })

  it('est collante en haut par défaut, au-dessus du contenu qui défile et sous l’en-tête de page', () => {
    const { container } = render(<StickyTabBar tabs={TABS} active="a" onChange={() => {}} ariaLabel="x" />)
    const rangee = container.firstElementChild as HTMLElement
    expect(rangee).toHaveClass('sticky', 'z-20', 'bg-background')
    expect(rangee).not.toHaveClass('-mx-6')
    expect(rangee.style.top).toBe('0px')
  })

  it('applique le décalage `top` demandé (longueur CSS) et le débord `bleed`', () => {
    const { container } = render(
      <StickyTabBar tabs={TABS} active="a" onChange={() => {}} ariaLabel="x" top="3.5rem" bleed />,
    )
    const rangee = container.firstElementChild as HTMLElement
    expect(rangee.style.top).toBe('3.5rem')
    expect(rangee).toHaveClass('-mx-6')
  })

  it('a la hauteur de la ligne d’onglets de l’en-tête de page', () => {
    render(<StickyTabBar tabs={TABS} active="a" onChange={() => {}} ariaLabel="x" />)
    expect(screen.getByRole('tablist')).toHaveClass(PAGE_HEADER_TABS_HEIGHT_CLASS)
  })

  it('l’onglet actif porte le soulignement du jeton primaire, les autres non', () => {
    render(<StickyTabBar tabs={TABS} active="c" onChange={() => {}} ariaLabel="x" />)
    expect(screen.getByRole('tab', { name: 'Troisième' })).toHaveClass('border-primary', 'text-foreground')
    expect(screen.getByRole('tab', { name: 'Premier' })).toHaveClass('border-transparent')
  })
})

describe('StickyTabRow', () => {
  it('enveloppe collante seule : garde le balisage des enfants (liens de route)', () => {
    const { container } = render(
      <StickyTabRow top="calc(2.75rem + 40px)" bleed className="extra">
        <nav aria-label="Liens">
          <a href="/a">A</a>
        </nav>
      </StickyTabRow>,
    )
    const rangee = container.firstElementChild as HTMLElement
    expect(rangee).toHaveClass('sticky', 'z-20', 'bg-background', '-mx-6', 'extra')
    expect(rangee.style.top).toContain('2.75rem')
    expect(rangee.style.top).toContain('40px')
    expect(screen.getByRole('navigation', { name: 'Liens' })).toBeInTheDocument()
  })
})
