/**
 * Tests composant — Replay3DSection (onglet Jeux) : absente hors du bureau ; activer ouvre la question ;
 * « Pas maintenant » laisse l'interrupteur éteint ; désactiver enregistre l'état refusé ; dossier des fichiers
 * 3D et plafond enregistrés ; bloc pointillé à la place de la place occupée.
 */
import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { Replay3DSection } from './Replay3DSection'
import { useSaveFeedbackStore } from './saveFeedbackStore'

const JEU = 'C:/Jeux/Halo Infinite/deploy'

/** Le bouton de l'interrupteur : le seul bouton de la section sans nom accessible. */
function toggleButton() {
  return screen.getByRole('button', { name: '' })
}

describe('Replay3DSection', () => {
  beforeEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(desktopCapabilities()) })
    })
  })
  afterEach(() => {
    useSaveFeedbackStore.getState().clear()
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: null })
    })
  })

  it('n’existe pas hors de l’application de bureau', () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities() }))
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    expect(screen.queryByText('Désactivé')).not.toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('montre l’interrupteur éteint et le bloc pointillé des fichiers 3D, sans bouton inactif', async () => {
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText('Désactivé')).toBeInTheDocument()
    expect(screen.getByText('Aucun fichier 3D construit pour le moment.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Libérer/ })).not.toBeInTheDocument()
  })

  it('activer sans jeu enregistré ouvre la question, sans rien écrire', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Où est installé Halo Infinite ?')).toBeInTheDocument()
    expect(fake.patches).toEqual([])
  })

  it('« Pas maintenant » ferme la question et laisse l’interrupteur éteint', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    fireEvent.click(await screen.findByRole('button', { name: 'Pas maintenant' }))
    await waitFor(() => expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument())
    expect(fake.patches).toEqual([{ etat: 'refuse' }])
    expect(screen.getByText('Désactivé')).toBeInTheDocument()
  })

  it('choisir un jeu depuis la question active le rejeu 3D', async () => {
    const fake = serveReplay3D({ candidates: { steam: [JEU] } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    fireEvent.click(await screen.findByRole('button', { name: 'Steam' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Utiliser ce dossier' }))
    expect(await screen.findByText('Activé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'actif', deploy: JEU }])
    expect(await screen.findByText('Jeu trouvé')).toBeInTheDocument()
  })

  it('désactiver enregistre l’état refusé et garde le dossier du jeu', async () => {
    const fake = serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Activé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Désactivé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'refuse' }])
    expect(screen.getByText(JEU)).toBeInTheDocument()
  })

  it('réactiver avec un jeu encore trouvé n’ouvre pas la question', async () => {
    const fake = serveReplay3D({ state: { etat: 'refuse', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Activé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'actif' }])
    expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument()
  })

  it('signale un jeu enregistré qui a disparu', async () => {
    serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: false } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText(/Dossier introuvable/)).toBeInTheDocument()
  })

  it('enregistre le dossier des fichiers 3D', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('Dossier des fichiers 3D')
    fireEvent.change(champ, { target: { value: 'D:/fichiers3d' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Enregistrer' })[0]!)
    await waitFor(() => expect(fake.patches).toEqual([{ dossier: 'D:/fichiers3d' }]))
  })

  it('enregistre le plafond en octets, et refuse une saisie sous 1 Go', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('Place maximale pour les fichiers 3D')
    expect(champ).toHaveValue('20')
    const enregistrer = screen.getAllByRole('button', { name: 'Enregistrer' })[1]!
    fireEvent.change(champ, { target: { value: '0,5' } })
    expect(enregistrer).toBeDisabled()
    fireEvent.change(champ, { target: { value: '12' } })
    fireEvent.click(enregistrer)
    await waitFor(() => expect(fake.patches).toEqual([{ plafond_cache: 12 * 2 ** 30 }]))
  })

  it('signale un serveur sans lecteur 3D compilé', async () => {
    serveReplay3D({ state: { scene_compilee: false } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText(/lecteur 3D n'est pas inclus/)).toBeInTheDocument()
  })
})
