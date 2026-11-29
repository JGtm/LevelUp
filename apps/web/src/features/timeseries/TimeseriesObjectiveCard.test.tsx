/**
 * TimeseriesObjectiveCard.test — les tuiles du cumul d'objectif (bloc « Objectif » de l'onglet Usages) :
 * une tuile par action qui vaut plus de zéro, aucune rangée sans action ni cumul.
 */
import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { ObjectiveAggregate } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import { TimeseriesObjectiveCard } from './TimeseriesObjectiveCard'

const stats = (extra: Partial<ObjectiveAggregate>): ObjectiveAggregate => extra as ObjectiveAggregate

describe('TimeseriesObjectiveCard', () => {
  it('des actions d’objectif : une tuile par action non nulle', () => {
    renderWithProviders(<TimeseriesObjectiveCard stats={stats({ flag_captures: 3, flag_returns: 0 })} locale="fr" />)
    expect(screen.getByText('Captures de drapeau')).toBeInTheDocument()
    expect(screen.getByText('3')).toBeInTheDocument()
    expect(screen.queryByText('Retours de drapeau')).toBeNull()
  })

  it('aucune action d’objectif ou aucun cumul : la rangée se retire', () => {
    for (const s of [stats({ flag_captures: 0 }), undefined, null]) {
      const { container, unmount } = renderWithProviders(<TimeseriesObjectiveCard stats={s} locale="fr" />)
      expect(container).toBeEmptyDOMElement()
      unmount()
    }
  })

  it('les éliminations liées à l’objectif ont chacune leur tuile, les aides sur le VIP à part', () => {
    renderWithProviders(
      <TimeseriesObjectiveCard
        stats={stats({
          flag_carriers_killed: 12,
          flag_returners_killed: 1,
          zone_offensive_kills: 30,
          zone_defensive_kills: 20,
          skull_carriers_killed: 4,
          vip_assists: 7,
        })}
        locale="fr"
      />,
    )
    for (const [label, value] of [
      ['Porteurs de drapeau éliminés', '12'],
      ['Rapatrieurs éliminés', '1'],
      ['Éliminations en attaque de zone', '30'],
      ['Éliminations en défense de zone', '20'],
      ['Porteurs du crâne éliminés', '4'],
      ['Aides sur le VIP', '7'],
    ]) {
      expect(screen.getByText(label).nextElementSibling).toHaveTextContent(value)
    }
  })

  it('en anglais, les libellés sont traduits', () => {
    renderWithProviders(<TimeseriesObjectiveCard stats={stats({ zone_captures: 2 })} locale="en" />)
    expect(screen.getByText('Zones captured')).toBeInTheDocument()
  })
})
