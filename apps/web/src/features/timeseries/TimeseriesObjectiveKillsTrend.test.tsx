/**
 * TimeseriesObjectiveKillsTrend.test — la courbe des éliminations liées à l'objectif : une série, un trou
 * pour une période sans match à objectif, l'état vide dans la carte titrée.
 */
import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { ObjectiveKillsSeries } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import {
  TimeseriesObjectiveKillsTrend,
  buildObjectiveKillsOption,
  objectiveKillsText,
} from './TimeseriesObjectiveKillsTrend'
import { objectiveKillsPoints } from './timeseriesObjectiveKills.logic'

vi.mock('echarts-for-react', () => ({
  default: () => <div data-testid="echarts-mock" />,
}))

const SERIE: ObjectiveKillsSeries = {
  granularity: 'week',
  points: [
    { start_date: '2026-11-02', matches: 4, measured_matches: 2, kills: 9, per_match: 4.5 },
    { start_date: '2026-11-09', matches: 3, measured_matches: 0, kills: 0 },
    { start_date: '2026-11-16', matches: 2, measured_matches: 2, kills: 0, per_match: 0 },
  ],
}

interface Opt {
  series: Array<{ type: string; name: string; data: Array<number | null>; connectNulls: boolean }>
  legend: { bottom: number }
}

describe('buildObjectiveKillsOption', () => {
  const text = objectiveKillsText('fr')
  const build = (s: ObjectiveKillsSeries) =>
    buildObjectiveKillsOption(objectiveKillsPoints(s, 'fr', text), text) as unknown as Opt | null

  it('une courbe : valeur du serveur, trou pour la période sans match à objectif, zéro mesuré gardé', () => {
    const opt = build(SERIE)!
    expect(opt.series).toHaveLength(1)
    expect(opt.series[0]).toMatchObject({ type: 'line', name: 'Éliminations par match à objectif', connectNulls: false })
    expect(opt.series[0].data).toEqual([4.5, null, 0])
  })

  it('légende en bas', () => {
    expect(build(SERIE)!.legend.bottom).toBe(0)
  })

  it('aucune valeur : pas d’option, la carte dit l’état vide', () => {
    expect(
      build({ granularity: 'week', points: [{ start_date: '2026-11-02', matches: 2, measured_matches: 0, kills: 0 }] }),
    ).toBeNull()
  })
})

describe('TimeseriesObjectiveKillsTrend', () => {
  it('titre neutre et sans personne, aide (i), graphique', async () => {
    renderWithProviders(<TimeseriesObjectiveKillsTrend series={SERIE} locale="fr" />)
    expect(screen.getByText('Éliminations liées à l’objectif, par match à objectif')).toBeInTheDocument()
    expect(await screen.findByTestId('echarts-mock')).toBeInTheDocument()
  })

  it('sans valeur : la carte garde son titre et le dit dans un bloc en pointillé', () => {
    const { container } = renderWithProviders(<TimeseriesObjectiveKillsTrend series={null} locale="fr" />)
    expect(screen.getByText('Éliminations liées à l’objectif, par match à objectif')).toBeInTheDocument()
    expect(screen.getByText('Aucune élimination liée à l’objectif mesurée sur ce périmètre.')).toBeInTheDocument()
    expect(container.querySelector('.border-dashed')).not.toBeNull()
    expect(screen.queryByTestId('echarts-mock')).toBeNull()
  })

  it('en anglais, les textes sont traduits', () => {
    renderWithProviders(<TimeseriesObjectiveKillsTrend series={null} locale="en" />)
    expect(screen.getByText('Objective kills per objective match')).toBeInTheDocument()
    expect(screen.getByText('No objective kills measured in this scope.')).toBeInTheDocument()
  })
})
