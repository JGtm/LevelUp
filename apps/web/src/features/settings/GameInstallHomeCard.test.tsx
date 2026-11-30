/**
 * Tests composant — GameInstallHomeCard : la carte d'accueil n'existe qu'au bureau et tant que la question
 * n'a pas reçu de réponse ; elle disparaît dès « Pas maintenant » ou le choix d'un jeu.
 */
import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'
import { server } from '@/test/setup'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { GameInstallHomeCard } from './GameInstallHomeCard'

const CARD = 'game-install-home-card'

describe('GameInstallHomeCard', () => {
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

  it('s’affiche tant que la question n’a pas reçu de réponse', async () => {
    serveReplay3D()
    renderWithProviders(<GameInstallHomeCard />)
    expect(await screen.findByTestId(CARD)).toBeInTheDocument()
    expect(screen.getByText('Où est installé Halo Infinite ?')).toBeInTheDocument()
  })

  it.each(['refuse', 'actif'] as const)('reste masquée quand l’état est « %s »', async (etat) => {
    serveReplay3D({ state: { etat } })
    renderWithProviders(<GameInstallHomeCard />)
    await waitFor(() => expect(screen.queryByTestId(CARD)).not.toBeInTheDocument())
  })

  it('« Pas maintenant » la retire', async () => {
    serveReplay3D()
    renderWithProviders(<GameInstallHomeCard />)
    fireEvent.click(await screen.findByRole('button', { name: 'Pas maintenant' }))
    await waitFor(() => expect(screen.queryByTestId(CARD)).not.toBeInTheDocument())
  })

  it('n’existe pas hors de l’application de bureau et ne lit rien', () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities() }))
    let reads = 0
    server.use(
      http.get('/api/v1/settings/replay-3d', () => {
        reads += 1
        return HttpResponse.json({})
      }),
    )
    renderWithProviders(<GameInstallHomeCard />)
    expect(screen.queryByTestId(CARD)).not.toBeInTheDocument()
    expect(reads).toBe(0)
  })
})
