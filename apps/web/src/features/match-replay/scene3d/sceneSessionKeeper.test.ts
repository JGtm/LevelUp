/**
 * sceneSessionKeeper : une seule carte gardée, remplacée à l'ouverture d'une autre, libérée à la sortie définitive.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createSceneSessionKeeper, SCENE_RETAIN_MS, sceneSessionKey } from './sceneSessionKeeper'

const release = vi.fn()

beforeEach(() => {
  vi.useFakeTimers()
  release.mockClear()
})
afterEach(() => vi.useRealTimers())

describe('sceneSessionKeeper', () => {
  it('sans clé de carte, la clé porte le match et la qualité', () => {
    expect(sceneSessionKey({ matchId: 'm1', quality: 'high' })).not.toBe(sceneSessionKey({ matchId: 'm1', quality: 'standard' }))
    expect(sceneSessionKey({ matchId: 'm1', quality: 'high' })).not.toBe(sceneSessionKey({ matchId: 'm2', quality: 'high' }))
  })

  it('avec une clé de carte, deux matchs de la même carte et de la même qualité ont la même clé', () => {
    const a = sceneSessionKey({ matchId: 'm1', mapKey: 'carte-a', quality: 'standard' })
    expect(sceneSessionKey({ matchId: 'm2', mapKey: 'carte-a', quality: 'standard' })).toBe(a)
    expect(sceneSessionKey({ matchId: 'm1', mapKey: 'carte-a', quality: 'high' })).not.toBe(a)
    expect(sceneSessionKey({ matchId: 'm1', mapKey: 'carte-b', quality: 'standard' })).not.toBe(a)
    // Un identifiant de match ne se confond jamais avec une clé de carte de même texte.
    expect(sceneSessionKey({ matchId: 'carte-a', quality: 'standard' })).not.toBe(a)
  })

  it('la première ouverture ne libère rien', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a')
    expect(release).not.toHaveBeenCalled()
    expect(k.held()).toBe('a')
  })

  it('rouvrir la même clé avant le délai garde la carte et annule la libération', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a')
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    k.open('a')
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).not.toHaveBeenCalled()
    expect(k.held()).toBe('a')
  })

  it('ouvrir une autre clé remplace la carte gardée : libérée une fois, la nouvelle est gardée', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a')
    k.leave()
    k.open('b')
    expect(release).toHaveBeenCalledTimes(1)
    expect(k.held()).toBe('b')
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).toHaveBeenCalledTimes(1)
  })

  it('la sortie définitive libère à la fin du délai, une seule fois', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a')
    k.leave()
    vi.advanceTimersByTime(SCENE_RETAIN_MS - 1)
    expect(release).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(release).toHaveBeenCalledTimes(1)
    expect(k.held()).toBeNull()
    vi.advanceTimersByTime(SCENE_RETAIN_MS * 2)
    expect(release).toHaveBeenCalledTimes(1)
  })

  it('une deuxième sortie repart du début du délai', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a')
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

  it('un changement de qualité de la scène montée suit la clé sans libérer', () => {
    const k = createSceneSessionKeeper({ release })
    k.open('a|standard')
    k.follow('a|high')
    k.leave()
    k.open('a|high')
    expect(release).not.toHaveBeenCalled()
  })
})
