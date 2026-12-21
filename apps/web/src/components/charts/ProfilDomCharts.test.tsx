import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { DivergingBars, DivergingTrack } from './DivergingBars'
import { HistoryLines } from './HistoryLines'
import { historyGeometry } from './historyLinesGeometry'
import { PositionRows } from './PositionRows'
import { RangeBars } from './RangeBars'
import { ReferenceBars } from './ReferenceBars'

describe('PositionRows', () => {
  it('pose le point, l anneau précédent et dit quand une ligne n est pas classée', () => {
    render(
      <PositionRows
        ariaLabel="Positions"
        notRankedText="Non classé"
        rows={[
          { key: 'a', label: 'Combat', position: 60, previous: 40, valueText: '60', tooltip: 'Combat : 60' },
          { key: 'b', label: 'Survie', position: null, previous: null, valueText: '', tooltip: 'Survie : non classé' },
        ]}
      />,
    )
    expect(screen.getByLabelText('Positions')).toBeInTheDocument()
    expect(screen.getByTestId('point-a')).toHaveStyle({ left: '60%' })
    expect(screen.getByTestId('previous-a')).toHaveStyle({ left: '40%' })
    expect(screen.queryByTestId('point-b')).not.toBeInTheDocument()
    expect(screen.getByText('Non classé')).toBeInTheDocument()
    expect(screen.getByTestId('position-a')).toHaveAttribute('aria-label', 'Combat : 60')
  })
})

describe('PositionRows, repères et marque', () => {
  it('pose un repère par membre et la marque en texte', () => {
    render(
      <PositionRows
        ariaLabel="Positions"
        notRankedText="Non classé"
        rows={[
          {
            key: 'a',
            label: 'Tir',
            position: 60,
            previous: null,
            valueText: '60',
            tooltip: 'Tir : 60',
            badge: 'Point fort',
            markers: [{ key: 'm1', position: 80, tooltip: 'Alice : 80', color: 'var(--ac-squad-player-2)' }],
          },
        ]}
      />,
    )
    expect(screen.getByText('Point fort')).toBeInTheDocument()
    expect(screen.getByTestId('marker-a-m1')).toHaveStyle({ left: '80%' })
    expect(screen.getByTestId('marker-a-m1').style.backgroundColor).toBe('var(--ac-squad-player-2)')
    expect(screen.getByTestId('marker-a-m1')).toHaveAttribute('title', 'Alice : 80')
  })
})

describe('ReferenceBars', () => {
  it('écrit la valeur de chaque ligne et nomme chaque piste', () => {
    render(
      <ReferenceBars
        ariaLabel="Valeurs"
        max={10}
        rows={[{ key: 'a', label: 'FDA', value: 5, reference: 4, valueText: '5', tooltip: 'FDA : 5, autres 4' }]}
      />,
    )
    expect(screen.getByLabelText('Valeurs')).toBeInTheDocument()
    expect(screen.getByText('FDA')).toBeInTheDocument()
    expect(screen.getByLabelText('FDA : 5, autres 4')).toBeInTheDocument()
  })

  it('trace un trait vertical par seuil dans l échelle, pas hors échelle', () => {
    render(
      <ReferenceBars
        ariaLabel="Valeurs"
        max={100}
        thresholds={[0, 40, 100, 250]}
        rows={[{ key: 'a', label: 'A', value: 50, valueText: '50', tooltip: 'A : 50' }]}
      />,
    )
    expect(screen.getByTestId('threshold-a-40')).toHaveStyle({ left: '40%' })
    expect(screen.getByTestId('threshold-a-100')).toHaveStyle({ left: '100%' })
    expect(screen.queryByTestId('threshold-a-0')).not.toBeInTheDocument()
    expect(screen.queryByTestId('threshold-a-250')).not.toBeInTheDocument()
  })
})

describe('DivergingBars', () => {
  it('nomme chaque piste et écrit la valeur', () => {
    render(
      <DivergingBars
        ariaLabel="Écarts"
        max={20}
        rows={[
          { key: 'a', label: 'Carte A', value: 12, valueText: '+12', tooltip: 'Carte A : +12', sideText: '30' },
          { key: 'b', label: 'Carte B', value: -8, valueText: '\u22128', tooltip: 'Carte B : \u22128' },
        ]}
      />,
    )
    expect(screen.getByLabelText('Écarts')).toBeInTheDocument()
    expect(screen.getByLabelText('Carte A : +12')).toBeInTheDocument()
    expect(screen.getByLabelText('Carte B : \u22128')).toBeInTheDocument()
  })
  it('DivergingTrack seul porte son nom accessible', () => {
    render(<DivergingTrack value={5} max={10} tooltip="écart" testId="t" />)
    expect(screen.getByLabelText('écart')).toBeInTheDocument()
  })
})

describe('HistoryLines', () => {
  const rows = [
    {
      key: 'a',
      label: 'Tir',
      valueText: '60',
      points: [
        { key: 'p1', x: 0.25, value: 40, tooltip: 'Tranche 1 : 40' },
        { key: 'p2', x: 0.75, value: 60, tooltip: 'Tranche 2 : 60' },
      ],
    },
    { key: 'b', label: 'Survie', valueText: '', points: [] },
  ]

  it('trace une courbe par dimension, nomme chaque tranche et montre le texte vide en pointillé', () => {
    render(<HistoryLines rows={rows} ariaLabel="Évolution" emptyText="Pas assez de matchs" />)
    expect(screen.getByLabelText('Évolution')).toBeInTheDocument()
    expect(screen.getByTestId('history-point-a-p1')).toHaveAttribute('aria-label', 'Tranche 1 : 40')
    expect(screen.getByTestId('history-point-a-p2')).toHaveAttribute('aria-label', 'Tranche 2 : 60')
    expect(screen.getByTestId('history-b')).toHaveTextContent('Pas assez de matchs')
    expect(screen.getByTestId('history-b').querySelector('svg')).toBeNull()
  })
})

describe('historyGeometry', () => {
  it('met 0 en bas et la borne en haut, avec une marge', () => {
    expect(historyGeometry.y(0, 100, 56)).toBe(52)
    expect(historyGeometry.y(100, 100, 56)).toBe(4)
    expect(historyGeometry.y(150, 100, 56)).toBe(4)
    expect(historyGeometry.x(0, 160)).toBe(4)
    expect(historyGeometry.x(1, 160)).toBe(156)
  })
})

describe('RangeBars', () => {
  it('pose l intervalle et la médiane sur l échelle commune', () => {
    render(
      <RangeBars
        ariaLabel="Distances"
        max={40}
        ticks={[
          { value: 0, label: '0 m' },
          { value: 40, label: '40 m' },
        ]}
        rows={[
          { key: 'br', label: 'BR75', low: 10, high: 30, median: 20, valueText: '20 m', sideText: '12 frags', tooltip: 'BR75 : 20 m' },
        ]}
      />,
    )
    expect(screen.getByTestId('range-bar-br')).toHaveStyle({ left: '25%', width: '50%' })
    expect(screen.getByTestId('range-median-br')).toHaveStyle({ left: '50%' })
    expect(screen.getByTestId('range-br')).toHaveAttribute('aria-label', 'BR75 : 20 m')
    expect(screen.getByText('12 frags')).toBeInTheDocument()
    expect(screen.getByText('40 m')).toBeInTheDocument()
  })
})
