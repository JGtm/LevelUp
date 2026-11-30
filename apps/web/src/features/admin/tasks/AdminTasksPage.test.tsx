/**
 * AdminTasksPage — l'onglet Tâches : bloc pointillé sans la capacité, section « Rejeu 3D » avec ses compteurs, ses
 * quatre listes, ses gestes, et le lien de chaque match vers son rejeu en 3D.
 */
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'

import { REPLAY_3D_DESKTOP_IDLE_POLL_MS, type Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { useAppShellStore } from '@/stores/appShellStore'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'

import { AdminTasksPage } from './AdminTasksPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({
    children,
    to,
    params,
    search,
    title,
    className,
  }: {
    children?: ReactNode
    to: string
    params?: Record<string, string>
    search?: Record<string, string>
    title?: string
    className?: string
  }) => {
    const path = to.replace('/{-$lang}', '').replace(/\$(\w+)/g, (_, name: string) => params?.[name] ?? '')
    const query = search ? `?${new URLSearchParams(search).toString()}` : ''
    return (
      <a href={`${path}${query}`} title={title} className={className}>
        {children}
      </a>
    )
  },
}))

const MATCH = '3f2a9c1e-0000-4000-8000-000000000001'
const OTHER = '9b8c7d6e-0000-4000-8000-000000000002'
const NOW = Date.now()
const minutesAgo = (n: number) => new Date(NOW - n * 60_000).toISOString()

function job(match_id: string, over: Partial<Replay3DDesktopState['queue'][number]['match']> = {}) {
  return { title_slug: 'halo_infinite', match_id, xuid: '2533', map_name: 'Recharge', mode_name: 'Slayer', ...over }
}

const busyState = {
  queue_length: 3,
  failures_total: 2,
  ready_total: 1,
  libraries: { state: 'ready', message: 'Éléments communs prêts.' },
  maps_bytes: 3 * 10 ** 9,
  libraries_bytes: 2 * 10 ** 9,
  cap_bytes: 20 * 10 ** 9,
  free_bytes: 100 * 10 ** 9,
  active: {
    match: job(MATCH),
    quality: 'standard' as const,
    step: 'building' as const,
    progress: 0.4,
    started_at: minutesAgo(1),
    message: 'Génération du rejeu 3D : 40 %',
  },
  queue: [
    { position: 1, match: job(OTHER, { map_name: 'Streets' }), quality: 'standard' as const, requested: true },
    {
      position: 2,
      match: job('c0ffee00-0000-4000-8000-000000000003'),
      quality: 'standard' as const,
      requested: false,
      waiting_for: 'film' as const,
      next_attempt_at: '2026-11-30T12:05:00Z',
    },
  ],
  failures: [
    {
      match: job('f00dbabe-0000-4000-8000-000000000004'),
      quality: 'high' as const,
      message: 'Film du match absent de l’archive.',
      retryable: true,
      failed_at: minutesAgo(5),
    },
    {
      match: job('deadbeef-0000-4000-8000-000000000005', { xuid: '' }),
      quality: 'standard' as const,
      message: 'Cette carte n’a pas de rejeu 3D pour l’instant.',
      retryable: false,
      failed_at: minutesAgo(9),
    },
  ],
  recent: [
    { match: job('0a0a0a0a-0000-4000-8000-000000000006'), quality: 'standard' as const, finished_at: minutesAgo(2), duration_ms: 90_000 },
  ],
}

describe('AdminTasksPage', () => {
  beforeEach(() => {
    act(() => {
      useAppShellStore.setState({
        locale: 'fr',
        capabilities: testCapabilities(desktopCapabilities()),
        availablePlayers: [{ xuid: '2533', player_slug: 'jgtm', gamertag: 'JGtm', is_demo: false, sync_enabled: true, waypoint_player: 'JGtm' }],
        currentPlayer: null,
      })
    })
  })
  afterEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: null, availablePlayers: [], currentPlayer: null })
    })
  })

  it('sans la capacité, dit en pointillé qu’aucune tâche de fond n’est suivie ici', () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities() }))
    serveReplay3D()
    renderWithProviders(<AdminTasksPage />)
    expect(screen.getByText('Aucune tâche de fond suivie ici')).toBeInTheDocument()
    expect(screen.queryByText('Rejeu 3D')).not.toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('montre les compteurs, la place, les bibliothèques et quatre listes vides en pointillé sans travail', async () => {
    serveReplay3D()
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByText('Aucune préparation en cours')).toBeInTheDocument()
    expect(screen.getByText('Rejeu 3D')).toBeInTheDocument()
    for (const title of ['Aucune préparation en cours', 'File vide', 'Aucun échec récent', 'Aucun rejeu 3D préparé']) {
      expect(screen.getByText(title)).toBeInTheDocument()
    }
    expect(screen.getByText(/Pas encore construites/)).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('au repos, relit l’état lentement : une préparation qui démarre seule apparaît sans geste', async () => {
    const fake = serveReplay3D()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      renderWithProviders(<AdminTasksPage />)
      expect(await screen.findByText('Aucune préparation en cours')).toBeInTheDocument()

      fake.desktop = { ...fake.desktop, ...busyState }
      await act(async () => {
        await vi.advanceTimersByTimeAsync(REPLAY_3D_DESKTOP_IDLE_POLL_MS + 1_000)
      })
      expect(await screen.findByRole('progressbar')).toHaveAttribute('aria-valuenow', '40')
    } finally {
      vi.useRealTimers()
    }
  })

  it('liste la préparation en cours avec sa barre, la file ordonnée, les échecs et les prêts avec leur durée', async () => {
    serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByRole('progressbar')).toHaveAttribute('aria-valuenow', '40')
    expect(screen.getByText('Génération du rejeu 3D : 40 %', { selector: 'div' })).toBeInTheDocument()

    const queue = screen.getByText('Demande du joueur').closest('table') as HTMLElement
    const rows = within(queue).getAllByRole('row').slice(1)
    expect(rows).toHaveLength(2)
    expect(within(rows[0]).getByText('Streets')).toBeInTheDocument()
    expect(within(rows[1]).getByText('Automatique')).toBeInTheDocument()
    expect(within(rows[1]).getByText(/Attend le film, prochaine tentative à/)).toBeInTheDocument()

    expect(screen.getByText('Film du match absent de l’archive.')).toBeInTheDocument()
    expect(screen.getByText('1 min 30 s')).toBeInTheDocument()
  })

  it('les compteurs portent sur tout l’index, pas sur les listes bornées', async () => {
    serveReplay3D({ desktop: { ...busyState, failures_total: 130, ready_total: 87 } })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    expect(screen.getByText('Prêts').parentElement).toHaveTextContent('Prêts 87')
    expect(screen.getByText('Échecs').parentElement).toHaveTextContent('Échecs 130')
  })

  it('la place montre les cartes face au plafond, les bibliothèques à part, et le dépassement', async () => {
    serveReplay3D({ desktop: { ...busyState, over_cap_bytes: 10 ** 9 } })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    const cartes = screen.getByText('Cartes sur le plafond').parentElement as HTMLElement
    expect(cartes).toHaveTextContent('3 Go / 20 Go')
    expect(cartes).toHaveTextContent('au-dessus du plafond')
    const bibliotheques = screen.getByText('Bibliothèques communes').parentElement as HTMLElement
    expect(bibliotheques).toHaveTextContent('2 Go')
    expect(screen.queryByText(/5 Go/)).not.toBeInTheDocument()
  })

  it('chaque match ouvre son rejeu en 3D, par le joueur du travail', async () => {
    serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    const links = screen.getAllByTitle('Ouvrir le rejeu en 3D')
    expect(links[0]).toHaveAttribute('href', `/t/halo_infinite/players/jgtm/matches/${MATCH}/replay?view=3d`)
  })

  it('un match sans joueur connu s’écrit sans lien', async () => {
    serveReplay3D({ desktop: { ...busyState, queue: [], recent: [], active: undefined, failures: [busyState.failures[1]] } })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByText('Cette carte n’a pas de rejeu 3D pour l’instant.')
    expect(screen.queryByTitle('Ouvrir le rejeu en 3D')).not.toBeInTheDocument()
  })

  it('« Générer maintenant » et « Retirer » désignent la demande ; la première demande du joueur n’a pas « Générer maintenant »', async () => {
    const fake = serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    expect(screen.getAllByRole('button', { name: 'Générer maintenant' })).toHaveLength(1)

    fireEvent.click(screen.getByRole('button', { name: 'Générer maintenant' }))
    await waitFor(() => expect(fake.jobCommands).toHaveLength(1))
    expect(fake.jobCommands[0]).toEqual({
      route: 'promote',
      body: { title_slug: 'halo_infinite', match_id: 'c0ffee00-0000-4000-8000-000000000003', quality: 'standard' },
    })

    fireEvent.click(screen.getAllByRole('button', { name: 'Retirer' })[0])
    await waitFor(() => expect(fake.jobCommands).toHaveLength(2))
    expect(fake.jobCommands[1]).toMatchObject({ route: 'cancel', body: { match_id: OTHER } })
  })

  it('« Annuler » arrête la préparation en cours', async () => {
    const fake = serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    fireEvent.click(screen.getByRole('button', { name: 'Annuler' }))
    await waitFor(() => expect(fake.jobCommands).toHaveLength(1))
    expect(fake.jobCommands[0]).toMatchObject({ route: 'cancel', body: { match_id: MATCH, quality: 'standard' } })
  })

  it('« Réessayer » relance un échec réessayable seulement ; « Tout réessayer » et « Effacer la liste » portent sur la liste', async () => {
    const fake = serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    expect(screen.getAllByRole('button', { name: 'Réessayer' })).toHaveLength(1)

    // Un geste à la fois : les boutons se désactivent pendant qu'une commande est en vol.
    for (const [name, count] of [['Réessayer', 1], ['Tout réessayer', 2], ['Effacer la liste', 3]] as const) {
      await waitFor(() => expect(screen.getByRole('button', { name })).toBeEnabled())
      fireEvent.click(screen.getByRole('button', { name }))
      await waitFor(() => expect(fake.jobCommands).toHaveLength(count))
    }
    expect(fake.jobCommands).toEqual([
      { route: 'retry', body: { job: { title_slug: 'halo_infinite', match_id: 'f00dbabe-0000-4000-8000-000000000004', quality: 'high' } } },
      { route: 'retry', body: {} },
      { route: 'clear-failures', body: undefined },
    ])
  })

  it('sans échec réessayable, « Tout réessayer » ne s’affiche pas ; sans échec, plus aucun bouton de liste', async () => {
    serveReplay3D({ desktop: { ...busyState, failures: [busyState.failures[1]] } })
    const { unmount } = renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    expect(screen.queryByRole('button', { name: 'Tout réessayer' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Effacer la liste' })).toBeInTheDocument()
    unmount()

    serveReplay3D({ desktop: { ...busyState, failures: [] } })
    renderWithProviders(<AdminTasksPage />)
    await screen.findByRole('progressbar')
    expect(screen.queryByRole('button', { name: 'Effacer la liste' })).not.toBeInTheDocument()
  })

  it('parle anglais quand la langue est l’anglais', async () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    serveReplay3D({ desktop: busyState })
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByRole('button', { name: 'Generate now' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry all' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Clear the list' })).toBeInTheDocument()
  })
})
