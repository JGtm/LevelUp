/**
 * useOpenFollow — le lien « Voir dans le rejeu » d'un temps fort (`?follow=<xuid>`) fait suivre son joueur par la
 * caméra à l'ouverture, une fois, quand le roster du match est lu.
 */
import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import { useOpenFollow } from './useOpenFollow'

const player = (xuid: string): ReplayPlayer => ({ xuid, lives: [] }) as unknown as ReplayPlayer

describe('useOpenFollow', () => {
  it('suit le joueur demandé dès qu’il est au roster', () => {
    const onFollow = vi.fn()
    renderHook(() => useOpenFollow('m1', 'x-a', onFollow, [player('x-a'), player('x-b')]))
    expect(onFollow).toHaveBeenCalledTimes(1)
    expect(onFollow).toHaveBeenCalledWith('x-a')
  })

  it('attend le roster : rien tant que le match n’est pas lu, puis un seul suivi', () => {
    const onFollow = vi.fn()
    const { rerender } = renderHook(({ players }) => useOpenFollow('m1', 'x-a', onFollow, players), {
      initialProps: { players: [] as ReplayPlayer[] },
    })
    expect(onFollow).not.toHaveBeenCalled()
    rerender({ players: [player('x-a')] })
    rerender({ players: [player('x-a'), player('x-b')] })
    expect(onFollow).toHaveBeenCalledTimes(1)
  })

  it('une fois appliqué, un geste de la main qui éteint le suivi n’est pas rejoué à chaque rendu', () => {
    const onFollow = vi.fn()
    const players = [player('x-a')]
    const { rerender } = renderHook(() => useOpenFollow('m1', 'x-a', onFollow, players))
    rerender()
    rerender()
    expect(onFollow).toHaveBeenCalledTimes(1)
  })

  it('sans lien (pas de `follow`) : personne n’est suivi', () => {
    const onFollow = vi.fn()
    renderHook(() => useOpenFollow('m1', undefined, onFollow, [player('x-a')]))
    expect(onFollow).not.toHaveBeenCalled()
  })

  it('un joueur absent du roster : personne n’est suivi (jamais un joueur deviné)', () => {
    const onFollow = vi.fn()
    renderHook(() => useOpenFollow('m1', 'x-z', onFollow, [player('x-a')]))
    expect(onFollow).not.toHaveBeenCalled()
  })

  it('le match change (même composant, autre `$matchId`) : le lien se rejoue pour le nouveau match', () => {
    const onFollow = vi.fn()
    const players = [player('x-a')]
    const { rerender } = renderHook(({ scope }) => useOpenFollow(scope, 'x-a', onFollow, players), {
      initialProps: { scope: 'm1' },
    })
    rerender({ scope: 'm2' })
    expect(onFollow).toHaveBeenCalledTimes(2)
  })
})
