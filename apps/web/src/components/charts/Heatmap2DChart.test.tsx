/**
 * Heatmap2DChart — rendu du composant (pas seulement l'option ECharts pure,
 * couverte par Heatmap2DChart.test.ts) : AUCUNE légende ne nomme une case vide
 * (`value: null`), quel que soit le mode — aucun inconnu n'est écrit à l'écran ; la
 * légende posée par l'appelant passe telle quelle.
 *
 * echarts-for-react est mocké (comme FirstBloodLanes.test.tsx, OutcomeSequenceTape)
 * pour éviter de payer le rendu canvas réel — seul le pied de card (`ChartCard`
 * prop `legend`) nous intéresse ici.
 */
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import { Heatmap2DChart, type HeatmapCellPoint } from './Heatmap2DChart'
import type { ChartSeries } from './ChartCard'

vi.mock('@/lib/accessibility', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/accessibility')>()),
  resolveToken: (token: string) => `tok:${token}`,
}))

vi.mock('echarts-for-react', () => ({
  default: ({ onEvents }: { onEvents?: Record<string, (p: unknown) => void> }) => (
    <div data-testid="heatmap-echarts-stub">
      <button onClick={() => onEvents?.click?.({ componentType: 'yAxis', targetType: 'axisLabel', value: 'BR75' })}>
        etiquette
      </button>
      <button onClick={() => onEvents?.click?.({ componentType: 'series', value: [0, 1, 4] })}>case</button>
    </div>
  ),
}))

const SERIES_AVEC_CASE_VIDE: ChartSeries<HeatmapCellPoint>[] = [
  {
    key: 'matrice',
    datapoints: [
      { x: 'A', y: 'A', value: null },
      { x: 'B', y: 'A', value: 4 },
    ],
  },
]

const SERIES_SANS_CASE_VIDE: ChartSeries<HeatmapCellPoint>[] = [
  {
    key: 'heatmap-map',
    datapoints: [{ x: 'Aquarius', y: 'main', value: 75 }],
  },
]

describe('Heatmap2DChart — aucune légende de case vide', () => {
  for (const emptyCells of [undefined, 'hidden', 'blank'] as const) {
    it(`mode ${emptyCells ?? 'par défaut'} : une case vide ne fait naître aucune légende`, async () => {
      render(<Heatmap2DChart series={SERIES_AVEC_CASE_VIDE} emptyCells={emptyCells} />)
      await screen.findByTestId('heatmap-echarts-stub')
      expect(screen.queryByTestId('chart-card-legend')).toBeNull()
    })
  }

  it('sans case vide : aucune légende non plus', async () => {
    render(<Heatmap2DChart series={SERIES_SANS_CASE_VIDE} />)
    await screen.findByTestId('heatmap-echarts-stub')
    expect(screen.queryByTestId('chart-card-legend')).toBeNull()
  })

  it('la légende posée par l’appelant passe telle quelle', async () => {
    render(<Heatmap2DChart series={SERIES_AVEC_CASE_VIDE} legend={<p data-testid="legende-appelant">paliers</p>} />)
    await screen.findByTestId('heatmap-echarts-stub')
    expect(screen.getByTestId('legende-appelant').textContent).toBe('paliers')
  })
})

describe('Heatmap2DChart : clic sur une ligne', () => {
  it('un clic sur une étiquette de l axe Y rend la catégorie', async () => {
    const onRowClick = vi.fn()
    render(<Heatmap2DChart series={SERIES_SANS_CASE_VIDE} onRowClick={onRowClick} />)
    fireEvent.click(await screen.findByText('etiquette'))
    expect(onRowClick).toHaveBeenCalledExactlyOnceWith('BR75')
  })

  it('un clic sur une case n appelle rien, et sans onRowClick aucun événement n est posé', async () => {
    const onRowClick = vi.fn()
    const { unmount } = render(<Heatmap2DChart series={SERIES_SANS_CASE_VIDE} onRowClick={onRowClick} />)
    fireEvent.click(await screen.findByText('case'))
    expect(onRowClick).not.toHaveBeenCalled()
    unmount()
    render(<Heatmap2DChart series={SERIES_SANS_CASE_VIDE} />)
    fireEvent.click(await screen.findByText('etiquette'))
    expect(onRowClick).not.toHaveBeenCalled()
  })
})
