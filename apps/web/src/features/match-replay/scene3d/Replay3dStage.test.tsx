/**
 * Replay3dStage.test.tsx — la vue 3D à la place de la toile : un bandeau par état de préparation, avec ses mots et ses
 * boutons (jamais un bouton inactif), la scène montée quand elle est prête, et la barre de la haute définition. La scène
 * est simulée : `SceneMount` ne charge rien ici.
 */
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { SceneHost } from '@jgtm/infinite-theater-3d-scene'

import type { BandView, HighBar, StageView } from './scene3dStageLogic'
import { Replay3dStage } from './Replay3dStage'
import type { Replay3dStageProps } from './useReplay3dLayer'

vi.mock('./SceneMount', () => ({
  SceneMount: ({ host }: { host: SceneHost }) => <div data-testid="scene3d-mount" data-quality={host.quality} />,
}))

afterEach(cleanup)

function commands() {
  return { prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }
}

/** Les boutons d'action du bandeau, hors la croix qui rend la vue 2D (toujours là). */
function actionButtons(): HTMLElement[] {
  return screen.queryAllByRole('button').filter((b) => b.getAttribute('aria-label') !== 'Revenir à la vue 2D')
}

function props(view: StageView, over: Partial<Replay3dStageProps & { locale: 'fr' | 'en' }> = {}): Replay3dStageProps & { locale: 'fr' | 'en' } {
  return {
    view, host: null, high: null, commands: commands(),
    camera: { mode: 'fp', setMode: vi.fn(), top: false, toggleTop: vi.fn() },
    loadFailed: false, onError: vi.fn(), onHandle: vi.fn(), onClose: vi.fn(), locale: 'fr', ...over,
  }
}

const band = (b: BandView, over: Partial<Replay3dStageProps & { locale: 'fr' | 'en' }> = {}) => render(<Replay3dStage {...props({ kind: 'band', band: b }, over)} />)
const host = { quality: 'standard' } as SceneHost

describe('bandeau de préparation', () => {
  it('jamais généré : le mot, le rappel de la 2D et « Générer le rejeu 3D » qui demande le standard', () => {
    const p = props({ kind: 'band', band: { kind: 'absent' } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByText('Ce rejeu 3D n’est pas encore généré.')).toBeInTheDocument()
    expect(screen.getByText('La vue 2D reste disponible.')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Générer le rejeu 3D' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('standard')
  })

  it('en file : « position N », « Générer maintenant » et « Retirer de la file »', () => {
    const p = props({ kind: 'band', band: { kind: 'queued', waiting: false, position: 3 } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByText('Rejeu 3D en file d’attente : position 3.')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Générer maintenant' }))
    fireEvent.click(screen.getByRole('button', { name: 'Retirer de la file' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('standard')
    expect(p.commands.cancel).toHaveBeenCalledWith('standard')
  })

  it('en file à la position 1 : pas de « Générer maintenant » (déjà le suivant)', () => {
    band({ kind: 'queued', waiting: false, position: 1 })
    expect(screen.queryByRole('button', { name: 'Générer maintenant' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Retirer de la file' })).toBeInTheDocument()
  })

  it('en attente de la partie : le mot de la partie, pas de rang', () => {
    band({ kind: 'queued', waiting: true, position: 2 })
    expect(screen.getByText('En attente de la fin de la partie.')).toBeInTheDocument()
  })

  it('en construction : le pourcentage et « Annuler » ; la préparation des données a sa barre indéterminée', () => {
    const p = props({ kind: 'band', band: { kind: 'building', preparing: false, progress: 0.42 } })
    const { unmount } = render(<Replay3dStage {...p} />)
    expect(screen.getByText('Génération du rejeu 3D : 42 %')).toBeInTheDocument()
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '42')
    fireEvent.click(screen.getByRole('button', { name: 'Annuler' }))
    expect(p.commands.cancel).toHaveBeenCalledWith('standard')
    unmount()
    band({ kind: 'building', preparing: true, progress: 0 })
    expect(screen.getByText('Préparation des données du match…')).toBeInTheDocument()
    expect(screen.getByRole('progressbar')).not.toHaveAttribute('aria-valuenow')
  })

  it('échec réessayable : le texte du serveur et « Réessayer » ; définitif : le texte seul, aucun bouton', () => {
    const p = props({ kind: 'band', band: { kind: 'failed', retryable: true, message: 'La génération du rejeu 3D a échoué.' } })
    const { unmount } = render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Réessayer' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('standard')
    unmount()
    band({ kind: 'failed', retryable: false, message: 'Cette carte n’a pas de rejeu 3D pour l’instant.' })
    expect(screen.getByText('Cette carte n’a pas de rejeu 3D pour l’instant.')).toBeInTheDocument()
    expect(actionButtons()).toHaveLength(0)
  })

  it('place insuffisante : « Libérer l’espace » ; la vue n’est pas servie : un mot, aucun bouton', () => {
    const p = props({ kind: 'band', band: { kind: 'no_space', message: 'Il manque 3 Go sur le disque.' } })
    const { unmount } = render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Libérer l’espace' }))
    expect(p.commands.freeSpace).toHaveBeenCalled()
    unmount()
    band({ kind: 'unavailable' })
    expect(actionButtons()).toHaveLength(0)
  })

  it('ancien format : le mot, sans bouton (il se refait seul)', () => {
    band({ kind: 'outdated' })
    expect(screen.getByText(/date d’une version précédente/)).toBeInTheDocument()
    expect(actionButtons()).toHaveLength(0)
  })

  it('en anglais : les mots anglais', () => {
    render(<Replay3dStage {...props({ kind: 'band', band: { kind: 'absent' } }, { locale: 'en' })} />)
    expect(screen.getByRole('button', { name: 'Generate the 3D replay' })).toBeInTheDocument()
  })
})

describe('scène prête', () => {
  const scene: StageView = { kind: 'scene', quality: 'standard' }

  it('monte la scène dans l’hôte donné, avec la caméra et la vue de dessus', () => {
    const p = props(scene, { host, high: { kind: 'offer' } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByTestId('scene3d-mount')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'Caméra libre' }))
    expect(p.camera.setMode).toHaveBeenCalledWith('free')
    fireEvent.click(screen.getByRole('button', { name: 'Vue de dessus' }))
    expect(p.camera.toggleTop).toHaveBeenCalled()
  })

  it('« Passer en haute définition » demande la haute définition', () => {
    const p = props(scene, { host, high: { kind: 'offer' } })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Passer en haute définition' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('high')
  })

  it.each<[string, HighBar, string]>([
    ['en construction', { kind: 'building', preparing: false, progress: 0.5 }, 'Haute définition : 50 %'],
    ['en file', { kind: 'queued', position: 2 }, 'Haute définition en file : position 2.'],
  ])('haute définition %s : son état et « Annuler la haute définition »', (_n, high, text) => {
    const p = props(scene, { host, high })
    render(<Replay3dStage {...p} />)
    expect(screen.getByText(text)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Annuler la haute définition' }))
    expect(p.commands.cancel).toHaveBeenCalledWith('high')
  })

  it('haute définition active : le mot, aucun bouton de demande', () => {
    render(<Replay3dStage {...props(scene, { host, high: { kind: 'active' } })} />)
    expect(screen.getByText('Haute définition active.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /haute définition/i })).toBeNull()
  })

  it('échec définitif de la haute définition : le texte du serveur, aucun bouton', () => {
    render(<Replay3dStage {...props(scene, { host, high: { kind: 'failed', retryable: false, message: 'Impossible.' } })} />)
    expect(screen.getByText('Impossible.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Réessayer|haute définition/i })).toBeNull()
  })
})
