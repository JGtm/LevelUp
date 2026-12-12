/**
 * Replay3dStage.test.tsx — la vue 3D à la place de la toile : un bandeau par état de préparation, avec ses mots et ses
 * boutons (jamais un bouton inactif ni de croix), la scène montée quand elle est prête, la caméra et le segment SD / HD.
 * La scène est simulée : `SceneMount` ne charge rien ici.
 */
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { SceneHost } from '@jgtm/infinite-theater-3d-scene'

import { REPLAY_TEXT } from '../i18n/i18n'
import type { BandView, HighBar, StageView } from './scene3dStageLogic'
import { Replay3dStage } from './Replay3dStage'
import type { Replay3dStageProps } from './useReplay3dLayer'

vi.mock('./SceneMount', () => ({
  SceneMount: ({ host, className }: { host: SceneHost; className?: string }) => <div data-testid="scene3d-mount" data-quality={host.quality} className={className} />,
}))

afterEach(cleanup)

function commands() {
  return { prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }
}

/** Les boutons d'action du bandeau. */
function actionButtons(): HTMLElement[] {
  return screen.queryAllByRole('button')
}

function props(view: StageView, over: Partial<Replay3dStageProps & { locale: 'fr' | 'en' }> = {}): Replay3dStageProps & { locale: 'fr' | 'en' } {
  return {
    view, matchId: 'match-a', host: null, high: null, commands: commands(),
    camera: { mode: 'fp', active: 'fp', setMode: vi.fn(), top: false, toggleTop: vi.fn() },
    quality: { chosen: 'high', choose: vi.fn(), standardReady: true },
    documentPending: false, loadFailed: false, onError: vi.fn(), onHandle: vi.fn(), locale: 'fr', ...over,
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
    // Le geste retire des cartes construites : il se confirme d'abord, rien ne part avant.
    expect(p.commands.freeSpace).not.toHaveBeenCalled()
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: "Libérer l'espace" }))
    expect(p.commands.freeSpace).toHaveBeenCalledTimes(1)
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

  it('document en route : la scène est montée, cachée sous le même chargement que le bandeau, sans barre d’outils', () => {
    render(<Replay3dStage {...props(scene, { host, documentPending: true })} />)
    expect(screen.getByTestId('scene3d-mount')).toHaveClass('opacity-0')
    expect(screen.getByText(REPLAY_TEXT.fr.scene3d.loading)).toBeInTheDocument()
    expect(screen.queryByRole('radiogroup')).toBeNull()
  })

  it('document arrivé : le chargement du bandeau disparaît', () => {
    render(<Replay3dStage {...props(scene, { host, documentPending: false })} />)
    expect(screen.queryByText(REPLAY_TEXT.fr.scene3d.loading)).toBeNull()
    expect(screen.getByTestId('scene3d-mount')).not.toHaveClass('opacity-0')
  })

  it('monte la scène dans l’hôte donné, avec la caméra et la vue de dessus', () => {
    const p = props(scene, { host, high: { kind: 'offer' } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByTestId('scene3d-mount')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'Caméra libre' }))
    expect(p.camera.setMode).toHaveBeenCalledWith('free')
    fireEvent.click(screen.getByRole('button', { name: 'Vue de dessus' }))
    expect(p.camera.toggleTop).toHaveBeenCalled()
  })

  it('la caméra : pictogramme et mot court affichés, nom complet en infobulle', () => {
    render(<Replay3dStage {...props(scene, { host, high: { kind: 'offer' } })} />)
    const third = screen.getByRole('radio', { name: 'Troisième personne' })
    expect(third).toHaveTextContent('3e')
    expect(third).toHaveAttribute('title', 'Troisième personne')
    const dessus = screen.getByRole('button', { name: 'Vue de dessus' })
    expect(dessus.textContent).toBe('')
    expect(dessus).toHaveAttribute('title', 'Vue de dessus')
  })

  it('rien de demandé : SD coché, un clic sur HD demande la haute définition', () => {
    const p = props(scene, { host, high: { kind: 'offer' } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByRole('radio', { name: 'Définition standard' })).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(screen.getByRole('radio', { name: 'Passer en haute définition' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('high')
    expect(p.quality.choose).toHaveBeenCalledWith('high')
  })

  it.each<[string, HighBar, string]>([
    ['en construction', { kind: 'building', preparing: false, progress: 0.5 }, 'Haute définition : 50 %. Cliquer pour annuler.'],
    ['en file', { kind: 'queued', position: 2 }, 'Haute définition en file : position 2. Cliquer pour annuler.'],
  ])('haute définition %s : l’état en infobulle, un clic sur HD annule', (_n, high, name) => {
    const p = props(scene, { host, high })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('radio', { name }))
    expect(p.commands.cancel).toHaveBeenCalledWith('high')
    expect(p.commands.prepare).not.toHaveBeenCalled()
  })

  it('en construction : le pourcentage s’écrit dans le segment', () => {
    render(<Replay3dStage {...props(scene, { host, high: { kind: 'building', preparing: false, progress: 0.42 } })} />)
    expect(screen.getByText('42 %')).toBeInTheDocument()
  })

  it('haute définition prête : HD coché ; SD reprend la main', () => {
    const p = props(scene, { host, high: { kind: 'active' } })
    render(<Replay3dStage {...p} />)
    expect(screen.getByRole('radio', { name: 'Haute définition' })).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(screen.getByRole('radio', { name: 'Définition standard' }))
    expect(p.quality.choose).toHaveBeenCalledWith('standard')
  })

  it('haute définition prête sans le standard : pas de SD', () => {
    render(<Replay3dStage {...props(scene, { host, high: { kind: 'active' }, quality: { chosen: 'high', choose: vi.fn(), standardReady: false } })} />)
    expect(screen.queryByRole('radio', { name: 'Définition standard' })).toBeNull()
  })

  it('échec réessayable : le message du serveur et « Cliquer pour réessayer », le clic réessaie', () => {
    const p = props(scene, { host, high: { kind: 'failed', retryable: true, message: 'Échec.' } })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('radio', { name: 'Échec. Cliquer pour réessayer.' }))
    expect(p.commands.prepare).toHaveBeenCalledWith('high')
  })

  it('échec définitif : le clic ouvre le détail, sans rien demander', () => {
    const p = props(scene, { host, high: { kind: 'failed', retryable: false, message: 'Impossible.' } })
    render(<Replay3dStage {...p} />)
    const hd = screen.getByRole('radio', { name: 'Impossible.' })
    expect(hd).toHaveAttribute('aria-expanded', 'false')
    fireEvent.click(hd)
    expect(hd).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('status')).toHaveTextContent('Impossible.')
    expect(p.commands.prepare).not.toHaveBeenCalled()
  })

  it('place insuffisante : le détail offre « Libérer l’espace »', () => {
    const p = props(scene, { host, high: { kind: 'no_space', message: 'Il manque 3 Go.' } })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('radio', { name: 'Il manque 3 Go.' }))
    fireEvent.click(screen.getByRole('button', { name: 'Libérer l’espace' }))
    expect(p.commands.freeSpace).not.toHaveBeenCalled()
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: "Libérer l'espace" }))
    expect(p.commands.freeSpace).toHaveBeenCalledTimes(1)
  })

  it('« Libérer l’espace » : annuler la question ne retire rien', () => {
    const p = props({ kind: 'band', band: { kind: 'no_space', message: 'Il manque 3 Go sur le disque.' } })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Libérer l’espace' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Annuler' }))
    expect(p.commands.freeSpace).not.toHaveBeenCalled()
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
  })

  it('« Libérer l’espace » qui ne rend pas la place : le texte du serveur reste affiché, en français comme en anglais', () => {
    const message = '2,0 Go libérés, mais la place reste insuffisante : il manque encore 7,0 Go sur le disque.'
    const p = props({ kind: 'band', band: { kind: 'no_space', message: 'Il manque 9 Go sur le disque.' } })
    p.commands.freeSpace = vi.fn((onResult?: (r: { message: string; satisfied: boolean }) => void) => onResult?.({ message, satisfied: false }))
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Libérer l’espace' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: "Libérer l'espace" }))
    expect(screen.getByTestId('replay3d-free-notice')).toHaveTextContent(message)
  })

  it('la question de « Libérer l’espace » est dans la langue de la page', () => {
    const p = props({ kind: 'band', band: { kind: 'no_space', message: 'x' } }, { locale: 'en' })
    render(<Replay3dStage {...p} />)
    fireEvent.click(screen.getByRole('button', { name: 'Free up space' }))
    expect(within(screen.getByRole('alertdialog')).getByText('Free up space?')).toBeInTheDocument()
  })
})
