/**
 * useStickyTopBelowFilters : le `top` d'un bloc collant sous le bandeau des filtres, mesuré et suivi.
 */
import { useRef } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'

import { stickyTopValue, useStickyTopBelowFilters, type StickyTopOptions } from './useStickyTopBelowFilters'

let resizeCallbacks: Array<() => void> = []
let disconnects = 0

beforeEach(() => {
  resizeCallbacks = []
  disconnects = 0
  vi.stubGlobal(
    'ResizeObserver',
    class {
      private readonly cb: () => void
      constructor(cb: () => void) {
        this.cb = cb
      }
      observe() {
        resizeCallbacks.push(this.cb)
      }
      disconnect() {
        disconnects += 1
      }
    },
  )
})

afterEach(() => {
  vi.unstubAllGlobals()
})

function setHeight(el: HTMLElement, px: number) {
  Object.defineProperty(el, 'offsetHeight', { configurable: true, value: px })
}

function Root({ options }: { options?: StickyTopOptions }) {
  const ref = useRef<HTMLDivElement>(null)
  const top = useStickyTopBelowFilters(ref, options)
  return (
    <div ref={ref} data-testid="racine" data-top={top}>
      contenu
    </div>
  )
}

function topOf(): string | null {
  return screen.getByTestId('racine').getAttribute('data-top')
}

describe('stickyTopValue', () => {
  it('sous la ligne d’onglets de l’en-tête : sa hauteur plus celle du bandeau', () => {
    expect(stickyTopValue(40)).toBe('calc(2.75rem + 40px)')
  })
  it('sans ligne d’onglets collante : la seule hauteur du bandeau', () => {
    expect(stickyTopValue(52, false)).toBe('52px')
  })
})

describe('useStickyTopBelowFilters', () => {
  it('frère précédent de rôle navigation : sa hauteur mesurée entre dans le décalage, et suit son redimensionnement', () => {
    render(
      <>
        <div role="navigation" aria-label="Filtres" data-testid="bandeau" />
        <Root />
      </>,
    )
    // La hauteur ne se lit qu'au rendu suivant la pose du bandeau : on la fixe, puis on notifie.
    const bandeau = screen.getByTestId('bandeau')
    setHeight(bandeau, 64)
    act(() => resizeCallbacks.forEach((cb) => cb()))
    expect(topOf()).toBe('calc(2.75rem + 64px)')
    setHeight(bandeau, 90)
    act(() => resizeCallbacks.forEach((cb) => cb()))
    expect(topOf()).toBe('calc(2.75rem + 90px)')
  })

  it('frère précédent d’un autre rôle (l’en-tête de page) : ignoré, hauteur nulle', () => {
    render(
      <>
        <header data-testid="entete" />
        <Root />
      </>,
    )
    expect(topOf()).toBe('calc(2.75rem + 0px)')
    expect(resizeCallbacks).toHaveLength(0)
  })

  it('bar : le bandeau est mesuré par sa ref, sans ligne d’onglets collante', () => {
    function AvecBandeau() {
      const barre = useRef<HTMLDivElement>(null)
      return (
        <div>
          <div ref={barre} data-testid="bandeau" />
          <Root options={{ bar: barre, belowTabsRow: false }} />
        </div>
      )
    }
    render(<AvecBandeau />)
    setHeight(screen.getByTestId('bandeau'), 48)
    act(() => resizeCallbacks.forEach((cb) => cb()))
    expect(topOf()).toBe('48px')
  })

  it('un seul observateur par bandeau, déconnecté au démontage', () => {
    const { rerender, unmount } = render(
      <>
        <div role="navigation" />
        <Root />
      </>,
    )
    rerender(
      <>
        <div role="navigation" />
        <Root />
      </>,
    )
    expect(resizeCallbacks).toHaveLength(1)
    unmount()
    expect(disconnects).toBeGreaterThanOrEqual(1)
  })
})
