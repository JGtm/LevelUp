/**
 * Tests StepPersonalisation — l'écran « Personnalisation » : synchronisation en haut, bloc
 * « Affichage » appliqué tout de suite, partage du jeton sur le site, sortie par « Ouvrir l'application ».
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { api } from '@/lib/api/client'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { StepPersonalisation } from './StepPersonalisation'

const navigateMock = vi.hoisted(() => vi.fn())

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => navigateMock,
    Link: ({ children, to }: { children: React.ReactNode; to: string }) => <a href={to}>{children}</a>,
  }
})

const player = { player_slug: 'gt', gamertag: 'GT' } as never

function serveRunningSync() {
  server.use(
    http.get('/api/v1/players/gt/sync/status', () =>
      HttpResponse.json({ player_slug: 'gt', syncing: true, cooldown_retry_after_s: 0 }),
    ),
  )
}

describe('StepPersonalisation', () => {
  beforeEach(() => {
    navigateMock.mockClear()
    useSettingsDraftStore.setState((s) => ({
      ...s,
      localUiPrefs: {
        ...s.localUiPrefs,
        theme: 'dark',
        colorPalette: 'default',
        allyTeamColor: null,
        enemyTeamColor: null,
      },
    }))
    useAppShellStore.setState({
      locale: 'fr',
      currentPlayer: player,
      poolSharing: 'unavailable',
      capabilities: testCapabilities(),
    })
    useSetupFlowStore.getState().reset()
    serveRunningSync()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    useAppShellStore.setState({ currentPlayer: null, poolSharing: 'unavailable', capabilities: null })
    useSetupFlowStore.getState().reset()
  })

  it('annonce l’écran, dit que les choix sont appliqués tout de suite et montre la synchronisation', async () => {
    renderWithProviders(<StepPersonalisation />)
    expect(screen.getByRole('heading', { name: 'Personnalisation' })).toBeInTheDocument()
    expect(screen.getByText(/Choix appliqués tout de suite/)).toBeInTheDocument()
    expect(await screen.findByText('Synchronisation en cours')).toBeInTheDocument()
  })

  it('applique le thème tout de suite', () => {
    renderWithProviders(<StepPersonalisation />)
    fireEvent.click(screen.getByRole('button', { name: 'Clair' }))
    expect(useSettingsDraftStore.getState().localUiPrefs.theme).toBe('light')
    expect(screen.getByRole('button', { name: 'Clair' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Sombre' })).toHaveAttribute('aria-pressed', 'false')
  })

  it('applique la palette choisie parmi les quatre', () => {
    renderWithProviders(<StepPersonalisation />)
    const palettes = screen.getAllByRole('radio')
    expect(palettes).toHaveLength(4)
    fireEvent.click(palettes.find((r) => (r as HTMLInputElement).value === 'cividis')!)
    expect(useSettingsDraftStore.getState().localUiPrefs.colorPalette).toBe('cividis')
  })

  it('applique la couleur des alliés, puis celle des ennemis, et montre l’aperçu', () => {
    renderWithProviders(<StepPersonalisation />)
    const display = screen.getByRole('region', { name: 'Affichage' })
    expect(within(display).getByRole('img', { name: /Aperçu des couleurs d'équipe/ })).toBeInTheDocument()

    const allyPicker = within(display).getByText('Couleur alliés').parentElement!.parentElement!
    const allyChoices = within(allyPicker).getAllByRole('button')
    fireEvent.click(allyChoices[1]!)
    expect(useSettingsDraftStore.getState().localUiPrefs.allyTeamColor).not.toBeNull()

    const enemyPicker = within(display).getByText('Couleur ennemis').parentElement!.parentElement!
    fireEvent.click(within(enemyPicker).getAllByRole('button')[1]!)
    expect(useSettingsDraftStore.getState().localUiPrefs.enemyTeamColor).not.toBeNull()
  })

  it('ne pose pas la question du jeton sur le bureau (mise en commun non proposée)', () => {
    useAppShellStore.setState({ capabilities: testCapabilities(desktopCapabilities()), poolSharing: 'unavailable' })
    renderWithProviders(<StepPersonalisation />)
    expect(screen.queryByText('Mise en commun des jetons')).not.toBeInTheDocument()
  })

  it('pose la question du jeton sur le site, sans présélection, et l’état se lit en ligne', async () => {
    useAppShellStore.setState({ poolSharing: 'undecided' })
    const put = vi.spyOn(api, 'put').mockResolvedValue({ pool_sharing: 'granted' })
    renderWithProviders(<StepPersonalisation />)

    const accept = screen.getByRole('button', { name: /Mettre mon jeton à disposition/i })
    expect(accept).not.toHaveAttribute('aria-pressed')
    expect(screen.getByRole('button', { name: /Garder mon jeton pour moi/i })).not.toHaveAttribute('aria-pressed')

    fireEvent.click(accept)
    await waitFor(() => expect(put).toHaveBeenCalledWith('/me/pool-sharing', { granted: true }))
    expect(await screen.findByText(/Ton jeton sert à synchroniser les parties des autres joueurs/i)).toBeInTheDocument()
  })

  it('sort de l’assistant au clic sur « Ouvrir l’application » : le drapeau tombe, l’accueil s’ouvre', () => {
    useSetupFlowStore.getState().setPersonalisationPending(true)
    renderWithProviders(<StepPersonalisation />)

    fireEvent.click(screen.getByRole('button', { name: /Ouvrir l'application/ }))

    expect(useSetupFlowStore.getState().personalisationPending).toBe(false)
    expect(navigateMock).toHaveBeenCalledWith({ to: '/{-$lang}' })
  })

  it('reste actif tout de suite, la synchronisation continuant après l’ouverture', () => {
    renderWithProviders(<StepPersonalisation />)
    expect(screen.getByRole('button', { name: /Ouvrir l'application/ })).toBeEnabled()
  })
})
