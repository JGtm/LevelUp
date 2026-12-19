/**
 * Tests — ReplayTracksFold (la zone repliable des pistes de la frise).
 *
 * Ce qu'ils protègent : l'enveloppe annonce son état cible à la mesure de la place du terrain ; repliée au départ elle
 * ne monte rien ; replier garde le contenu le temps de la transition puis le retire, hors clavier et lecteurs d'écran
 * pendant ce temps ; mouvement réduit demandé, ni transition ni contenu retardé.
 */
import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { FOLD_ATTR, FOLD_MS, FOLD_OPEN_ATTR } from '../hooks/useFoldPresence'
import { ReplayTracksFold } from './ReplayTracksFold'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

const fold = (container: HTMLElement) => container.querySelector(`[${FOLD_ATTR}]`) as HTMLElement

describe('ReplayTracksFold', () => {
  it('ouverte : le contenu est là, l’état cible est annoncé, la hauteur est celle du contenu', () => {
    const { container } = render(<ReplayTracksFold open><p>pistes</p></ReplayTracksFold>)
    expect(screen.getByText('pistes')).toBeTruthy()
    expect(fold(container).getAttribute(FOLD_OPEN_ATTR)).toBe('true')
    expect(fold(container).style.gridTemplateRows).toBe('1fr')
    expect(fold(container).style.transition).toContain(`${FOLD_MS}ms`)
    expect(fold(container).hasAttribute('inert')).toBe(false)
  })

  it('repliée au départ : l’enveloppe est là, à zéro, sans contenu', () => {
    const { container } = render(<ReplayTracksFold open={false}><p>pistes</p></ReplayTracksFold>)
    expect(screen.queryByText('pistes')).toBeNull()
    expect(fold(container).getAttribute(FOLD_OPEN_ATTR)).toBe('false')
    expect(fold(container).style.gridTemplateRows).toBe('0fr')
  })

  it('replier : le contenu reste le temps de la transition, inerte, puis disparaît', () => {
    const { container, rerender } = render(<ReplayTracksFold open><p>pistes</p></ReplayTracksFold>)
    rerender(<ReplayTracksFold open={false}><p>pistes</p></ReplayTracksFold>)
    expect(screen.getByText('pistes')).toBeTruthy()
    expect(fold(container).style.gridTemplateRows).toBe('0fr')
    expect(fold(container).hasAttribute('inert')).toBe(true)
    act(() => {
      vi.advanceTimersByTime(FOLD_MS)
    })
    expect(screen.queryByText('pistes')).toBeNull()
  })

  it('mouvement réduit demandé : aucune transition, le contenu part avec l’état', () => {
    const matchMedia = window.matchMedia
    window.matchMedia = ((q: string) => ({ ...matchMedia(q), matches: true })) as typeof window.matchMedia
    try {
      const { container, rerender } = render(<ReplayTracksFold open><p>pistes</p></ReplayTracksFold>)
      expect(fold(container).style.transition).toBe('')
      rerender(<ReplayTracksFold open={false}><p>pistes</p></ReplayTracksFold>)
      expect(screen.queryByText('pistes')).toBeNull()
    } finally {
      window.matchMedia = matchMedia
    }
  })
})
