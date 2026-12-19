/**
 * Test de page — le bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4 ; C16, C20, C22) :
 * toutes les armes sous leur rôle avec le tri, la période en contexte, Halo 5 sans tête, porte de capacité du titre.
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ComponentPropsWithoutRef } from 'react'

import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { synthesisFixture } from '@/test/handlers'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { SynthesisPage } from './SynthesisPage'

vi.mock('@/components/charts/ChartCard', () => ({ ChartCard: () => <div data-testid="chart-card" /> }))
vi.mock('@/components/charts/Heatmap2DChart', () => ({ Heatmap2DChart: () => <div data-testid="chart-card" /> }))
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useNavigate: () => vi.fn(),
    useParams: () => ({ playerSlug: 'test-player' }),
    Link: ({ children, to, ...props }: ComponentPropsWithoutRef<'a'> & { to: string }) => (
      <a href={to} {...props}>{children}</a>
    ),
  }
})

afterEach(() => useAppShellStore.setState({ locale: 'fr', availableTitles: [], currentTitleSlug: 'halo_infinite' }))

const detailed = {
  total_betrayals: 0,
  total_suicides: 0,
  total_perfect_kills: 0,
  total_headshot_kills: 0,
  total_shots_fired: 0,
  total_shots_hit: 0,
  total_damage_dealt: 0,
  total_damage_taken: 0,
  total_assassinations: 0,
  total_ground_pound_kills: 0,
  total_shoulder_bash_kills: 0,
  total_vehicles_destroyed: 0,
  total_hijacks: 0,
}

const weapon = (i: number, head: PrecisionLine['head'] = { state: 'unavailable' }): PrecisionLine => ({
  weapon_id: `w${i}`,
  label: `Arme ${i}`,
  shots: 1_000 - i * 10,
  hits: 300 + i,
  accuracy: (300 + i) / (1_000 - i * 10),
  zones: { state: head.state === 'unavailable' ? 'unavailable' : 'unknown' },
  head,
})
const block = (weapons: PrecisionLine[], over: Partial<PrecisionBlock> = {}): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 20_000, hits: 8_000, accuracy: 0.4, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 40,
  ...over,
})

function servir(precision: PrecisionBlock | undefined) {
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/synthesis', () =>
      HttpResponse.json({ ...synthesisFixture, detailed_stats: detailed, frag_distribution: null, precision }),
    ),
  )
}

const rowIds = (root: HTMLElement) =>
  [...root.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => (n.dataset.testid ?? '').replace('precision-row-', ''))

describe('Synthèse — bloc « Précision »', () => {
  it('C16 : toutes les armes, par tirs décroissants, et le tri les range', async () => {
    servir(block(Array.from({ length: 25 }, (_, k) => weapon(k + 1))))
    renderWithProviders(<SynthesisPage />)
    const card = await screen.findByTestId('synthesis-precision')
    expect(rowIds(card)).toEqual(['total', 'role:__other'])
    fireEvent.click(within(card).getByTestId('precision-toggle-role:__other'))
    const ids = rowIds(card)
    expect(ids).toHaveLength(27)
    expect(ids[2]).toBe('w1')
    expect(ids).toContain('w25')

    fireEvent.click(within(card).getByRole('button', { name: /Décroissant, passer en croissant/ }))
    const asc = rowIds(screen.getByTestId('synthesis-precision'))
    expect(asc[2]).toBe('w25')
    expect(asc.at(-1)).toBe('w1')
  })

  it('C22 : contexte = libellé de la période choisie (aucune au départ)', async () => {
    servir(block([weapon(1)]))
    renderWithProviders(<SynthesisPage />)
    const card = await screen.findByTestId('synthesis-precision')
    expect(within(card).getByText('Toutes les périodes')).toBeInTheDocument()
  })

  it('C20 : Halo 5, même bloc sans tête, légende Touché / Manqué', async () => {
    const h5 = (i: number) => weapon(i, { state: 'unavailable' })
    servir(block([h5(1), h5(2)], {
        zones_capable: false,
        total: { ...block([]).total, zones: { state: 'unavailable' }, head: { state: 'unavailable' } },
      }))
    renderWithProviders(<SynthesisPage />)
    const card = await screen.findByTestId('synthesis-precision')
    expect(card.querySelector('[data-segment="head"]')).toBeNull()
    expect([...card.querySelectorAll('[data-legend-key]')].map((n) => (n as HTMLElement).dataset.legendKey)).toEqual(['hit', 'miss'])
  })

  it('titre sans précision par arme : le bloc est omis par le serveur, pas de carte', async () => {
    servir(undefined)
    renderWithProviders(<SynthesisPage />)
    await screen.findByText(/Vue d.ensemble/i)
    expect(screen.queryByTestId('synthesis-precision')).toBeNull()
  })

  it('porte de capacité : un titre qui ne déclare pas la précision par arme ne montre pas la carte', async () => {
    useAppShellStore.setState({
      currentTitleSlug: 'halo_infinite',
      availableTitles: [{ slug: 'halo_infinite', capabilities: ['replay'] }] as never,
    })
    servir(block([weapon(1)]))
    renderWithProviders(<SynthesisPage />)
    await screen.findByText(/Vue d.ensemble/i)
    expect(screen.queryByTestId('synthesis-precision')).toBeNull()
  })
})
