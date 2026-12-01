/**
 * Tests SetupSyncProgress — la synchronisation suivie pendant l'écran « Personnalisation », et son
 * lancement unique quand rien ne tourne.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { queryKeys } from '@/lib/query/keys'
import { SetupSyncProgress } from './SetupSyncProgress'

const SLUG = 'gt'

function serveStatus(body: Record<string, unknown>) {
  server.use(
    http.get(`/api/v1/players/${SLUG}/sync/status`, () =>
      HttpResponse.json({ player_slug: SLUG, syncing: false, cooldown_retry_after_s: 0, ...body }),
    ),
  )
}

/** Compte les lancements et répond comme le serveur. */
function serveStart(response: () => Response = () => HttpResponse.json({ job_id: 'j9', job_type: 'sync', status: 'queued' })) {
  const calls = { count: 0 }
  server.use(
    http.post(`/api/v1/players/${SLUG}/sync`, () => {
      calls.count += 1
      return response()
    }),
  )
  return calls
}

describe('SetupSyncProgress', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr', writablePlayerSlugs: null, reauthRequired: false })
  })

  afterEach(() => {
    useAppShellStore.setState({ locale: 'fr', writablePlayerSlugs: null, reauthRequired: false })
  })

  it('montre la progression et le compte de matchs d’un travail suivi', async () => {
    const calls = serveStart()
    serveStatus({
      syncing: true,
      job: { job_id: 'j1', job_type: 'sync', status: 'running', progress_pct: 40, matches_done: 12, matches_total: 200 },
    })
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    expect(await screen.findByText('Synchronisation en cours')).toBeInTheDocument()
    expect(screen.getByText('40 %')).toBeInTheDocument()
    expect(screen.getByText(/12 \/ 200 matchs récupérés/)).toBeInTheDocument()
    expect(calls.count).toBe(0)
  })

  it('dit « Synchronisation en cours » sans pourcentage quand elle tourne sans travail suivi, et ne la relance pas', async () => {
    const calls = serveStart()
    serveStatus({ syncing: true })
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    expect(await screen.findByText('Synchronisation en cours')).toBeInTheDocument()
    expect(screen.queryByText(/ %$/)).not.toBeInTheDocument()
    expect(calls.count).toBe(0)
  })

  it('lance la synchronisation une seule fois quand rien ne tourne et que le joueur peut écrire', async () => {
    const calls = serveStart()
    serveStatus({})
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    await waitFor(() => expect(calls.count).toBe(1))
    await waitFor(() => expect(useAppShellStore.getState().activeSyncJobId).toBe('j9'))
    expect(calls.count).toBe(1)
  })

  it('ne relance pas une synchronisation vue en cours puis arrêtée : état « terminé »', async () => {
    const calls = serveStart()
    serveStatus({ syncing: true })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <SetupSyncProgress playerSlug={SLUG} />
      </QueryClientProvider>,
    )
    expect(await screen.findByText('Synchronisation en cours')).toBeInTheDocument()

    // Le cycle du bureau se termine : plus rien ne tourne, aucun travail suivi.
    serveStatus({})
    await client.invalidateQueries({ queryKey: queryKeys.playerSyncStatus(SLUG, useAppShellStore.getState().currentTitleSlug) })

    expect(await screen.findByText(/Synchronisation terminée/)).toBeInTheDocument()
    expect(calls.count).toBe(0)
  })

  it('ne lance rien sur un profil où le joueur ne peut pas écrire', async () => {
    const calls = serveStart()
    serveStatus({})
    useAppShellStore.setState({ writablePlayerSlugs: ['autre'] })
    const { container } = renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    await waitFor(() => expect(container).toBeEmptyDOMElement())
    expect(calls.count).toBe(0)
  })

  it('demande la reconnexion sans rien lancer quand le serveur la réclame', async () => {
    const calls = serveStart()
    serveStatus({})
    useAppShellStore.setState({ reauthRequired: true })
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    expect(await screen.findByText('En attente de connexion')).toBeInTheDocument()
    expect(calls.count).toBe(0)
  })

  it('dit le délai d’attente quand le lancement est refusé, sans bloquer l’écran', async () => {
    serveStart(() =>
      HttpResponse.json({ code: 'sync_cooldown', message: 'trop tôt', retryable: false }, { status: 429 }),
    )
    serveStatus({})
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    expect(await screen.findByText(/Une synchronisation vient d'être lancée/)).toBeInTheDocument()
  })

  it('dit l’échec du dernier travail avec sa cause', async () => {
    serveStart()
    serveStatus({
      job: { job_id: 'j1', job_type: 'sync', status: 'failed', error: { code: 'sync_auth_expired', message: 'x', retryable: true } },
    })
    renderWithProviders(<SetupSyncProgress playerSlug={SLUG} />)

    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })
})
