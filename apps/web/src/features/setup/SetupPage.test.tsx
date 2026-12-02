/**
 * Tests composant — SetupPage (Slice 1).
 *
 * Smoke test : le composant monte et affiche l'étape initiale.
 * Les mutations API sont mockées via MSW (setup.ts).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { StrictMode } from 'react'
import { screen, waitFor, render, fireEvent, act } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { renderWithProviders, createTestQueryClient } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { accountsCapabilities, demoCapabilities, testCapabilities } from '@/test/capabilities'
import { SetupPage } from './SetupPage'

const navigateMock = vi.hoisted(() => vi.fn())

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => navigateMock,
    useParams: () => ({ playerSlug: 'test-player' }),
  }
})

describe('SetupPage', () => {
  const resetStores = () => {
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({
      currentPlayer: null,
      availablePlayers: [],
      setupRequired: false,
      setupState: 'no_halo_link',
      isBootstrapped: false,
      linkedHaloIdentity: null,
      activeSyncJobId: null,
      capabilities: null,
      currentUsername: null,
      isAdmin: false,
    })
  }

  beforeEach(() => {
    resetStores()
    navigateMock.mockClear()
  })

  afterEach(() => {
    resetStores()
  })

  it('monte sans erreur', () => {
    const { container } = renderWithProviders(<SetupPage />)
    expect(container).toBeTruthy()
  })

  it('affiche le spinner tant que le bootstrap n’est pas terminé', () => {
    renderWithProviders(<SetupPage />)
    expect(screen.getByText(/Vérification de la configuration/i)).toBeInTheDocument()
  })

  it('affiche l’étape de connexion Microsoft quand setupState=no_halo_link', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })

    renderWithProviders(<SetupPage />)
    await waitFor(() => {
      expect(screen.getByText(/Connexion Microsoft/i)).toBeInTheDocument()
    })
  })

  it('ne propose pas encore l’archive des films à l’étape de connexion', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })

    renderWithProviders(<SetupPage />)
    expect(await screen.findByText(/Connexion Microsoft/i)).toBeInTheDocument()
    expect(screen.queryByText(/Conserver les films/i)).not.toBeInTheDocument()
  })

  describe('étape du profil : archive des films', () => {
    const profilLie = {
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'halo_linked_no_profile' as const,
      linkedHaloIdentity: { gamertag: 'GT', xuid: '1' } as never,
    }

    it('propose l’archive des films à l’installateur, sous le choix des titres', async () => {
      useAppShellStore.setState(profilLie)

      renderWithProviders(<SetupPage />)
      expect(await screen.findByText(/Conserver les films/i)).toBeInTheDocument()
      expect(screen.getByLabelText("Dossier de l'archive")).toBeInTheDocument()
    })

    it('ne la propose pas à un invité d’une instance à comptes (réglages réservés à l’administrateur)', async () => {
      useAppShellStore.setState({
        ...profilLie,
        capabilities: testCapabilities(accountsCapabilities('xbox')),
        currentUsername: 'invite',
        isAdmin: false,
      })

      renderWithProviders(<SetupPage />)
      expect(await screen.findByRole('button', { name: 'Continuer' })).toBeInTheDocument()
      expect(screen.queryByText(/Conserver les films/i)).not.toBeInTheDocument()
    })

    it('la propose à l’administrateur d’une instance à comptes', async () => {
      useAppShellStore.setState({
        ...profilLie,
        capabilities: testCapabilities(accountsCapabilities('xbox')),
        currentUsername: 'admin',
        isAdmin: true,
      })

      renderWithProviders(<SetupPage />)
      expect(await screen.findByText(/Conserver les films/i)).toBeInTheDocument()
    })

    it('ne la propose pas quand les réglages sont figés (démo)', async () => {
      useAppShellStore.setState({ ...profilLie, capabilities: testCapabilities(demoCapabilities()) })

      renderWithProviders(<SetupPage />)
      expect(await screen.findByRole('button', { name: 'Continuer' })).toBeInTheDocument()
      expect(screen.queryByText(/Conserver les films/i)).not.toBeInTheDocument()
    })
  })

  it('affiche le sélecteur de langue dans l’en-tête, y compris pendant le chargement', async () => {
    renderWithProviders(<SetupPage />)
    expect(screen.getByRole('group', { name: 'Langue' })).toBeInTheDocument()

    act(() => {
      useAppShellStore.setState({ isBootstrapped: true, setupRequired: true, setupState: 'no_halo_link' })
    })
    expect(await screen.findByText(/Connexion Microsoft/i)).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Langue' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'EN' })).toBeEnabled()
  })

  it('affiche le code renvoyé par le Device Code Flow', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })

    renderWithProviders(<SetupPage />)
    await waitFor(() => {
      expect(screen.getByText(/ABCD-1234/i)).toBeInTheDocument()
    })
  })

  it('un seul démarrage du Device Code Flow au montage, même en StrictMode', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })
    let startCount = 0
    server.use(
      http.post('/api/v1/auth/device-flow/start', () => {
        startCount += 1
        return HttpResponse.json({ attempt_id: 'attempt-1', user_code: 'ABCD-1234', verification_uri: 'https://microsoft.com/link', expires_in: 900, poll_interval_sec: 5 })
      }),
    )

    // StrictMode à la racine (comme main.tsx) : l'effet de montage est rejoué.
    render(
      <StrictMode>
        <QueryClientProvider client={createTestQueryClient()}>
          <SetupPage />
        </QueryClientProvider>
      </StrictMode>,
    )

    await waitFor(() => {
      expect(screen.getByText(/ABCD-1234/i)).toBeInTheDocument()
    })
    expect(startCount).toBe(1)
  })

  it("affiche le message d'accès Halo quand le serveur signale halo_exchange_error", async () => {
    // Le code est celui qu'écrit le handler device-flow (handlers/auth.go) quand
    // l'échange en jetons Halo échoue après la saisie du code.
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })
    server.use(
      http.get('/api/v1/auth/device-flow/:attemptId', () =>
        HttpResponse.json({ attempt_id: 'attempt-1', status: 'failed', error_code: 'halo_exchange_error' }),
      ),
    )

    renderWithProviders(<SetupPage />)

    await waitFor(() => {
      expect(screen.getByText(/Halo a refusé l'accès à ce compte/i)).toBeInTheDocument()
    })
    expect(screen.queryByText(/Échec de l'authentification/i)).not.toBeInTheDocument()
  })

  // Garde-rail anti-régression du « spinner infini » (Lot A) : quand
  // POST /device-flow/start renvoie 500, l'UI doit basculer sur un message
  // d'erreur + bouton « Réessayer », jamais rester bloquée sur le spinner.
  it('affiche une erreur + bouton Réessayer quand le start échoue (500)', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })
    server.use(
      http.post('/api/v1/auth/device-flow/start', () =>
        HttpResponse.json(
          { code: 'device_flow_init_error', message: 'impossible de démarrer le Device Code Flow', retryable: false },
          { status: 500 },
        ),
      ),
    )

    renderWithProviders(<SetupPage />)

    await waitFor(() => {
      expect(screen.getByText(/Impossible de démarrer la connexion Microsoft/i)).toBeInTheDocument()
    })
    expect(screen.getByRole('button', { name: /Réessayer/i })).toBeInTheDocument()
    // Le spinner de démarrage ne doit plus être présent.
    expect(screen.queryByText(/Démarrage du Device Code Flow/i)).not.toBeInTheDocument()
  })

  it('affiche un message dédié quand le start est refusé en 429 (plafond de connexions en cours)', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'no_halo_link',
    })
    server.use(
      http.post('/api/v1/auth/device-flow/start', () =>
        HttpResponse.json(
          { code: 'too_many_device_flows', message: 'too many sign-in attempts in progress, try again shortly' },
          { status: 429 },
        ),
      ),
    )

    renderWithProviders(<SetupPage />)

    expect(await screen.findByText('Trop de connexions en cours. Réessaie dans une minute.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Réessayer/i })).toBeInTheDocument()
  })

  it('reste sur « Personnalisation » après la création du profil, même quand le bootstrap relu dit « prêt »', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'halo_linked_no_profile',
      linkedHaloIdentity: { gamertag: 'GT', xuid: '1' } as never,
      availableTitles: [{ slug: 'halo_infinite', name: 'Halo Infinite', status: 'active', is_default: true } as never],
    })
    renderWithProviders(<SetupPage />)

    // Écran du profil, puis écran de profondeur : le profil n'est créé qu'à la validation du second.
    fireEvent.click(await screen.findByRole('button', { name: 'Continuer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continuer' }))
    // Le bootstrap relu après la création : un profil existe, l'instance est prête.
    await waitFor(() => expect(useSetupFlowStore.getState().personalisationPending).toBe(true))
    act(() => {
      useAppShellStore.setState({ setupRequired: false, setupState: 'ready' })
    })

    expect(await screen.findByRole('heading', { name: 'Personnalisation' })).toBeInTheDocument()
    expect(navigateMock).not.toHaveBeenCalled()
  })

  it('ramène à l’écran du profil avec ses saisies quand on revient de la profondeur', async () => {
    useAppShellStore.setState({
      isBootstrapped: true,
      setupRequired: true,
      setupState: 'halo_linked_no_profile',
      availableTitles: [{ slug: 'halo_infinite', name: 'Halo Infinite', status: 'active', is_default: true } as never],
    })
    renderWithProviders(<SetupPage />)

    fireEvent.change(await screen.findByPlaceholderText(/Gamertag/i), { target: { value: 'MonGT' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))
    expect(await screen.findByRole('heading', { name: 'Profondeur de l’historique' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Retour' }))

    expect(await screen.findByPlaceholderText(/Gamertag/i)).toHaveValue('MonGT')
  })

  it('ne quitte pas l’assistant quand le bootstrap est relu pendant « Personnalisation »', async () => {
    useAppShellStore.setState({ isBootstrapped: true, setupRequired: false, setupState: 'ready' })
    useSetupFlowStore.getState().setPersonalisationPending(true)

    renderWithProviders(<SetupPage />)
    expect(await screen.findByRole('heading', { name: 'Personnalisation' })).toBeInTheDocument()

    // Une relecture du bootstrap (par exemple après le choix du partage du jeton) ne change rien.
    act(() => {
      useAppShellStore.setState({ setupRequired: false, setupState: 'ready', isBootstrapped: true })
    })
    expect(screen.getByRole('heading', { name: 'Personnalisation' })).toBeInTheDocument()
    expect(navigateMock).not.toHaveBeenCalled()
  })

  it('rend la main à l’accueil au clic sur « Ouvrir l’application »', async () => {
    useAppShellStore.setState({ isBootstrapped: true, setupRequired: false, setupState: 'ready' })
    useSetupFlowStore.getState().setPersonalisationPending(true)

    renderWithProviders(<SetupPage />)
    fireEvent.click(await screen.findByRole('button', { name: /Ouvrir l'application/ }))

    expect(navigateMock).toHaveBeenCalledWith({ to: '/{-$lang}' })
    expect(useSetupFlowStore.getState().personalisationPending).toBe(false)
  })
})
