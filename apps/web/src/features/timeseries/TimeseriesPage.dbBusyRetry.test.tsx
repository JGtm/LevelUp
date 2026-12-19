/**
 * TimeseriesPage — base occupée PENDANT les nouvelles tentatives : vrai `QueryClient` (options par
 * défaut de `app/queryClient.ts`, rejeu compris), vraie page, requête sans donnée.
 *
 * Défaut reproduit : sur une requête sans donnée, chaque nouveau fetch remet l'erreur à `null` et le
 * statut à `pending`. La page montrait donc le message « mise à jour » une fraction du cycle, puis une
 * page blanche pendant la tentative suivante. Exigence : dès le premier 503 `db_busy`, le message
 * reste affiché (jamais de page vide entre deux essais) jusqu'au premier succès.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'

import { queryClient } from '@/app/queryClient'
import { useAppShellStore } from '@/stores/appShellStore'
import { TimeseriesPage } from './TimeseriesPage'

const hoisted = vi.hoisted(() => ({ queryFn: vi.fn() }))

vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({ playerSlug: 'p' }),
  useSearch: () => ({}),
  useNavigate: () => vi.fn(() => Promise.resolve()),
}))
// Vraie requête TanStack Query sur le vrai client ; seule la fonction réseau est pilotée par le test.
vi.mock('./queries', async () => {
  const { useQuery: useRealQuery } = await import('@tanstack/react-query')
  return {
    useTimeseriesPage: () => useRealQuery({ queryKey: ['timeseries-db-busy'], queryFn: () => hoisted.queryFn() }),
  }
})
vi.mock('@/features/explorer/queries', () => ({ useExplorerMatches: () => ({ data: undefined }) }))
vi.mock('@/features/explorer/explorerTableRows', () => ({ normalizeExplorerTableRows: () => [] }))
vi.mock('@/lib/i18n/fieldMappings', () => ({ useFieldMappings: () => ({ data: undefined }) }))
vi.mock('@/features/_shared/SessionBriefing', () => ({ SessionBriefing: () => <div data-testid="briefing" /> }))
vi.mock('./TimeseriesPage.summary', () => ({ TimeseriesSummaryTab: () => <div data-testid='onglet-summary' /> }))

const BASE_OCCUPEE = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }


beforeEach(() => {
  vi.useFakeTimers()
  hoisted.queryFn.mockReset()
  queryClient.clear()
  useAppShellStore.setState({ locale: 'fr' })
})

afterEach(() => {
  vi.useRealTimers()
  queryClient.clear()
})

function monter() {
  return render(
    <QueryClientProvider client={queryClient}>
      <TimeseriesPage />
    </QueryClientProvider>,
  )
}

async function avancer(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms)
  })
}

describe('TimeseriesPage — base occupée pendant les nouvelles tentatives', () => {
  it('le message reste affiché entre deux essais, puis la page normale au premier succès', async () => {
    // Trois réponses db_busy (chacune met 3 s à revenir), puis un succès.
    let appels = 0
    hoisted.queryFn.mockImplementation(async () => {
      appels += 1
      await new Promise((resolve) => setTimeout(resolve, 3_000))
      if (appels <= 3) throw BASE_OCCUPEE
      return { briefing_kpis: { marqueur: true } }
    })

    monter()
    // Avant la première réponse, la page n'a rien à dire : aucune base occupée connue.
    expect(screen.queryByTestId('timeseries-data-updating')).toBeNull()

    // Première réponse db_busy reçue (à 3 s) : le message apparaît.
    await avancer(3_100)
    expect(screen.getByTestId('timeseries-data-updating')).toHaveTextContent('Données en cours de mise à jour')

    // Tant que la base reste occupée (essais 2 et 3 en vol, sondage de 5 s entre deux), le message
    // ne disparaît jamais : ni page vide, ni « Chargement… ».
    for (let t = 0; t < 20_000; t += 250) {
      await avancer(250)
      expect(screen.getByTestId('timeseries-data-updating')).toBeInTheDocument()
      expect(screen.queryByTestId('onglet-summary')).toBeNull()
    }
    expect(appels).toBeGreaterThanOrEqual(3)

    // Premier succès : la page normale remplace le message.
    await avancer(30_000)
    expect(screen.getByTestId('onglet-summary')).toBeInTheDocument()
    expect(screen.queryByTestId('timeseries-data-updating')).toBeNull()
  })
})
