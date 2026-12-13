/**
 * Tests — useReplayPlayback : la lecture automatique attend la scène 3D qui charge (`holdAutoplay`). Elle part quand la
 * scène est prête, une seule fois ; un geste pendant l'attente l'annule.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createRef, type RefObject } from 'react'

import { testReplayDoc } from '../test/testDoc'
import { useReplayPlayback } from './useReplayPlayback'
import { AUTOPLAY_KEY } from '../settings/useReplaySettings'

const DOC = testReplayDoc({ frameCount: 51 })
let pending: FrameRequestCallback[] = []

beforeEach(() => {
  localStorage.clear()
  localStorage.setItem(AUTOPLAY_KEY, 'true')
  pending = []
  vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
    pending.push(cb)
    return pending.length
  })
  vi.stubGlobal('cancelAnimationFrame', () => {})
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('useReplayPlayback — la lecture automatique attend la scène 3D (holdAutoplay)', () => {
  function mountHeld(hold: boolean) {
    const frameRef = createRef<number>() as RefObject<number>
    frameRef.current = 0
    return renderHook(
      ({ holdAutoplay }: { holdAutoplay: boolean }) =>
        useReplayPlayback({
          doc: DOC, playWindow: null, baseFps: 10, speed: 1, renderWidth: 480, frameRef, draw: vi.fn(),
          soundTick: vi.fn(), soundSeek: vi.fn(), onEnded: vi.fn(), onTransportGesture: vi.fn(), holdAutoplay,
        }),
      { initialProps: { holdAutoplay: hold } },
    )
  }

  it('préférence allumée, scène en chargement : en pause, puis la lecture part quand la scène est prête', () => {
    const { result, rerender } = mountHeld(true)
    expect(result.current.playing).toBe(false)
    expect(pending).toHaveLength(0)
    rerender({ holdAutoplay: false })
    expect(result.current.playing).toBe(true)
  })

  it('préférence éteinte : la scène prête ne lance rien', () => {
    localStorage.setItem(AUTOPLAY_KEY, 'false')
    const { result, rerender } = mountHeld(true)
    rerender({ holdAutoplay: false })
    expect(result.current.playing).toBe(false)
  })

  it('« Lecture » puis « Pause » pendant le chargement : la scène prête ne relance pas la lecture', () => {
    const { result, rerender } = mountHeld(true)
    act(() => result.current.togglePlay())
    expect(result.current.playing).toBe(true)
    act(() => result.current.togglePlay())
    rerender({ holdAutoplay: false })
    expect(result.current.playing).toBe(false)
  })

  it('une attente qui se lève après le départ n arrête pas la lecture', () => {
    const { result, rerender } = mountHeld(false)
    expect(result.current.playing).toBe(true)
    rerender({ holdAutoplay: true })
    expect(result.current.playing).toBe(true)
  })
})
