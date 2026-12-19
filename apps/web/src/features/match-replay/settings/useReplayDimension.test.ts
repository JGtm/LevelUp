/**
 * useReplayDimension.test.ts — l'emplacement du commutateur 2D / 3D n'existe que si le serveur offre la vue 3D (la
 * capacité du bootstrap `can_view_replay_3d`, seule lecture) ; le choix est mémorisé et partagé par sa clé entre deux
 * instances ; sans offre la vue est toujours la 2D ; un lien `?view=3d` ne vaut que pour l'ouverture et n'écrit rien.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'

import { setDimensionOpening } from './dimensionOpening'
import { REPLAY_DIMENSION_KEY } from './replayPreferences'
import { useOpenInDimension, useReplayDimension } from './useReplayDimension'

function offer(on: boolean) {
  act(() =>
    useAppShellStore.setState({
      capabilities: Object.assign(testCapabilities(desktopCapabilities()), { can_view_replay_3d: on }),
    }),
  )
}

beforeEach(() => {
  window.localStorage.clear()
  offer(false)
})
afterEach(() => {
  setDimensionOpening(null)
  act(() => useAppShellStore.setState({ capabilities: null }))
})

describe('useReplayDimension', () => {
  it('3D non offerte : indisponible, 2D, même avec une préférence 3D retenue', () => {
    window.localStorage.setItem(REPLAY_DIMENSION_KEY, '3d')
    const { result } = renderHook(() => useReplayDimension())
    expect(result.current.available).toBe(false)
    expect(result.current.value).toBe('2d')
  })

  it('3D offerte : la 2D au départ, la bascule change la vue et la retient', () => {
    offer(true)
    const { result } = renderHook(() => useReplayDimension())
    expect(result.current.available).toBe(true)
    expect(result.current.value).toBe('2d')
    act(() => result.current.onChange('3d'))
    expect(result.current.value).toBe('3d')
    expect(window.localStorage.getItem(REPLAY_DIMENSION_KEY)).toBe('3d')
  })

  it('une préférence 3D retenue s’ouvre en 3D ; une valeur inconnue vaut la 2D', () => {
    offer(true)
    window.localStorage.setItem(REPLAY_DIMENSION_KEY, '3d')
    expect(renderHook(() => useReplayDimension()).result.current.value).toBe('3d')
    window.localStorage.setItem(REPLAY_DIMENSION_KEY, 'autre')
    expect(renderHook(() => useReplayDimension()).result.current.value).toBe('2d')
  })

  it('deux instances (canevas et menu) bougent ensemble par la clé partagée', () => {
    offer(true)
    const a = renderHook(() => useReplayDimension())
    const b = renderHook(() => useReplayDimension())
    act(() => a.result.current.onChange('3d'))
    expect(b.result.current.value).toBe('3d')
    act(() => b.result.current.onChange('2d'))
    expect(a.result.current.value).toBe('2d')
  })
})

describe('useOpenInDimension (lien ?view=3d)', () => {
  it('ouvre en 3D sans écrire le choix mémorisé, et le lève à la sortie de la page', () => {
    offer(true)
    const page = renderHook(() => useOpenInDimension('3d'))
    const canvas = renderHook(() => useReplayDimension())
    expect(canvas.result.current.value).toBe('3d')
    expect(window.localStorage.getItem(REPLAY_DIMENSION_KEY)).toBeNull()
    page.unmount()
    expect(canvas.result.current.value).toBe('2d')
  })

  it('la demande du lien est lue dès le premier rendu de la page, avant ses effets', () => {
    offer(true)
    const seen: string[] = []
    renderHook(() => {
      useOpenInDimension('3d')
      seen.push(useReplayDimension().value)
    })
    expect(seen[0]).toBe('3d')
  })

  it('le choix du joueur au segment remplace la demande du lien et se mémorise', () => {
    offer(true)
    renderHook(() => useOpenInDimension('3d'))
    const { result } = renderHook(() => useReplayDimension())
    act(() => result.current.onChange('2d'))
    expect(result.current.value).toBe('2d')
    expect(window.localStorage.getItem(REPLAY_DIMENSION_KEY)).toBe('2d')
  })

  it('3D non offerte : le lien ouvre la 2D', () => {
    renderHook(() => useOpenInDimension('3d'))
    expect(renderHook(() => useReplayDimension()).result.current.value).toBe('2d')
  })

  it('sans paramètre : rien n’est demandé', () => {
    offer(true)
    renderHook(() => useOpenInDimension(undefined))
    expect(renderHook(() => useReplayDimension()).result.current.value).toBe('2d')
  })
})
