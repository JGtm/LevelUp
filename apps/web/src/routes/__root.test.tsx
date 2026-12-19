/**
 * Tests — RootLayout : garde anti-éjection sur bootstrap anonyme transitoire.
 *
 * Étape 2 du fix « boucle /login ». Vérifie que :
 *  - un refetch /bootstrap ANONYME alors que le store porte déjà un utilisateur
 *    authentifié n'éjecte PAS vers /login et préserve currentUsername ;
 *  - un montage frais (store vide) + bootstrap anonyme redirige bien vers /login
 *    (le chemin logout — reload plein sur '/' — reste intact).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, act, waitFor } from '@testing-library/react'
import { useAppShellStore } from '@/stores/appShellStore'
import { testCapabilities, accountsCapabilities } from '@/test/capabilities'
import { log } from '@/components/shell/_logger'
import type { BootstrapResponse } from '@/lib/api/types'
import { AUTH_RELOAD_STORAGE_KEY } from '@/components/shell/authRequiredGuard'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { NetworkFailure } from '@/lib/api/client'

const navigateMock = vi.fn()
// /bootstrap relu par le garde du 401 (authRequiredGuard) : piloté par test.
const apiGetMock = vi.fn()

vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (...args: unknown[]) => apiGetMock(...args) } }
})

// Données pilotées par test, lues par le mock useQuery.
let queryData: BootstrapResponse | undefined
// État de chargement piloté par test (écran d'attente du /bootstrap).
let queryLoading = false
let queryFailureReason: unknown = null
// Chemin courant du routeur, piloté par test.
let routerPathname = '/'

vi.mock('@tanstack/react-query', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-query')>()
  return {
    ...actual,
    useQuery: () => ({
      data: queryData,
      isLoading: queryLoading,
      isError: false,
      failureReason: queryFailureReason,
    }),
  }
})

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => navigateMock,
    useRouterState: () => routerPathname,
    Outlet: () => null,
    // Évite d'exiger un vrai contexte routeur au chargement du module.
    createRootRouteWithContext: () => () => ({ component: null }),
  }
})

// Stub AppShell : le rendu authentifié ne doit pas tirer tout le shell.
vi.mock('@/components/shell/AppShell', () => ({
  AppShell: () => <div data-testid="app-shell" />,
}))

// Import APRÈS les mocks (le module route lit createRootRouteWithContext au load).
const { RootLayout } = await import('./__root')

/** Payload /bootstrap anonyme (mode xbox, aucun utilisateur connecté). */
function anonBootstrap(): BootstrapResponse {
  return {
    current_username: null,
    capabilities: testCapabilities(accountsCapabilities('xbox')),
    current_player: null,
    available_players: [],
    hints_visible_default: true,
    setup_required: false,
    auth_state: 'missing',
    first_launch: false,
  } as unknown as BootstrapResponse
}

describe('RootLayout — garde anti-éjection transitoire', () => {
  beforeEach(() => {
    navigateMock.mockReset()
    log._resetForTests()
    // Réinitialise l'état pertinent du store à ses défauts anonymes.
    useAppShellStore.setState({
      currentUsername: null,
      isBootstrapped: false,
      capabilities: testCapabilities(accountsCapabilities('none')),
      firstLaunch: false,
      setupRequired: false,
    })
  })

  afterEach(() => {
    queryData = undefined
  })

  it('refetch anonyme + utilisateur authentifié → pas de /login, currentUsername préservé', () => {
    // Store déjà authentifié (bootstrap initial réussi + AppShell monté).
    useAppShellStore.setState({
      currentUsername: 'alice',
      isBootstrapped: true,
      capabilities: testCapabilities(accountsCapabilities('xbox')),
    })
    queryData = anonBootstrap()

    render(<RootLayout />)

    expect(navigateMock).not.toHaveBeenCalled()
    expect(useAppShellStore.getState().currentUsername).toBe('alice')
  })

  it('montage frais (store vide) + bootstrap anonyme → redirige vers /login', () => {
    queryData = anonBootstrap()

    render(<RootLayout />)

    expect(navigateMock).toHaveBeenCalledWith({ to: '/login' })
    expect(useAppShellStore.getState().currentUsername).toBeNull()
  })

  it("invité anonyme sur /join?invite=… → reste sur la page d'invitation", () => {
    const originalLocation = window.location
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { pathname: '/join', search: '?invite=CODE1234', href: 'http://localhost/join?invite=CODE1234', hash: '' },
    })
    queryData = anonBootstrap()

    try {
      render(<RootLayout />)
      expect(navigateMock).not.toHaveBeenCalled()
    } finally {
      Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    }
  })
})

/**
 * L9-9 : un utilisateur DÉJÀ connecté dont la reconnexion Xbox est refusée arrive sur
 * /login?oauth_error=<code>. La racine le renvoie à l'accueil (connecté sur une page
 * d'authentification) mais garde le motif du refus pour l'afficher dans le shell.
 */
describe("RootLayout — refus de reconnexion Xbox d'un utilisateur connecté", () => {
  let originalLocation: Location

  const connectedBootstrap = (): BootstrapResponse =>
    ({ ...anonBootstrap(), current_username: 'alice', auth_state: 'ready' }) as BootstrapResponse

  const visit = (pathname: string, search: string) => {
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { pathname, search, href: `http://localhost${pathname}${search}`, hash: '' },
    })
  }

  beforeEach(() => {
    navigateMock.mockReset()
    log._resetForTests()
    originalLocation = window.location
    useAppShellStore.setState({
      currentUsername: null,
      isBootstrapped: false,
      capabilities: testCapabilities(accountsCapabilities('none')),
      firstLaunch: false,
      setupRequired: false,
      oauthRefusal: null,
    })
  })

  afterEach(() => {
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    queryData = undefined
  })

  it("connecté sur /login?oauth_error=… → retour à l'accueil, motif conservé", () => {
    visit('/login', '?oauth_error=instance_locked')
    queryData = connectedBootstrap()

    render(<RootLayout />)

    expect(navigateMock).toHaveBeenCalledWith({ to: '/{-$lang}' })
    expect(useAppShellStore.getState().oauthRefusal).toBe('instance_locked')
  })

  it("connecté sur /login sans refus → retour à l'accueil, aucun motif", () => {
    visit('/login', '')
    queryData = connectedBootstrap()

    render(<RootLayout />)

    expect(navigateMock).toHaveBeenCalledWith({ to: '/{-$lang}' })
    expect(useAppShellStore.getState().oauthRefusal).toBeNull()
  })

  it("code de refus inconnu → motif conservé (message générique à l'écran)", () => {
    visit('/login', '?oauth_error=code_inconnu')
    queryData = connectedBootstrap()

    render(<RootLayout />)

    expect(useAppShellStore.getState().oauthRefusal).toBe('code_inconnu')
  })
})

/**
 * Fix A — listener `levelup:auth-required` : sortir du shell mort sur une vraie
 * expiration de session. Le client HTTP dispatche l'événement sur un 401
 * `auth_required` hors /bootstrap ; RootLayout recharge la page en plein SI le
 * store se croyait authentifié, et ne fait RIEN sinon (anti-boucle sur /login).
 */
describe('RootLayout — listener levelup:auth-required (Fix A)', () => {
  const assignMock = vi.fn()
  let originalLocation: Location

  beforeEach(() => {
    assignMock.mockReset()
    apiGetMock.mockReset()
    navigateMock.mockReset()
    window.sessionStorage.clear()
    // jsdom : window.location.assign lève « Not implemented ». On remplace
    // window.location par un stub minimal (assign espionné) le temps du test —
    // même pattern que le mock matchMedia du setup Vitest. queryData reste
    // undefined → l'effet bootstrap sort tôt et ne lit pas window.location.
    originalLocation = window.location
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { pathname: '/', href: 'http://localhost/', search: '', hash: '', assign: assignMock },
    })
    log._resetForTests()
    useAppShellStore.setState({
      currentUsername: null,
      isBootstrapped: false,
      capabilities: testCapabilities(accountsCapabilities('none')),
      firstLaunch: false,
      setupRequired: false,
    })
  })

  afterEach(() => {
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    queryData = undefined
  })

  it('store authentifié + 401 + /bootstrap anonyme → reload plein vers /', async () => {
    useAppShellStore.setState({ currentUsername: 'alice', isBootstrapped: true, capabilities: testCapabilities(accountsCapabilities('xbox')) })
    apiGetMock.mockResolvedValue(anonBootstrap())

    render(<RootLayout />)
    window.dispatchEvent(new CustomEvent('levelup:auth-required'))

    await waitFor(() => expect(assignMock).toHaveBeenCalledWith('/'))
    expect(apiGetMock).toHaveBeenCalledWith('/bootstrap')
  })

  it('401 d’une route secondaire + /bootstrap connecté → aucune éjection', async () => {
    useAppShellStore.setState({ currentUsername: 'alice', isBootstrapped: true, capabilities: testCapabilities(accountsCapabilities('xbox')) })
    apiGetMock.mockResolvedValue({ ...anonBootstrap(), current_username: 'alice' })

    render(<RootLayout />)
    window.dispatchEvent(new CustomEvent('levelup:auth-required'))

    await waitFor(() => expect(apiGetMock).toHaveBeenCalled())
    await act(async () => {})
    expect(assignMock).not.toHaveBeenCalled()
    expect(navigateMock).not.toHaveBeenCalled()
    expect(useAppShellStore.getState().currentUsername).toBe('alice')
  })

  it('plafond de rechargements atteint (survit au rechargement) → /login sans recharger', async () => {
    useAppShellStore.setState({ currentUsername: 'alice', isBootstrapped: true, capabilities: testCapabilities(accountsCapabilities('xbox')) })
    apiGetMock.mockResolvedValue(anonBootstrap())
    const now = Date.now()
    window.sessionStorage.setItem(AUTH_RELOAD_STORAGE_KEY, JSON.stringify([now - 2, now - 1]))

    render(<RootLayout />)
    window.dispatchEvent(new CustomEvent('levelup:auth-required'))

    await waitFor(() => expect(navigateMock).toHaveBeenCalledWith({ to: '/login' }))
    expect(assignMock).not.toHaveBeenCalled()
    expect(useAppShellStore.getState().currentUsername).toBeNull()
  })

  it('store anonyme + dispatch levelup:auth-required → aucun reload (anti-boucle)', () => {
    render(<RootLayout />)
    window.dispatchEvent(new CustomEvent('levelup:auth-required'))

    expect(assignMock).not.toHaveBeenCalled()
  })
})

/**
 * Mécanisme UNIQUE de titre d'onglet (I18, 2026-07-24) : l'effet `[pathname, locale]`
 * doit réagir à un changement de LOCALE seul (Paramètres → langue), sans navigation —
 * `useRouterState` est mocké constant sur '/' (cf. mock ci-dessus), donc tout changement
 * de `document.title` observé ici ne peut venir QUE de la locale.
 */
describe('RootLayout — titre d’onglet locale-aware (I18)', () => {
  beforeEach(() => {
    log._resetForTests()
    useAppShellStore.setState({
      currentUsername: null,
      isBootstrapped: false,
      capabilities: testCapabilities(accountsCapabilities('none')),
      firstLaunch: false,
      setupRequired: false,
      locale: 'fr',
    })
  })

  afterEach(() => {
    queryData = undefined
  })

  it('reflète la locale du store sans navigation (pathname inchangé)', () => {
    render(<RootLayout />)
    expect(document.title).toBe('LevelUp - Accueil')

    act(() => {
      useAppShellStore.setState({ locale: 'en' })
    })

    expect(document.title).toBe('LevelUp - Home')
  })
})

/**
 * Écran d'attente du /bootstrap : un serveur qui démarre (réseau, 502, 503
 * server_starting) affiche « Démarrage du serveur… » et l'étape annoncée, sans
 * compteur de tentatives ; sinon « Chargement LevelUp… ».
 */
describe('RootLayout — attente du serveur qui démarre', () => {
  beforeEach(() => {
    log._resetForTests()
    useAppShellStore.setState({ currentUsername: null, isBootstrapped: false, locale: 'fr' })
    queryLoading = true
  })

  afterEach(() => {
    queryLoading = false
    queryFailureReason = null
  })

  const serverStarting = (step: string) => ({
    code: 'server_starting',
    message: 'server starting',
    retryable: true,
    status: 503,
    details: { step },
  })

  it('premier chargement, aucun échec → « Chargement LevelUp… »', () => {
    const { container } = render(<RootLayout />)
    expect(container.textContent).toBe('Chargement LevelUp…')
  })

  it('503 server_starting → « Démarrage du serveur… » + étape, sans compteur', () => {
    queryFailureReason = serverStarting('databases')
    const { container } = render(<RootLayout />)
    expect(container.textContent).toContain('Démarrage du serveur…')
    expect(container.textContent).toContain('Ouverture des bases')
    expect(container.textContent).not.toMatch(/tentative|\d+\s*\/\s*\d+/)
  })

  it('erreur réseau (serveur pas encore à l’écoute) → « Démarrage du serveur… » sans étape', () => {
    queryFailureReason = new NetworkFailure('Failed to fetch')
    const { container } = render(<RootLayout />)
    expect(container.textContent).toBe('Démarrage du serveur…')
  })

  it('étape inconnue → message de démarrage seul', () => {
    queryFailureReason = serverStarting('etape_future')
    const { container } = render(<RootLayout />)
    expect(container.textContent).toBe('Démarrage du serveur…')
  })

  it('anglais → « Server starting… » + étape en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    queryFailureReason = serverStarting('migrations')
    const { container } = render(<RootLayout />)
    expect(container.textContent).toContain('Server starting…')
    expect(container.textContent).toContain('Updating databases')
  })

  it('autre erreur en cours de rejeu → « Chargement LevelUp… »', () => {
    queryFailureReason = { code: 'bootstrap_error', status: 500, retryable: true }
    const { container } = render(<RootLayout />)
    expect(container.textContent).toBe('Chargement LevelUp…')
  })
})

describe('RootLayout — assistant de premier lancement', () => {
  beforeEach(() => {
    navigateMock.mockReset()
    routerPathname = '/setup'
    queryData = undefined
    useAppShellStore.setState({
      currentUsername: null,
      isBootstrapped: true,
      capabilities: testCapabilities(accountsCapabilities('none')),
      firstLaunch: false,
      setupRequired: false,
      availablePlayers: [{ player_slug: 'gt' } as never],
    })
    useSetupFlowStore.getState().reset()
  })

  afterEach(() => {
    routerPathname = '/'
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({ availablePlayers: [] })
  })

  it('profil créé, « Personnalisation » ouverte : l’assistant reste seul à l’écran, sans le shell', () => {
    useSetupFlowStore.getState().setPersonalisationPending(true)
    const { queryByTestId } = render(<RootLayout />)
    expect(queryByTestId('app-shell')).toBeNull()
  })

  it('une fois « Personnalisation » quittée, le shell reprend', () => {
    const { queryByTestId } = render(<RootLayout />)
    expect(queryByTestId('app-shell')).not.toBeNull()
  })
})
