/**
 * MediaSection — l'en-tête de la page Médias et l'onglet choisi : « Galerie » (la page d'avant) et « Temps
 * forts » (capacité `highlights`), distingués par le paramètre de recherche `onglet` d'une même route.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen, waitFor } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from '@tanstack/react-router'

vi.mock('./MediaPage', () => ({ MediaPage: () => <div data-testid="galerie">galerie</div> }))
vi.mock('./highlights/HighlightsTab', () => ({
  HighlightsTab: ({ playerSlug }: { playerSlug: string }) => <div data-testid="temps-forts">temps forts de {playerSlug}</div>,
}))

import { job, queue } from '@/features/_shared/clips/clips.testutil'
import { useAppShellStore } from '@/stores/appShellStore'
import { createTestQueryClient } from '@/test/render-utils'

const getQueue = vi.hoisted(() => vi.fn())
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (...a: unknown[]) => getQueue(...a) } }
})

import { MEDIA_TAB_HIGHLIGHTS, MediaSection } from './MediaSection'
import { Route as MediaRoute } from '@/routes/{-$lang}/t/$titleSlug/players/$playerSlug/media'

const MEDIA = '/{-$lang}/t/$titleSlug/players/$playerSlug/media'

function setCapabilities(capabilities: string[], locale: 'fr' | 'en' = 'fr') {
  useAppShellStore.setState({
    locale,
    currentTitleSlug: 'un_titre',
    availableTitles: [
      { slug: 'un_titre', name: 'T', status: 'active', capabilities, is_default: false, effective_hp_to_kill: 225 },
    ] as unknown as ReturnType<typeof useAppShellStore.getState>['availableTitles'],
  })
}

async function monter(url: string, tab?: typeof MEDIA_TAB_HIGHLIGHTS) {
  const root = createRootRoute()
  const media = createRoute({ getParentRoute: () => root, path: MEDIA, component: () => <MediaSection tab={tab} /> })
  const router = createRouter({ routeTree: root.addChildren([media]), history: createMemoryHistory({ initialEntries: [url] }) })
  await router.load()
  const view = render(
    <QueryClientProvider client={createTestQueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  await screen.findByRole('heading', { level: 1 })
  return view
}

function actifs(): string[] {
  return screen
    .queryAllByRole('link')
    .filter((a) => a.getAttribute('aria-current') === 'page')
    .map((a) => a.textContent ?? '')
}

const baseCaps = useAppShellStore.getState().capabilities

beforeEach(() => {
  getQueue.mockReset()
  getQueue.mockResolvedValue(queue([]))
  setCapabilities(['media', 'highlights'])
})

afterEach(() => {
  act(() => useAppShellStore.setState({ capabilities: baseCaps }))
})

describe('MediaSection : onglets', () => {
  it('par défaut : la galerie, inchangée, et deux onglets dont « Galerie » est la page courante', async () => {
    await monter('/t/un_titre/players/p/media')
    expect(screen.getByTestId('galerie')).toBeInTheDocument()
    expect(screen.queryByTestId('temps-forts')).toBeNull()
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Médias')
    expect(screen.getAllByRole('link').map((a) => a.textContent)).toEqual(['Galerie', 'Temps forts'])
    expect(actifs()).toEqual(['Galerie'])
  })

  it('onglet=temps-forts : la liste des temps forts, pour le joueur de l’URL, et « Temps forts » est courant', async () => {
    await monter('/t/un_titre/players/p/media?onglet=temps-forts', MEDIA_TAB_HIGHLIGHTS)
    expect(screen.getByTestId('temps-forts')).toHaveTextContent('temps forts de p')
    expect(screen.queryByTestId('galerie')).toBeNull()
    expect(actifs()).toEqual(['Temps forts'])
  })

  it('chaque onglet est un lien : « Temps forts » porte son paramètre, « Galerie » non', async () => {
    await monter('/t/un_titre/players/p/media')
    expect(screen.getByRole('link', { name: 'Galerie' })).toHaveAttribute('href', '/t/un_titre/players/p/media')
    expect(screen.getByRole('link', { name: 'Temps forts' })).toHaveAttribute('href', '/t/un_titre/players/p/media?onglet=temps-forts')
  })

  it('sans la capacité highlights : pas d’onglets, et une URL qui demande l’onglet retombe sur la galerie', async () => {
    setCapabilities(['media'])
    await monter('/t/un_titre/players/p/media?onglet=temps-forts', MEDIA_TAB_HIGHLIGHTS)
    expect(screen.queryByRole('navigation')).toBeNull()
    expect(screen.queryByText('Temps forts')).toBeNull()
    expect(screen.getByTestId('galerie')).toBeInTheDocument()
  })

  it('en anglais, les onglets suivent la langue', async () => {
    setCapabilities(['media', 'highlights'], 'en')
    await monter('/t/un_titre/players/p/media')
    expect(screen.getAllByRole('link').map((a) => a.textContent)).toEqual(['Gallery', 'Highlights'])
  })
})

describe('MediaSection : pastille des clips en file sur « Galerie »', () => {
  function setClips(on: boolean) {
    act(() => useAppShellStore.setState({ capabilities: { ...(baseCaps ?? {}), can_render_clips: on } as never }))
  }

  it('compte les clips en cours, en attente ou en pause, et pas les clips prêts, échoués ou annulés', async () => {
    setClips(true)
    getQueue.mockResolvedValue(
      queue([
        job({ id: 'a', state: 'running' }),
        job({ id: 'b', state: 'queued' }),
        job({ id: 'c', state: 'paused' }),
        job({ id: 'd', state: 'ready' }),
        job({ id: 'e', state: 'failed' }),
        job({ id: 'f', state: 'cancelled' }),
      ]),
    )
    await monter('/t/un_titre/players/p/media')
    const pastille = await screen.findByRole('img', { name: '3 clips dans la file' })
    expect(pastille).toHaveTextContent('3')
    expect(screen.getByRole('link', { name: /Galerie/ })).toContainElement(pastille)
    expect(screen.getByRole('link', { name: /Temps forts/ })).not.toContainElement(pastille)
  })

  it('pas de pastille quand la file est vide', async () => {
    setClips(true)
    await monter('/t/un_titre/players/p/media')
    await waitFor(() => expect(getQueue).toHaveBeenCalledWith('/desktop/clips'))
    expect(screen.queryByRole('img', { name: /dans la file/ })).toBeNull()
  })

  it('pas de pastille, ni de lecture de la file, sur une instance qui ne rend pas de clips', async () => {
    setClips(false)
    await monter('/t/un_titre/players/p/media')
    expect(screen.queryByRole('img', { name: /dans la file/ })).toBeNull()
    expect(getQueue).not.toHaveBeenCalled()
  })
})

describe('route Médias : le paramètre onglet', () => {
  const schema = MediaRoute.options.validateSearch as unknown as { parse: (v: unknown) => { onglet?: string } }

  it('accepte « temps-forts »', () => {
    expect(schema.parse({ onglet: 'temps-forts' }).onglet).toBe('temps-forts')
  })

  it('toute autre valeur, ou l’absence, donne la galerie : jamais une page en erreur', () => {
    expect(schema.parse({ onglet: 'clips' }).onglet).toBeUndefined()
    expect(schema.parse({ onglet: 42 }).onglet).toBeUndefined()
    expect(schema.parse({}).onglet).toBeUndefined()
  })
})
