/**
 * Tests — useFoldPresence (la présence d'une zone qui se replie en douceur).
 *
 * Ce qu'ils protègent : replier garde le contenu monté le temps de la transition puis le retire ; déplier le monte
 * tout de suite, repliée, et l'ouvre à l'image suivante (sans quoi aucune transition ne partirait) ; mouvement réduit,
 * tout suit l'état sans délai.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { FOLD_MS, useFoldPresence } from './useFoldPresence'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

const render = (open: boolean, animated: boolean) =>
  renderHook((p: { open: boolean }) => useFoldPresence(p.open, animated), { initialProps: { open } })

const advance = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms)
  })
}

describe('useFoldPresence', () => {
  it('ouverte au départ : montée et ouverte, sans transition à jouer', () => {
    const { result } = render(true, true)
    expect(result.current).toEqual({ mounted: true, rowsOpen: true })
  })

  it('repliée au départ : ni contenu ni hauteur', () => {
    const { result } = render(false, true)
    expect(result.current).toEqual({ mounted: false, rowsOpen: false })
  })

  it('replier : la hauteur part tout de suite, le contenu reste monté le temps de la transition', () => {
    const { result, rerender } = render(true, true)
    rerender({ open: false })
    expect(result.current).toEqual({ mounted: true, rowsOpen: false })
    advance(FOLD_MS - 1)
    expect(result.current.mounted).toBe(true)
    advance(1)
    expect(result.current).toEqual({ mounted: false, rowsOpen: false })
  })

  it('déplier : le contenu est monté tout de suite, replié, puis la hauteur s’ouvre à l’image suivante', () => {
    const { result, rerender } = render(false, true)
    rerender({ open: true })
    expect(result.current).toEqual({ mounted: true, rowsOpen: false })
    advance(40)
    expect(result.current).toEqual({ mounted: true, rowsOpen: true })
  })

  it('replier puis déplier avant la fin garde le contenu monté et rouvre la zone', () => {
    const { result, rerender } = render(true, true)
    rerender({ open: false })
    advance(FOLD_MS / 2)
    rerender({ open: true })
    advance(FOLD_MS * 2)
    expect(result.current).toEqual({ mounted: true, rowsOpen: true })
  })

  it('mouvement réduit : replier et déplier suivent l’état sans délai', () => {
    const { result, rerender } = render(true, false)
    rerender({ open: false })
    expect(result.current).toEqual({ mounted: false, rowsOpen: false })
    rerender({ open: true })
    expect(result.current).toEqual({ mounted: true, rowsOpen: true })
  })
})
