/**
 * PlacementVieCard — un clic sur un joueur de la légende native masque TOUT ce qui lui appartient
 * (cases recalculées, gros point), un second clic le rend. La légende canvas n'a pas de nœud DOM :
 * l'événement `legendselectchanged` d'ECharts est simulé.
 */
import { describe, expect, it, vi } from 'vitest'
import { act, screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'

import { PLACEMENT_2209 } from './placement.fixtures'
import { PlacementVieCard } from './PlacementVieCard'
import { PLACEMENT_TEXT } from './placementStrings'

let capturedOption: Record<string, unknown> | null = null
let capturedOnEvents: Record<string, (params: unknown) => void> | undefined

vi.mock('echarts-for-react', () => ({
  default: ({
    option,
    onEvents,
  }: {
    option: Record<string, unknown>
    onEvents?: Record<string, (params: unknown) => void>
  }) => {
    capturedOption = option
    capturedOnEvents = onEvents
    return <div data-testid="echarts-mock" />
  },
}))

interface Captured {
  series: { type: string; name?: string; data: unknown[] }[]
  legend: { selected: Record<string, boolean> }
}
const option = () => capturedOption as unknown as Captured

describe('PlacementVieCard — légende', () => {
  it('masquer un joueur vide ses cases et son gros point ; le démasquer les rend', async () => {
    renderWithProviders(<PlacementVieCard placement={PLACEMENT_2209} locale="fr" t={PLACEMENT_TEXT.fr} />)
    await screen.findByTestId('echarts-mock')
    const casesAvant = option().series.find((s) => s.type === 'custom')!.data.length
    expect(casesAvant).toBeGreaterThan(0)

    await act(() => {
      capturedOnEvents?.legendselectchanged?.({
        selected: { JGtm: false, Joueur90001: true, Joueur90002: true },
      })
    })
    expect(option().legend.selected.JGtm).toBe(false)
    expect(option().series.find((s) => s.type === 'scatter' && s.name === 'JGtm')!.data).toHaveLength(0)
    expect(option().series.find((s) => s.type === 'custom')!.data.length).toBeLessThanOrEqual(casesAvant)

    await act(() => {
      capturedOnEvents?.legendselectchanged?.({
        selected: { JGtm: true, Joueur90001: true, Joueur90002: true },
      })
    })
    expect(option().legend.selected.JGtm).toBe(true)
    expect(option().series.find((s) => s.type === 'scatter' && s.name === 'JGtm')!.data).toHaveLength(1)
    expect(option().series.find((s) => s.type === 'custom')!.data).toHaveLength(casesAvant)
  })
})
