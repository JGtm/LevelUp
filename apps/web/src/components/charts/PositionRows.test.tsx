import { describe, expect, it } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import { PositionRows, type PositionRowData } from './PositionRows'

const row = (over: Partial<PositionRowData>): PositionRowData => ({
  key: 'a',
  label: 'Tir',
  position: 60,
  previous: null,
  valueText: '60',
  tooltip: 'Tir : 60',
  ...over,
})

describe('PositionRows', () => {
  it('une ligne non classée dit « pas assez de matchs » sur sa piste, pas dans la colonne de valeur', () => {
    render(<PositionRows rows={[row({ position: null, valueText: '' })]} ariaLabel="Positions" notRankedText="Pas assez de matchs" />)
    const track = screen.getByTestId('position-a')
    expect(within(track).getByText('Pas assez de matchs')).toBeInTheDocument()
    expect(screen.getAllByText('Pas assez de matchs')).toHaveLength(1)
    expect(screen.queryByTestId('point-a')).not.toBeInTheDocument()
  })

  it('une ligne classée écrit sa valeur à droite et rien sur la piste', () => {
    render(<PositionRows rows={[row({})]} ariaLabel="Positions" notRankedText="Pas assez de matchs" />)
    expect(screen.getByText('60')).toBeInTheDocument()
    expect(screen.queryByTestId('not-ranked-a')).not.toBeInTheDocument()
  })
})
