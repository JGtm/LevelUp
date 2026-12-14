/**
 * Carte « Précision » des Séries avec le vrai hook de requête (sans le simuler) : revenir sur « Toutes armes »
 * après le choix d'une arme ne doit pas laisser la carte grisée par la série précédente gardée en attente.
 */
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api/client'
import type { FilterContextInput, PrecisionSeries } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

vi.mock('@/components/charts/PrecisionSeriesChart', () => ({
  PrecisionSeriesChart: () => <div data-testid="precision-series-chart" />,
}))

import { TimeseriesPrecisionCard } from './TimeseriesPrecisionCard'

const PT = { match_id: 'm', start_time: '2026-10-14T12:00:00Z', map_label: 'Houseki', shots: 100, hits: 40, head_hits: 10, base_hits: 40 }
const ALL: PrecisionSeries = {
  weapons: [
    { weapon_id: '', label: 'Toutes armes', head_state: 'known' },
    { weapon_id: 'br75', label: 'BR75', head_state: 'known' },
  ],
  roles: ['sniper'],
  selected_weapon_id: '',
  selected_role: '',
  points: [PT],
}

describe('TimeseriesPrecisionCard — retour sur « Toutes armes »', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr' })
    vi.spyOn(api, 'post').mockResolvedValue({ precision_series: { ...ALL, selected_weapon_id: 'br75', points: [PT, { ...PT, match_id: 'm2' }] } })
  })

  it('la carte n’est plus grisée une fois « Toutes armes » rechoisie', async () => {
    const { container } = renderWithProviders(
      <TimeseriesPrecisionCard series={ALL} playerSlug="p" filters={{} as FilterContextInput} filterHash="h" />,
    )
    const list = screen.getByRole('combobox', { name: 'Arme' })
    fireEvent.change(list, { target: { value: 'br75' } })
    await waitFor(() => expect(screen.getByTestId('precision-series-context')).toHaveTextContent('2 matchs'))
    fireEvent.change(list, { target: { value: '' } })
    await waitFor(() => expect(screen.getByTestId('precision-series-context')).toHaveTextContent('1 match'))
    expect(container.querySelector('.opacity-60')).toBeNull()
  })
})
