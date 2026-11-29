/**
 * useHeaderFolded — la barre repliée apparaît quand la carte d'en-tête sort de l'écran, par un
 * IntersectionObserver (aucun écouteur de défilement). jsdom n'en a pas : un faux, piloté à la main.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render } from '@testing-library/react'
import { useRef } from 'react'
import { FOLDED_BAR_HEIGHT_PX, useHeaderFolded } from './useHeaderFolded'

interface FakeObserver {
  callback: IntersectionObserverCallback
  options: IntersectionObserverInit | undefined
  observed: Element[]
  disconnected: boolean
}

let observers: FakeObserver[] = []

beforeEach(() => {
  observers = []
  class FakeIntersectionObserver {
    private readonly self: FakeObserver
    constructor(callback: IntersectionObserverCallback, options?: IntersectionObserverInit) {
      this.self = { callback, options, observed: [], disconnected: false }
      observers.push(this.self)
    }
    observe(el: Element) {
      this.self.observed.push(el)
    }
    disconnect() {
      this.self.disconnected = true
    }
    unobserve() {}
    takeRecords() {
      return []
    }
  }
  vi.stubGlobal('IntersectionObserver', FakeIntersectionObserver)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

function Probe() {
  const ref = useRef<HTMLDivElement>(null)
  const folded = useHeaderFolded(ref)
  return (
    <div>
      <div ref={ref} />
      <span data-testid="state">{folded ? 'folded' : 'open'}</span>
    </div>
  )
}

function emit(entry: { isIntersecting: boolean; bottom: number; rootTop?: number }) {
  act(() => {
    observers[0].callback(
      [
        {
          isIntersecting: entry.isIntersecting,
          boundingClientRect: { bottom: entry.bottom } as DOMRectReadOnly,
          rootBounds: entry.rootTop == null ? null : ({ top: entry.rootTop } as DOMRectReadOnly),
        } as IntersectionObserverEntry,
      ],
      observers[0] as unknown as IntersectionObserver,
    )
  })
}

describe('useHeaderFolded', () => {
  it('observe la carte, racine rétrécie de la hauteur de la barre, seuil 0', () => {
    render(<Probe />)
    expect(observers).toHaveLength(1)
    expect(observers[0].observed).toHaveLength(1)
    expect(observers[0].options?.rootMargin).toBe(`-${FOLDED_BAR_HEIGHT_PX}px 0px 0px 0px`)
    expect(observers[0].options?.threshold).toBe(0)
  })

  it('la racine est le plus proche ancêtre qui défile, pas un ancêtre plus lointain ni la fenêtre', () => {
    function Scrolling() {
      const ref = useRef<HTMLDivElement>(null)
      useHeaderFolded(ref)
      return (
        <div data-testid="outer" style={{ overflowY: 'scroll' }}>
          <div data-testid="wrapper" style={{ overflowY: 'visible' }}>
            <div data-testid="inner" style={{ overflowY: 'auto' }}>
              <div ref={ref} />
            </div>
          </div>
        </div>
      )
    }
    const { getByTestId } = render(<Scrolling />)
    expect(observers[0].options?.root).toBe(getByTestId('inner'))
    expect(observers[0].options?.root).not.toBe(getByTestId('outer'))
    expect(observers[0].options?.root).not.toBe(getByTestId('wrapper'))
  })

  it('sans ancêtre qui défile : racine nulle, donc la fenêtre', () => {
    render(<Probe />)
    expect(observers[0].options?.root).toBeNull()
  })

  it('carte à l’écran : déplié', () => {
    const { getByTestId } = render(<Probe />)
    emit({ isIntersecting: true, bottom: 400, rootTop: 56 })
    expect(getByTestId('state').textContent).toBe('open')
  })

  it('carte sortie par le haut : replié ; elle revient : déplié', () => {
    const { getByTestId } = render(<Probe />)
    emit({ isIntersecting: false, bottom: 20, rootTop: 56 })
    expect(getByTestId('state').textContent).toBe('folded')
    emit({ isIntersecting: true, bottom: 300, rootTop: 56 })
    expect(getByTestId('state').textContent).toBe('open')
  })

  it('carte hors de l’écran par le BAS (pas encore atteinte) : déplié', () => {
    const { getByTestId } = render(<Probe />)
    emit({ isIntersecting: false, bottom: 1400, rootTop: 56 })
    expect(getByTestId('state').textContent).toBe('open')
  })

  it('sans bornes de racine : le bas de la barre est la hauteur de la barre', () => {
    const { getByTestId } = render(<Probe />)
    emit({ isIntersecting: false, bottom: FOLDED_BAR_HEIGHT_PX })
    expect(getByTestId('state').textContent).toBe('folded')
  })

  it('déconnecte l’observateur au démontage', () => {
    const { unmount } = render(<Probe />)
    unmount()
    expect(observers[0].disconnected).toBe(true)
  })

  it('sans IntersectionObserver : jamais replié, aucune erreur', () => {
    vi.unstubAllGlobals()
    vi.stubGlobal('IntersectionObserver', undefined)
    const { getByTestId } = render(<Probe />)
    expect(getByTestId('state').textContent).toBe('open')
  })
})
