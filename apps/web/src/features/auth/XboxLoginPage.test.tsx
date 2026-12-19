/**
 * Tests composant — XboxLoginPage.
 *
 * Smoke + flow Device Code (MSW mocke /auth/device-flow/start et /:attemptId).
 * Couvre aussi le toggle "Connexion admin (mot de passe)".
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { StrictMode, type ComponentPropsWithoutRef } from 'react'
import { screen, waitFor, fireEvent, render } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { renderWithProviders, createTestQueryClient } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { testCapabilities, accountsCapabilities } from '@/test/capabilities'
import { queryKeys } from '@/lib/query/keys'
import type { BootstrapResponse } from '@/lib/api/types'
import { XboxLoginPage } from './XboxLoginPage'

// Spy navigate STABLE (vi.hoisted → référençable dans la factory vi.mock) pour
// asserter la destination post-login (A3).
const { mockNavigate } = vi.hoisted(() => ({ mockNavigate: vi.fn() }))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => mockNavigate,
    // Le pied de page minimal de l'écran de connexion renvoie vers /privacy :
    // sans routeur monté, le vrai `Link` lève. On le réduit à une ancre.
    Link: ({ children, to, ...props }: ComponentPropsWithoutRef<'a'> & { to: string }) => (
      <a href={to} {...props}>
        {children}
      </a>
    ),
  }
})

describe('XboxLoginPage', () => {
  const resetStores = () => {
    useAppShellStore.setState({
      capabilities: testCapabilities(accountsCapabilities('xbox')),
      currentUsername: null,
      firstLaunch: false,
      isBootstrapped: true,
      oauthCodeFlowEnabled: false, // device-code panel (XboxFlowPanel) → onAuthorized testable
    })
    mockNavigate.mockClear()
  }

  beforeEach(resetStores)
  afterEach(resetStores)

  it('monte sans erreur', () => {
    const { container } = renderWithProviders(<XboxLoginPage />)
    expect(container).toBeTruthy()
  })

  it('affiche le user_code retourné par le Device Code Flow', async () => {
    renderWithProviders(<XboxLoginPage />)
    await waitFor(() => {
      expect(screen.getByText(/ABCD-1234/i)).toBeInTheDocument()
    })
  })

  it('copie le user_code via le bouton icône', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    renderWithProviders(<XboxLoginPage />)
    const button = await screen.findByRole('button', { name: /copier le code|copy code/i })
    expect(button).not.toHaveTextContent(/\S/)
    fireEvent.click(button)
    await waitFor(() => {
      expect(writeText).toHaveBeenCalledWith('ABCD-1234')
      expect(screen.getByRole('button', { name: /code copié|code copied/i })).toBeInTheDocument()
    })
  })

  it('affiche le lien microsoft.com/link', async () => {
    renderWithProviders(<XboxLoginPage />)
    await waitFor(() => {
      const links = screen.getAllByRole('link')
      const msLink = links.find((a) => a.getAttribute('href')?.includes('microsoft.com/link'))
      expect(msLink).toBeDefined()
    })
  })

  it('affiche le disclaimer anti-phishing', async () => {
    renderWithProviders(<XboxLoginPage />)
    await waitFor(() => {
      // Texte du disclaimer
      expect(screen.getByText(/ne saisis ce code que si tu/i)).toBeInTheDocument()
    })
  })

  it('toggle "Connexion admin" affiche le form password', async () => {
    renderWithProviders(<XboxLoginPage />)

    // Le bouton "Connexion admin" est visible après le rendu du panel Xbox.
    await waitFor(() => {
      expect(screen.getByText(/Connexion admin/i)).toBeInTheDocument()
    })

    fireEvent.click(screen.getByText(/Connexion admin/i))

    // Le panel admin password apparaît avec son avertissement.
    await waitFor(() => {
      expect(screen.getByText(/connexion admin uniquement/i)).toBeInTheDocument()
    })
    // Champs de form présents.
    expect(screen.getByLabelText(/Identifiant/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/Mot de passe/i)).toBeInTheDocument()
  })

  it('connexion admin refusée en 429 : message clair, pas le texte brut du serveur', async () => {
    server.use(
      http.post('/api/v1/auth/login', () =>
        new HttpResponse('<html><body><h1>429 Too Many Requests</h1></body></html>', {
          status: 429,
          headers: { 'Content-Type': 'text/html' },
        }),
      ),
    )
    renderWithProviders(<XboxLoginPage />)
    fireEvent.click(await screen.findByText(/Connexion admin/i))
    fireEvent.change(await screen.findByLabelText(/Identifiant/i), { target: { value: 'admin' } })
    fireEvent.change(screen.getByLabelText(/Mot de passe/i), { target: { value: 'mauvais-mot-de-passe' } })
    fireEvent.click(screen.getByRole('button', { name: /Se connecter/i }))
    expect(
      await screen.findByText('Trop de tentatives de connexion. Réessayez dans 15 minutes.'),
    ).toBeInTheDocument()
    expect(screen.queryByText(/Erreur HTTP 429/)).not.toBeInTheDocument()
  })

  it('affiche une erreur + bouton Réessayer quand le start échoue (500)', async () => {
    // Garde-rail anti-régression (Lot A) : un start en 500 ne doit jamais
    // laisser le spinner « préparation » tourner indéfiniment.
    server.use(
      http.post('/api/v1/auth/device-flow/start', () =>
        HttpResponse.json(
          { code: 'device_flow_init_error', message: 'impossible de démarrer le Device Code Flow', retryable: false },
          { status: 500 },
        ),
      ),
    )

    renderWithProviders(<XboxLoginPage />)

    await waitFor(() => {
      expect(screen.getByRole('button', { name: /Réessayer/i })).toBeInTheDocument()
    })
    // Pas de code affiché : le flow n'a pas démarré.
    expect(screen.queryByText(/ABCD-1234/i)).not.toBeInTheDocument()
  })

  it('démarrage refusé en 429 (plafond de connexions en cours) : message clair FR, pas le texte du serveur', async () => {
    server.use(
      http.post('/api/v1/auth/device-flow/start', () =>
        HttpResponse.json(
          { code: 'too_many_device_flows', message: 'too many sign-in attempts in progress, try again shortly' },
          { status: 429, headers: { 'Retry-After': '60' } },
        ),
      ),
    )
    renderWithProviders(<XboxLoginPage />)
    expect(
      await screen.findByText('Trop de connexions en cours. Réessaie dans une minute.'),
    ).toBeInTheDocument()
    expect(screen.queryByText(/too many sign-in attempts/)).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Réessayer/i })).toBeInTheDocument()
  })

  it('démarrage refusé en 429 : message en anglais quand la langue est EN', async () => {
    useAppShellStore.setState({ locale: 'en' })
    try {
      server.use(
        http.post('/api/v1/auth/device-flow/start', () =>
          HttpResponse.json(
            { code: 'too_many_device_flows', message: 'too many sign-in attempts in progress, try again shortly' },
            { status: 429 },
          ),
        ),
      )
      renderWithProviders(<XboxLoginPage />)
      expect(
        await screen.findByText('Too many sign-ins in progress. Try again in a minute.'),
      ).toBeInTheDocument()
    } finally {
      useAppShellStore.setState({ locale: 'fr' })
    }
  })

  it('un seul démarrage du flow au montage, même en StrictMode', async () => {
    // En StrictMode à la racine (comme main.tsx, dev) l'effet de montage s'exécute
    // deux fois : sans garde, deux tentatives étaient ouvertes côté serveur pour une
    // seule connexion. StrictMode doit envelopper la racine : imbriqué sous le
    // wrapper de test, React ne rejoue pas les effets de montage.
    let startCount = 0
    server.use(
      http.post('/api/v1/auth/device-flow/start', () => {
        startCount += 1
        return HttpResponse.json({ attempt_id: 'attempt-1', user_code: 'ABCD-1234', verification_uri: 'https://microsoft.com/link', expires_in: 900, poll_interval_sec: 5 })
      }),
    )

    render(
      <StrictMode>
        <QueryClientProvider client={createTestQueryClient()}>
          <XboxLoginPage />
        </QueryClientProvider>
      </StrictMode>,
    )

    await waitFor(() => {
      expect(screen.getByText(/ABCD-1234/i)).toBeInTheDocument()
    })
    expect(startCount).toBe(1)
  })

  it('ne réutilise pas une tentative après avoir quitté puis rouvert la page', async () => {
    let startCount = 0
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    server.use(
      http.post('/api/v1/auth/device-flow/start', () => {
        startCount += 1
        return HttpResponse.json({
          attempt_id: `attempt-${startCount}`,
          user_code: `CODE-${startCount}`,
          verification_uri: 'https://microsoft.com/link',
          expires_in: 900,
          poll_interval_sec: 5,
        })
      }),
      http.get('/api/v1/auth/device-flow/:attemptId', ({ params }) =>
        HttpResponse.json({ attempt_id: params.attemptId, status: 'pending', gamertag: null, xuid: null, error: null }),
      ),
    )

    const mountLoginPage = () => render(
      <QueryClientProvider client={queryClient}>
        <XboxLoginPage />
      </QueryClientProvider>,
    )

    const firstVisit = mountLoginPage()
    expect(await screen.findByText('CODE-1')).toBeInTheDocument()
    firstVisit.unmount()
    await waitFor(() => {
      expect(queryClient.getQueryData(queryKeys.deviceFlowStart)).toBeUndefined()
    })

    const secondVisit = mountLoginPage()
    expect(await screen.findByText('CODE-2')).toBeInTheDocument()
    expect(startCount).toBe(2)
    secondVisit.unmount()
    queryClient.clear()
  })

  it('relance automatiquement le flow sur attempt_not_found (récupération gracieuse)', async () => {
    // 1er start → attempt-1 (que le polling déclarera introuvable) ;
    // 2e start (relance auto) → attempt-2 avec un nouveau code.
    let startCount = 0
    server.use(
      http.post('/api/v1/auth/device-flow/start', () => {
        startCount += 1
        return startCount === 1
          ? HttpResponse.json({ attempt_id: 'attempt-1', user_code: 'ABCD-1234', verification_uri: 'https://microsoft.com/link', expires_in: 900, poll_interval_sec: 5 })
          : HttpResponse.json({ attempt_id: 'attempt-2', user_code: 'WXYZ-9999', verification_uri: 'https://microsoft.com/link', expires_in: 900, poll_interval_sec: 5 })
      }),
      http.get('/api/v1/auth/device-flow/:attemptId', ({ params }) => {
        if (params.attemptId === 'attempt-1') {
          return HttpResponse.json({ code: 'attempt_not_found', message: 'tentative introuvable', retryable: false }, { status: 404 })
        }
        return HttpResponse.json({ attempt_id: 'attempt-2', status: 'pending', gamertag: null, xuid: null, error: null })
      }),
    )

    renderWithProviders(<XboxLoginPage />)

    // Le flow doit avoir été relancé et afficher le code de la NOUVELLE tentative.
    await waitFor(() => {
      expect(screen.getByText(/WXYZ-9999/i)).toBeInTheDocument()
    })
    expect(startCount).toBeGreaterThanOrEqual(2)
  })

  it('une fois autorisé : ni nouveau start ni nouveau sondage quand l\'ancienne tentative répond 404', async () => {
    // Le serveur fait tourner la session au succès : l'ancien sondage (cookie périmé) reçoit
    // alors 404 attempt_not_found. Sans garde, l'effet de récupération relançait `start`
    // (jusqu'à 3 fois), ce qui consommait le plafond de tentatives simultanées par IP.
    let startCount = 0
    let pollCount = 0
    server.use(
      http.post('/api/v1/auth/device-flow/start', () => {
        startCount += 1
        return HttpResponse.json({ attempt_id: `attempt-${startCount}`, user_code: 'ABCD-1234', verification_uri: 'https://microsoft.com/link', expires_in: 900, poll_interval_sec: 5 })
      }),
      http.get('/api/v1/auth/device-flow/:attemptId', () => {
        pollCount += 1
        if (pollCount === 1) {
          return HttpResponse.json({ attempt_id: 'attempt-1', status: 'authorized', gamertag: 'TestPlayer', xuid: '0000000000000001', error: null })
        }
        return HttpResponse.json({ code: 'attempt_not_found', message: 'tentative introuvable', retryable: false }, { status: 404 })
      }),
    )

    renderWithProviders(<XboxLoginPage />)
    await waitFor(() => {
      expect(mockNavigate).toHaveBeenCalledWith({ to: '/' })
    })

    // Laisse passer un intervalle de sondage complet (5 s) : un second sondage, s'il
    // existait, aurait reçu le 404 et relancé le flow.
    await new Promise((resolve) => setTimeout(resolve, 5_600))

    expect(pollCount).toBe(1)
    expect(startCount).toBe(1)
  }, 15_000)

  it('compte inconnu refusé par le verrou d\'instance : message clair, aucune redirection', async () => {
    server.use(
      http.get('/api/v1/auth/device-flow/:attemptId', () =>
        HttpResponse.json({ attempt_id: 'att-1', status: 'failed', error_code: 'instance_locked' }),
      ),
    )
    renderWithProviders(<XboxLoginPage />)
    expect(
      await screen.findByText('Cette instance est fermée aux nouvelles inscriptions.', {}, { timeout: 8000 }),
    ).toBeInTheDocument()
    expect(mockNavigate).not.toHaveBeenCalled()
  })

  it("invitation périmée refusée par le verrou d'instance : message de l'invitation", async () => {
    server.use(
      http.get('/api/v1/auth/device-flow/:attemptId', () =>
        HttpResponse.json({ attempt_id: 'att-1', status: 'failed', error_code: 'invite_invalid' }),
      ),
    )
    renderWithProviders(<XboxLoginPage />)
    expect(
      await screen.findByText(
        "Cette invitation n'est plus valable. Demande un nouveau lien à la personne qui t'a invité.",
        {},
        { timeout: 8000 },
      ),
    ).toBeInTheDocument()
    expect(mockNavigate).not.toHaveBeenCalled()
  })

  // L9-3 : le serveur ne renvoie plus `error_detail` ; l'écran traduit le code (FR + EN) et
  // n'affiche jamais un texte venu du serveur.
  describe('échec du device-flow : message traduit par le code', () => {
    const failWith = (body: Record<string, unknown>) =>
      server.use(
        http.get('/api/v1/auth/device-flow/:attemptId', () =>
          HttpResponse.json({ attempt_id: 'att-1', ...body }),
        ),
      )

    it('halo_exchange_error : message FR, error_detail ignoré', async () => {
      failWith({ status: 'failed', error_code: 'halo_exchange_error', error_detail: 'jeton=abc123' })
      renderWithProviders(<XboxLoginPage />)
      expect(
        await screen.findByText(
          "Halo a refusé l'accès à ce compte. Vérifiez le compte choisi et son profil Xbox.",
          {},
          { timeout: 8000 },
        ),
      ).toBeInTheDocument()
      expect(screen.queryByText(/abc123/)).not.toBeInTheDocument()
    })

    it('code inconnu : message générique FR', async () => {
      failWith({ status: 'failed', error_code: 'code_inconnu', error_detail: 'jeton=abc123' })
      renderWithProviders(<XboxLoginPage />)
      expect(await screen.findByText("Échec de l'authentification.", {}, { timeout: 8000 })).toBeInTheDocument()
      expect(screen.queryByText(/abc123/)).not.toBeInTheDocument()
    })

    it('code expiré : message FR', async () => {
      failWith({ status: 'expired' })
      renderWithProviders(<XboxLoginPage />)
      expect(await screen.findByText('Le code a expiré.', {}, { timeout: 8000 })).toBeInTheDocument()
    })

    it('messages en anglais quand la langue est EN', async () => {
      useAppShellStore.setState({ locale: 'en' })
      try {
        failWith({ status: 'failed', error_code: 'code_inconnu' })
        const { unmount } = renderWithProviders(<XboxLoginPage />)
        expect(await screen.findByText('Authentication failed.', {}, { timeout: 8000 })).toBeInTheDocument()
        unmount()
        failWith({ status: 'expired' })
        renderWithProviders(<XboxLoginPage />)
        expect(await screen.findByText('The code expired.', {}, { timeout: 8000 })).toBeInTheDocument()
      } finally {
        useAppShellStore.setState({ locale: 'fr' })
      }
    })
  })

  it('toggle "Retour à la connexion Xbox" depuis le panel admin', async () => {
    renderWithProviders(<XboxLoginPage />)
    await waitFor(() => {
      expect(screen.getByText(/Connexion admin/i)).toBeInTheDocument()
    })

    fireEvent.click(screen.getByText(/Connexion admin/i))
    await waitFor(() => {
      expect(screen.getByText(/Retour à la connexion Xbox/i)).toBeInTheDocument()
    })

    fireEvent.click(screen.getByText(/Retour à la connexion Xbox/i))
    await waitFor(() => {
      // De retour : le user_code est de nouveau visible.
      expect(screen.getByText(/ABCD-1234/i)).toBeInTheDocument()
    })
  })

  // A3 (revue 2026-07) — après un device-flow abouti, un joueur DÉJÀ établi doit
  // atterrir sur le DASHBOARD, jamais sur l'onboarding, même si le cache bootstrap
  // ANONYME (préchargé avant le login) est encore frais. fetchQuery({staleTime:0})
  // force la lecture réseau autoritative. Sans staleTime:0, fetchQuery renverrait le
  // bootstrap anonyme caché (défaut global 5 min) → onboarding forcé (régression).
  it('post-login: joueur établi → dashboard malgré un cache bootstrap anonyme frais', async () => {
    // Device-flow abouti immédiatement (status authorized).
    server.use(
      http.get('/api/v1/auth/device-flow/:attemptId', () =>
        HttpResponse.json({
          attempt_id: 'attempt-1',
          status: 'authorized',
          gamertag: 'TestPlayer',
          xuid: '0000000000000001',
          error: null,
        }),
      ),
    )

    // Client avec le staleTime de PROD (5 min) — le client de test par défaut a
    // staleTime 0 et ne reproduirait pas le bug.
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false, gcTime: 0, staleTime: 5 * 60 * 1000 } },
    })
    // Cache bootstrap ANONYME préchargé (avant le login), frais (<5 min) : setup non
    // 'ready' + aucun current_player → isEstablishedPlayer=false → onboarding SI servi.
    qc.setQueryData(queryKeys.bootstrap, {
      setup_required: false,
      setup_state: 'auth_only',
      current_player: null,
      capabilities: testCapabilities(accountsCapabilities('xbox')),
    } as unknown as BootstrapResponse)

    render(
      <QueryClientProvider client={qc}>
        <XboxLoginPage />
      </QueryClientProvider>,
    )

    // Le /bootstrap réseau (fixture MSW) renvoie un joueur établi → destination '/'.
    await waitFor(() => {
      expect(mockNavigate).toHaveBeenCalledWith({ to: '/' })
    })
    expect(mockNavigate).not.toHaveBeenCalledWith({ to: '/onboarding/openspartan' })
  })
})
