/**
 * Test de page — le bloc « Précision » dans la page Sessions, pleine page puis comparaison (plan de l'affichage de
 * la précision, 4.3 ; C12, C15). La clé de section `precision` vient après « Outils de destruction » ; en comparaison,
 * une seule commande de tri (colonne principale) range les deux colonnes ; la session sans bloc porte le marqueur.
 */
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'

import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { SessionDetailPage } from './SessionDetailPage'
import { session2209, sessionSolo } from './sessionEmprise.fixtures'

vi.mock('echarts-for-react', () => ({ default: () => null }))
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'test-player' }), useSearch: () => ({}), useNavigate: () => vi.fn() }
})

const KPI = {
  start_time: '2026-09-22T19:23:00Z',
  end_time: '2026-09-22T20:40:00Z',
  kda: 2.4,
  performance_score: 68.5,
  win_rate: 43,
  kdr: 1.8,
  kills_per_match: 9,
  dominant_category: 'Ranked',
}
const CURRENT = session2209()
const COMPARE = sessionSolo()
const CURRENT_LABEL = '2026-09-22 21h23'
const COMPARE_LABEL = '2026-09-22 19h27'

const w = (id: string, label: string, shots: number, hits: number, weapon_role?: string): PrecisionLine => ({
  ...(weapon_role ? { weapon_role } : {}),
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
})
const block = (weapons: PrecisionLine[]): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 500, hits: 200, accuracy: 0.4, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 4,
})
const PRECISION_A = block([w('br75', 'BR75', 200, 90, 'precision'), w('sidekick', 'Sidekick', 100, 50, 'sidearm')])
const PRECISION_B = block([w('sidekick', 'Sidekick', 300, 120, 'sidearm'), w('mk50', 'MK50', 80, 20, 'precision')])

function mock(opts: { compareHasPrecision: boolean }) {
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/sessions/detail', async ({ request }) => {
      const body = (await request.json()) as { enable_compare?: boolean }
      const payload: Record<string, unknown> = {
        current_session: { ...KPI, ...CURRENT.entry, session_label: CURRENT_LABEL, precision: PRECISION_A },
        available_sessions: [CURRENT_LABEL, COMPARE_LABEL],
        matches: CURRENT.matches,
        emprise: CURRENT.emprise,
        lives_near_teammate: CURRENT.lives,
        formes_retenues: CURRENT.formes,
        suggested_compare: { session_label: COMPARE_LABEL, strategy: 's', reason: 'r' },
        compare_enabled: false,
        compare_session: null,
        compare_metrics: [],
      }
      if (body.enable_compare) {
        payload.compare_enabled = true
        payload.compare_session = {
          ...KPI,
          ...COMPARE.entry,
          session_label: COMPARE_LABEL,
          precision: opts.compareHasPrecision ? PRECISION_B : undefined,
        }
        payload.compare_matches = COMPARE.matches
        payload.compare_emprise = COMPARE.emprise
        payload.compare_lives_near_teammate = COMPARE.lives
        payload.compare_formes_retenues = COMPARE.formes
      }
      return HttpResponse.json(payload)
    }),
  )
}

const rowIds = (root: HTMLElement) =>
  [...root.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => (n.dataset.testid ?? '').replace('precision-row-', ''))
const sections = (container: HTMLElement, key: string) => [...container.querySelectorAll<HTMLElement>(`[data-session-section="${key}"]`)]

describe('SessionDetailPage — bloc « Précision »', () => {
  it('pleine page : le bloc après « Outils de destruction », avec sa commande de tri', async () => {
    mock({ compareHasPrecision: true })
    const { container } = renderWithProviders(<SessionDetailPage />)
    const card = await screen.findByTestId('session-precision')
    expect(rowIds(card)).toEqual(['total', 'role:precision', 'role:sidearm'])
    expect(within(card).getByLabelText('Trier par')).toBeInTheDocument()
    const order = [...container.querySelectorAll<HTMLElement>('[data-testid="session-tools"], [data-testid="session-precision"]')]
    expect(order.at(-1)).toBe(card)
  })

  it('comparaison : mêmes lignes des deux côtés, une seule commande, le tri range les deux colonnes', async () => {
    mock({ compareHasPrecision: true })
    const { container } = renderWithProviders(<SessionDetailPage />)
    await screen.findByTestId('session-precision')
    fireEvent.click(await screen.findByRole('button', { name: /Comparer/i }))
    await waitFor(() => expect(sections(container, 'precision')).toHaveLength(2))
    const [left, right] = sections(container, 'precision')
    expect(rowIds(left)).toEqual(['total', 'role:precision', 'role:sidearm'])
    expect(rowIds(right)).toEqual(rowIds(left))
    expect(screen.getAllByLabelText('Trier par')).toHaveLength(1)
    expect(within(left).getByLabelText('Trier par')).toBeInTheDocument()
    expect(within(right).queryByLabelText('Trier par')).toBeNull()
    // Déplier un rôle dans une colonne le déplie dans l'autre ; l'arme absente d'une session est grisée.
    fireEvent.click(within(right).getByTestId('precision-toggle-role:precision'))
    const [openLeft, openRight] = sections(container, 'precision')
    expect(rowIds(openLeft)).toEqual(['total', 'role:precision', 'br75', 'mk50', 'role:sidearm'])
    expect(rowIds(openRight)).toEqual(rowIds(openLeft))
    expect(within(openLeft).getByTestId('precision-row-mk50').dataset.off).toBe('not_in_session')
    expect(within(openRight).getByTestId('precision-row-br75').dataset.off).toBe('not_in_session')
    fireEvent.click(within(openLeft).getByTestId('precision-toggle-role:precision'))

    fireEvent.click(within(left).getByRole('button', { name: /Décroissant, passer en croissant/ }))
    const [left2, right2] = sections(container, 'precision')
    const asc = ['total', 'role:sidearm', 'role:precision']
    expect(rowIds(left2)).toEqual(asc)
    expect(rowIds(right2)).toEqual(asc)
  })

  it('comparaison : la session sans bloc porte le marqueur « Sans équivalent »', async () => {
    mock({ compareHasPrecision: false })
    const { container } = renderWithProviders(<SessionDetailPage />)
    await screen.findByTestId('session-precision')
    fireEvent.click(await screen.findByRole('button', { name: /Comparer/i }))
    await waitFor(() => expect(sections(container, 'precision')).toHaveLength(2))
    const [left, right] = sections(container, 'precision')
    expect(left.querySelector('[data-testid="session-precision"]')).not.toBeNull()
    expect(right.querySelector('[data-testid="session-section-placeholder"]')).not.toBeNull()
  })
})
