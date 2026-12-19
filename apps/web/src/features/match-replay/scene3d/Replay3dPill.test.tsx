/**
 * Replay3dPill.test.tsx — la réduction du bandeau de génération : voile retiré et pastille dans les deux étapes,
 * réouverture au clic, redéploiement sur échec, nouvelle préparation ou changement de match, pastille « prêt » puis disparition, la vue 2D n'y monte rien (la couche 3D ne rend pas la scène en 2D).
 */
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { SceneHost } from '@jgtm/infinite-theater-3d-scene'

import type { BandView, StageView } from './scene3dStageLogic'
import { Replay3dStage } from './Replay3dStage'
import { READY_PILL_MS } from './useBandReduction'
import type { Replay3dStageProps } from './useReplay3dLayer'

vi.mock('./SceneMount', () => ({ SceneMount: () => <div data-testid="scene3d-mount" /> }))

const COMMANDS = { prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }
const HOST = { quality: 'standard' } as SceneHost

function props(view: StageView, matchId = 'match-a'): Replay3dStageProps & { locale: 'fr' | 'en' } {
  return {
    view, matchId, host: view.kind === 'scene' ? HOST : null, high: null, commands: COMMANDS,
    camera: { mode: 'fp', active: 'fp', setMode: vi.fn(), top: false, toggleTop: vi.fn() },
    quality: { chosen: 'high', choose: vi.fn(), standardReady: true },
    loadFailed: false, documentPending: false, onError: vi.fn(), onHandle: vi.fn(), locale: 'fr',
  }
}
const bandView = (b: BandView): StageView => ({ kind: 'band', band: b })
const PREPARING = bandView({ kind: 'building', preparing: true, progress: 0 })
const BUILDING = bandView({ kind: 'building', preparing: false, progress: 0.42 })
const SCENE: StageView = { kind: 'scene', quality: 'standard' }

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

const reduce = () => fireEvent.click(screen.getByRole('button', { name: 'Réduire' }))

describe('pastille du bandeau de génération', () => {
  it('réduit en préparation : plus de voile, pastille « Préparation… » nommée par le bandeau', () => {
    render(<Replay3dStage {...props(PREPARING)} />)
    reduce()
    expect(screen.queryByTestId('replay3d-band')).toBeNull()
    const pill = screen.getByRole('button', { name: 'Afficher le bandeau : Préparation des données du match…' })
    expect(pill).toHaveTextContent('Préparation…')
    expect(screen.getByRole('progressbar')).not.toHaveAttribute('aria-valuenow')
  })

  it('réduit en génération : « 42 % », progressbar valorisée, un clic redéploie le bandeau', () => {
    render(<Replay3dStage {...props(BUILDING)} />)
    reduce()
    expect(screen.queryByTestId('replay3d-band')).toBeNull()
    const pill = screen.getByRole('button', { name: 'Afficher le bandeau : Génération du rejeu 3D : 42 %' })
    expect(pill).toHaveTextContent('42 %')
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '42')
    fireEvent.click(pill)
    expect(screen.getByTestId('replay3d-band')).toBeInTheDocument()
    expect(screen.queryByTestId('replay3d-pill')).toBeNull()
  })

  it('un échec pendant la réduction redéploie le bandeau, et il reste déployé à la nouvelle préparation', () => {
    const { rerender } = render(<Replay3dStage {...props(PREPARING)} />)
    reduce()
    rerender(<Replay3dStage {...props(bandView({ kind: 'failed', retryable: true, message: 'Raté.' }))} />)
    expect(screen.getByTestId('replay3d-band')).toHaveTextContent('Raté.')
    expect(screen.queryByRole('button', { name: 'Réduire' })).toBeNull()
    rerender(<Replay3dStage {...props(PREPARING)} />)
    expect(screen.getByTestId('replay3d-band')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Réduire' })).toBeInTheDocument()
  })

  it('la réduction survit au passage de la préparation à la génération', () => {
    const { rerender } = render(<Replay3dStage {...props(PREPARING)} />)
    reduce()
    rerender(<Replay3dStage {...props(BUILDING)} />)
    expect(screen.getByTestId('replay3d-pill')).toHaveTextContent('42 %')
  })

  it('fin pendant la réduction : « Rejeu 3D prêt » sur la scène, puis plus rien', () => {
    const { rerender } = render(<Replay3dStage {...props(BUILDING)} />)
    reduce()
    rerender(<Replay3dStage {...props(SCENE)} />)
    expect(screen.getByTestId('scene3d-mount')).toBeInTheDocument()
    expect(screen.getByTestId('replay3d-ready-pill')).toHaveTextContent('Rejeu 3D prêt')
    act(() => { vi.advanceTimersByTime(READY_PILL_MS + 50) })
    expect(screen.queryByTestId('replay3d-ready-pill')).toBeNull()
    expect(screen.getByTestId('scene3d-mount')).toBeInTheDocument()
  })

  it('changer de match pendant la réduction : le bandeau du nouveau match repart déplié, même sans passer par un autre état', () => {
    const { rerender } = render(<Replay3dStage {...props(BUILDING, 'match-a')} />)
    reduce()
    expect(screen.getByTestId('replay3d-pill')).toBeInTheDocument()
    rerender(<Replay3dStage {...props(BUILDING, 'match-b')} />)
    expect(screen.queryByTestId('replay3d-pill')).toBeNull()
    expect(screen.getByTestId('replay3d-band')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Réduire' })).toBeInTheDocument()
  })

  it('fin sans réduction : aucune pastille', () => {
    const { rerender } = render(<Replay3dStage {...props(BUILDING)} />)
    rerender(<Replay3dStage {...props(SCENE)} />)
    expect(screen.queryByTestId('replay3d-ready-pill')).toBeNull()
  })

})
