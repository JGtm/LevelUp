/**
 * clipRenderBridge.test.tsx — la source qu'une toile publie pour la page de rendu : posée au montage, retirée au
 * démontage, relue par les abonnés.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  currentClipRenderSource,
  publishClipRenderSource,
  setClipRenderMode,
  useClipRenderMode,
  useClipRenderSource,
  usePublishClipRenderSource,
  type ClipRenderSource,
} from './clipRenderBridge'

function source(tag: string): ClipRenderSource {
  return { doc: { tag } as never, locale: 'fr', scene3d: null, soundVolume: 0.7, pause: vi.fn() }
}

afterEach(() => {
  publishClipRenderSource(null)
  setClipRenderMode(false)
})

describe('clipRenderBridge', () => {
  it('ne publie rien avant qu’une toile soit montée', () => {
    expect(currentClipRenderSource()).toBeNull()
  })

  it('publie la source de la toile montée, et la retire à son démontage', () => {
    const a = source('a')
    const { unmount } = renderHook(() => usePublishClipRenderSource(a))
    expect(currentClipRenderSource()).toBe(a)
    unmount()
    expect(currentClipRenderSource()).toBeNull()
  })

  it('un lecteur suit les changements de source', () => {
    const reader = renderHook(() => useClipRenderSource())
    expect(reader.result.current).toBeNull()
    const a = source('a')
    act(() => publishClipRenderSource(a))
    expect(reader.result.current).toBe(a)
    act(() => publishClipRenderSource(null))
    expect(reader.result.current).toBeNull()
  })

  it('remplace la source quand la toile en publie une nouvelle', () => {
    const a = source('a')
    const b = source('b')
    const { rerender } = renderHook(({ s }) => usePublishClipRenderSource(s), { initialProps: { s: a } })
    expect(currentClipRenderSource()).toBe(a)
    rerender({ s: b })
    expect(currentClipRenderSource()).toBe(b)
  })

  it('le mode rendu de clip se lit et se lève', () => {
    const reader = renderHook(() => useClipRenderMode())
    expect(reader.result.current).toBe(false)
    act(() => setClipRenderMode(true))
    expect(reader.result.current).toBe(true)
    act(() => setClipRenderMode(false))
    expect(reader.result.current).toBe(false)
  })
})
