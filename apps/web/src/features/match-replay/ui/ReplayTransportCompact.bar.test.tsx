/**
 * Tests — la barre de lecture d'une ligne, sous ses deux décisions : sur combien de lignes elle se range (la frise
 * passe seule en tête quand elle n'aurait plus sa largeur minimale) et sous quelle forme elle se montre au Cinéma
 * (fine en lecture, pleine à la pause, au survol, au clavier et juste après une touche ; autres
 * cadres : toujours pleine ; mouvement réduit : sans transition).
 */
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { COTES_BARRE_COMPACTE as C } from '../model/cotesBarreCompacte'
import type { ReplayFrame } from '../model/replayFrame'
import { MARGE_BASCULE_PX } from '../model/rowLayout'
import { requiredWidthOneLine } from '../model/transportBarLogic'
import { REPLAY_TEXT } from '../i18n/i18n'
import { makeFrameControl } from '../test/frameControlStub'
import { makeCommands } from '../test/transportStubs'
import { ReplayTransportCompact } from './ReplayTransportCompact'

const T = REPLAY_TEXT.fr

function barOf(container: HTMLElement): HTMLElement {
  return container.querySelector('[data-replay-transport="compact"]') as HTMLElement
}

function renderBar(over: { frame?: ReplayFrame; playing?: boolean } = {}) {
  const { frame = 'cinema', playing = true } = over
  const commands = makeCommands({ frameControl: makeFrameControl(frame), playing })
  const view = render(<ReplayTransportCompact {...commands} />)
  const rerender = () => view.rerender(<ReplayTransportCompact {...commands} />)
  return { ...view, rerender, root: barOf(view.container) }
}

function mockReducedMotion(matches: boolean) {
  const matchMedia = vi.fn().mockReturnValue({ matches })
  Object.defineProperty(window, 'matchMedia', { value: matchMedia, configurable: true, writable: true })
}

/** Fait répondre `:focus-visible` à tous les éléments (le moteur de test ne sait pas ce qu'est un focus clavier). */
function mockFocusVisible(answer: boolean) {
  const original = Element.prototype.matches
  vi.spyOn(Element.prototype, 'matches').mockImplementation(function (this: Element, selector: string) {
    return selector === ':focus-visible' ? answer : original.call(this, selector)
  })
}

beforeEach(() => mockReducedMotion(false))
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('La forme de la barre au Cinéma', () => {
  it('en lecture, au repos : fine — plus basse, réduite, translucide', () => {
    const { root } = renderBar()
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
    expect(root.style.height).toBe(`${C.fineHauteurPx}px`)
    expect((root.firstElementChild as HTMLElement).style.transform).toBe(`scale(${C.fineEchelle})`)
    expect(root.className).toContain('backdrop-blur')
  })

  it('à la pause : pleine', () => {
    const { root } = renderBar({ playing: false })
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    expect(root.style.height).toBe(`${C.barreHauteurPx}px`)
    expect((root.firstElementChild as HTMLElement).style.transform).toBe('')
  })

  it('au survol : pleine ; le pointeur parti, elle le reste le temps du geste récent, puis redevient fine', () => {
    vi.useFakeTimers()
    const { root } = renderBar()
    fireEvent.pointerEnter(root)
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    fireEvent.pointerLeave(root)
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    act(() => void vi.advanceTimersByTime(C.fineRetenuMs - 1))
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    act(() => void vi.advanceTimersByTime(1))
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
  })

  it('une touche du clavier la rend pleine pour la durée du geste récent', () => {
    vi.useFakeTimers()
    const { root } = renderBar()
    fireEvent.keyDown(window, { key: 'ArrowRight' })
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    act(() => void vi.advanceTimersByTime(C.fineRetenuMs))
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
  })

  it("le focus du clavier sur une commande la rend pleine et opaque, tant qu'il y est", () => {
    vi.useFakeTimers()
    mockFocusVisible(true)
    const { root } = renderBar()
    const speed = screen.getByRole('button', { name: T.speed })
    act(() => speed.focus())
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    expect(root.style.opacity).toBe('')
    act(() => void vi.advanceTimersByTime(10 * C.fineRetenuMs))
    expect(root).toHaveAttribute('data-replay-bar-form', 'pleine')
    act(() => speed.blur())
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
  })

  it('un focus donné à la souris (pas un focus clavier) ne garde pas la barre pleine', () => {
    mockFocusVisible(false)
    const { root } = renderBar()
    act(() => screen.getByRole('button', { name: T.speed }).focus())
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
  })

  it('sur le plan : la marge du socle ; dans le bloc : la marge du socle et le fond léger', () => {
    const posee = renderBar({ playing: false })
    expect((posee.root.firstElementChild as HTMLElement).style.padding).toBe(`0px ${C.margeXPx}px`)
    expect(posee.root.className).toContain('bg-background/70')
    cleanup()
    const dansLeBloc = renderBar({ frame: 'standard' })
    expect((dansLeBloc.root.firstElementChild as HTMLElement).style.padding).toBe(`0px ${C.margeXPx}px`)
    expect(dansLeBloc.root.className).toContain('bg-background/40')
  })

  it('Standard : toujours pleine', () => {
    expect(renderBar({ frame: 'standard' }).root).toHaveAttribute('data-replay-bar-form', 'pleine')
  })

  it("mouvement réduit demandé : aucune transition, la forme change d'un coup", () => {
    mockReducedMotion(true)
    const { root } = renderBar()
    expect(root.style.transition).toBe('')
    expect((root.firstElementChild as HTMLElement).style.transition).toBe('')
  })

  it('sans préférence de mouvement réduit : transitions courtes sur la hauteur et la réduction', () => {
    const { root } = renderBar()
    expect(root.style.transition).toContain('height')
    expect((root.firstElementChild as HTMLElement).style.transition).toContain('transform')
  })
})

describe('Les lignes de la barre', () => {
  let clientWidth = 0

  beforeEach(() => {
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(40)
    vi.spyOn(Element.prototype, 'clientWidth', 'get').mockImplementation(() => clientWidth)
  })

  /** Le seuil de la barre rendue : ses groupes visibles, boîte de 40 px (simulée) et marges propres, hors frise. */
  function requiredOf(root: HTMLElement): number {
    const row = root.firstElementChild as HTMLElement
    const groups = Array.from(row.children)
      .filter((el) => !el.hasAttribute('data-replay-bar-timeline') && !el.hasAttribute('data-replay-bar-break'))
      .map((el) => {
        const style = getComputedStyle(el)
        return 40 + (parseFloat(style.marginLeft) || 0) + (parseFloat(style.marginRight) || 0)
      })
    return requiredWidthOneLine(groups)
  }

  it('large : une ligne, la frise prend la place restante', () => {
    clientWidth = 2000
    const { root } = renderBar({ frame: 'cinema', playing: false })
    expect(root).toHaveAttribute('data-replay-bar-lines', '1')
    expect(root.style.height).toBe(`${C.barreHauteurPx}px`)
    const slot = root.querySelector('[data-replay-bar-timeline]') as HTMLElement
    expect(slot.style.order).toBe('')
    expect((root.querySelector('[data-replay-bar-speed]') as HTMLElement).style.order).toBe('')
    expect((root.querySelector('[data-replay-bar-break]') as HTMLElement).style.display).toBe('none')
  })

  it('étroit : deux lignes ; la vitesse reste sur la première, la frise passe sur la seconde avec le zoom, la capture et les cadres', () => {
    clientWidth = 300
    const { root } = renderBar({ frame: 'cinema', playing: false })
    expect(root).toHaveAttribute('data-replay-bar-lines', '2')
    const row = root.firstElementChild as HTMLElement
    const slot = root.querySelector('[data-replay-bar-timeline]') as HTMLElement
    const speed = root.querySelector('[data-replay-bar-speed]') as HTMLElement
    const rupture = root.querySelector('[data-replay-bar-break]') as HTMLElement
    // Première rangée : rang 0 ; rupture : rang 1, sur toute la largeur ; seconde rangée : rang 2.
    expect(speed.style.order).toBe('0')
    expect(rupture.style.order).toBe('1')
    expect(rupture.style.flexBasis).toBe('100%')
    expect(rupture.style.display).not.toBe('none')
    expect(slot.style.order).toBe('2')
    expect(row.className).toContain('[&>[data-replay-bar-timeline]~*]:order-2')
    expect(slot.style.minWidth).toBe(`${C.friseLargeurMinPx + 2 * C.friseMargePx}px`)
    expect(slot.style.height).toBe(`${C.deuxLignesFriseHauteurPx}px`)
    expect(root.style.height).toBe('')
    expect(screen.getByRole('slider', { name: T.time })).toBeInTheDocument()
  })

  it('la frise a sa largeur minimale dans la barre', () => {
    clientWidth = 2000
    const { root } = renderBar({ frame: 'cinema', playing: false })
    const frise = root.querySelector('[data-replay-cursor-host]') as HTMLElement
    expect(frise.style.minWidth).toBe(`${C.friseLargeurMinPx}px`)
  })

  it('le seuil se lit sur les groupes mesurés, et la marge de bascule retient les deux lignes', () => {
    clientWidth = 2000
    const view = renderBar({ frame: 'cinema', playing: false })
    const required = requiredOf(view.root)
    clientWidth = required - 1
    view.rerender()
    expect(view.root).toHaveAttribute('data-replay-bar-lines', '2')
    clientWidth = required + MARGE_BASCULE_PX - 1
    view.rerender()
    expect(view.root).toHaveAttribute('data-replay-bar-lines', '2')
    clientWidth = required + MARGE_BASCULE_PX
    view.rerender()
    expect(view.root).toHaveAttribute('data-replay-bar-lines', '1')
  })

  it('largeur pas encore mesurée : une ligne', () => {
    clientWidth = 0
    expect(renderBar({ frame: 'cinema', playing: false }).root).toHaveAttribute('data-replay-bar-lines', '1')
  })

  it('au Cinéma, la forme fine sur deux lignes garde les deux lignes (la décision ne dépend pas de la forme)', () => {
    clientWidth = 300
    const { root } = renderBar()
    expect(root).toHaveAttribute('data-replay-bar-form', 'fine')
    expect(root).toHaveAttribute('data-replay-bar-lines', '2')
  })
})
