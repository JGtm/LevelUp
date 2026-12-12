/**
 * sceneSessionKeeper : la session de la scène gardée d'une ouverture à l'autre, libérée à la sortie définitive.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createSceneSessionKeeper, SCENE_RETAIN_MS } from './sceneSessionKeeper'

const release = vi.fn()

beforeEach(() => {
  vi.useFakeTimers()
  release.mockClear()
})
afterEach(() => vi.useRealTimers())

describe('sceneSessionKeeper', () => {
  it('une ouverture ne libère rien, même après une autre ouverture (la scène retire elle-même l’ancienne carte)', () => {
    const k = createSceneSessionKeeper({ release })
    k.open()
    k.leave()
    k.open()
    expect(release).not.toHaveBeenCalled()
    expect(k.holding()).toBe(true)
  })

  it('rouvrir avant le délai garde la session et annule la libération', () => {
    const k = createSceneSessionKeeper({ release })
    k.open()
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    k.open()
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).not.toHaveBeenCalled()
    expect(k.holding()).toBe(true)
  })

  it('la sortie définitive libère à la fin du délai, une seule fois', () => {
    const k = createSceneSessionKeeper({ release })
    k.open()
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    expect(release).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(release).toHaveBeenCalledTimes(1)
    expect(k.holding()).toBe(false)
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).toHaveBeenCalledTimes(1)
  })

  it('une deuxième sortie repart du début du délai', () => {
    const k = createSceneSessionKeeper({ release })
    k.open()
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    expect(release).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(release).toHaveBeenCalledTimes(1)
  })

  it('sortir sans avoir jamais monté de scène ne programme rien', () => {
    const k = createSceneSessionKeeper({ release })
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).not.toHaveBeenCalled()
  })
})
