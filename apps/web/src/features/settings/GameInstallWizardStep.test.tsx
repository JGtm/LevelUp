/**
 * Tests composant — GameInstallWizardStep (assistant de premier lancement) : la question s'affiche tant qu'elle
 * n'a pas reçu de réponse, une ligne de rappel la remplace ensuite, et l'étape n'existe pas hors du bureau.
 */
import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { act, fireEvent, screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { GameInstallWizardStep } from './GameInstallWizardStep'

describe('GameInstallWizardStep', () => {
  beforeEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(desktopCapabilities()) })
    })
  })
  afterEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: null })
    })
  })

  it('pose la question sur une installation neuve', async () => {
    serveReplay3D()
    renderWithProviders(<GameInstallWizardStep />)
    expect(await screen.findByText('Où est installé Halo Infinite ?')).toBeInTheDocument()
  })

  it('« Pas maintenant » remplace la question par une ligne de rappel', async () => {
    serveReplay3D()
    renderWithProviders(<GameInstallWizardStep />)
    fireEvent.click(await screen.findByRole('button', { name: 'Pas maintenant' }))
    expect(await screen.findByRole('status')).toHaveTextContent('Rejeu 3D désactivé.')
    expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument()
  })

  it('rappelle un rejeu 3D déjà activé', async () => {
    serveReplay3D({ state: { etat: 'actif', deploy: 'C:/Halo/deploy', jeu_trouve: true } })
    renderWithProviders(<GameInstallWizardStep />)
    expect(await screen.findByRole('status')).toHaveTextContent('Rejeu 3D activé.')
  })

  it('n’existe pas hors de l’application de bureau', () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities() }))
    serveReplay3D()
    renderWithProviders(<GameInstallWizardStep />)
    expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })
})
