/**
 * Tests composant — GameInstallQuestion : aucune recherche avant le clic, candidats vérifiés proposés, choix
 * d'un dossier (liste ou « Parcourir ») = jeu enregistré et rejeu 3D activé, « Pas maintenant » = état refusé,
 * refus du serveur affiché tel quel.
 */
import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { GameInstallQuestion } from './GameInstallQuestion'

const JEU = 'C:/Jeux/Steam/steamapps/common/Halo Infinite/deploy'

describe('GameInstallQuestion', () => {
  beforeEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(desktopCapabilities()) })
    })
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: null })
    })
  })

  it('pose la question sans rien chercher avant un clic', () => {
    const fake = serveReplay3D()
    renderWithProviders(<GameInstallQuestion />)
    expect(screen.getByText('Où est installé Halo Infinite ?')).toBeInTheDocument()
    for (const name of ['Steam', 'Xbox', 'Parcourir…', 'Pas maintenant']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    expect(fake.searches).toEqual([])
    expect(fake.patches).toEqual([])
  })

  it('Steam : cherche la boutique, propose les dossiers trouvés, en choisir un active le rejeu 3D', async () => {
    const fake = serveReplay3D({ candidates: { steam: [JEU] } })
    const onAnswered = vi.fn()
    renderWithProviders(<GameInstallQuestion onAnswered={onAnswered} />)

    fireEvent.click(screen.getByRole('button', { name: 'Steam' }))
    expect(await screen.findByText('Une installation trouvée :')).toBeInTheDocument()
    expect(fake.searches).toEqual(['steam'])

    fireEvent.click(screen.getByRole('button', { name: 'Utiliser ce dossier' }))
    await waitFor(() => expect(onAnswered).toHaveBeenCalled())
    expect(fake.patches).toEqual([{ etat: 'actif', deploy: JEU }])
  })

  it('Xbox sans installation trouvée : le dit et renvoie à « Parcourir », sans rien écrire', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<GameInstallQuestion />)
    fireEvent.click(screen.getByRole('button', { name: 'Xbox' }))
    expect(await screen.findByText(/Aucune installation trouvée pour Xbox/)).toBeInTheDocument()
    expect(fake.patches).toEqual([])
  })

  it('« Parcourir » : le dossier choisi est enregistré comme jeu et active le rejeu 3D', async () => {
    const fake = serveReplay3D()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke: vi.fn().mockResolvedValue('D:/Halo/deploy') })
    renderWithProviders(<GameInstallQuestion />)
    fireEvent.click(screen.getByRole('button', { name: 'Parcourir…' }))
    await waitFor(() => expect(fake.patches).toEqual([{ etat: 'actif', deploy: 'D:/Halo/deploy' }]))
  })

  it('« Pas maintenant » enregistre l’état refusé et prévient l’appelant', async () => {
    const fake = serveReplay3D()
    const onAnswered = vi.fn()
    renderWithProviders(<GameInstallQuestion onAnswered={onAnswered} />)
    fireEvent.click(screen.getByRole('button', { name: 'Pas maintenant' }))
    await waitFor(() => expect(onAnswered).toHaveBeenCalled())
    expect(fake.patches).toEqual([{ etat: 'refuse' }])
    expect(fake.searches).toEqual([])
  })

  it('affiche tel quel le refus du serveur pour un dossier qui n’est pas le jeu', async () => {
    serveReplay3D({
      candidates: { steam: [JEU] },
      refusal: {
        status: 400,
        code: 'replay_3d_deploy_invalid',
        message: 'Ce dossier n’est pas une installation de Halo Infinite.',
      },
    })
    const onAnswered = vi.fn()
    renderWithProviders(<GameInstallQuestion onAnswered={onAnswered} />)
    fireEvent.click(screen.getByRole('button', { name: 'Steam' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Utiliser ce dossier' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Ce dossier n’est pas une installation de Halo Infinite.',
    )
    expect(onAnswered).not.toHaveBeenCalled()
  })

  it('parle anglais en anglais', () => {
    serveReplay3D()
    act(() => useAppShellStore.setState({ locale: 'en' }))
    renderWithProviders(<GameInstallQuestion />)
    expect(screen.getByText('Where is Halo Infinite installed?')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Not now' })).toBeInTheDocument()
  })
})
