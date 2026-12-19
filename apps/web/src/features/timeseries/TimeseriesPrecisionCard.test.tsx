/**
 * Carte « Précision » des Séries : C22 (contexte « N matchs »), C20 (Halo 5 :
 * pas d'axe droit), liste « Arme » et chargement de la série d'une arme.
 */
import { fireEvent, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { FilterContextInput, PrecisionSeries } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

const chartProps = vi.fn()
vi.mock('@/components/charts/PrecisionSeriesChart', () => ({
  PrecisionSeriesChart: (props: Record<string, unknown>) => {
    chartProps(props)
    return <div data-testid="precision-series-chart" />
  },
}))

const weaponQuery = vi.fn()
vi.mock('./queries', () => ({
  useTimeseriesPrecisionSeries: (...args: unknown[]) => weaponQuery(...args),
}))

import { TimeseriesPrecisionCard } from './TimeseriesPrecisionCard'

const PT = { match_id: 'm', start_time: '2026-10-14T12:00:00Z', map_label: 'Houseki', shots: 100, hits: 40 }
const KNOWN = { head_hits: 10, base_hits: 40 }

function series(o: Partial<PrecisionSeries> = {}): PrecisionSeries {
  return {
    weapons: [
      { weapon_id: '', label: 'Toutes armes', head_state: 'known' },
      { weapon_id: 'br75', label: 'BR75', head_state: 'known' },
    ],
    roles: ['automatic', 'sniper'],
    selected_weapon_id: '',
    selected_role: '',
    points: [{ ...PT, ...KNOWN }, { ...PT, match_id: 'm2', ...KNOWN }, { ...PT, match_id: 'm3' }],
    ...o,
  }
}

const FILTERS = {} as FilterContextInput

function renderCard(s: PrecisionSeries) {
  return renderWithProviders(<TimeseriesPrecisionCard series={s} playerSlug="p" filters={FILTERS} filterHash="h" />)
}

describe('TimeseriesPrecisionCard', () => {
  beforeEach(() => {
    chartProps.mockClear()
    weaponQuery.mockReset()
    weaponQuery.mockReturnValue({ data: undefined, isError: false, isPlaceholderData: false })
    useAppShellStore.setState({ locale: 'fr' })
  })

  it('C22 : contexte « N matchs » et liste « Arme » dans l’en-tête', () => {
    renderCard(series())
    expect(screen.getByTestId('precision-series-context')).toHaveTextContent('3 matchs')
    const list = screen.getByRole('combobox', { name: 'Arme' })
    expect(Array.from((list as HTMLSelectElement).options).map((o) => o.textContent)).toEqual(['Une arme…', 'BR75'])
    expect(screen.getByTestId('precision-series-chart')).toBeInTheDocument()
  })

  it('C22 en : contexte et liste en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderCard(series())
    expect(screen.getByTestId('precision-series-context')).toHaveTextContent('3 matches')
    expect(screen.getByRole('combobox', { name: 'Weapon' })).toBeInTheDocument()
    expect(chartProps.mock.calls.at(-1)?.[0]).toMatchObject({ labels: { accuracy: 'Accuracy', headShare: 'Head share' } })
  })

  it('le graphique reçoit l’axe droit et la légende « Précision » / « Part des têtes »', () => {
    renderCard(series())
    expect(chartProps.mock.calls.at(-1)?.[0]).toMatchObject({
      headAxis: true,
      labels: { accuracy: 'Précision', headShare: 'Part des têtes' },
    })
  })

  it('choisir une arme charge sa série et affiche ses points', () => {
    weaponQuery.mockImplementation((_s, _f, _h, weaponId: string) => ({
      data: weaponId === 'br75' ? series({ selected_weapon_id: 'br75', points: [{ ...PT, ...KNOWN }] }) : undefined,
      isError: false,
      isPlaceholderData: false,
    }))
    renderCard(series())
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'br75' } })
    expect(weaponQuery).toHaveBeenLastCalledWith('p', FILTERS, 'h', 'br75', '')
    expect(screen.getByTestId('precision-series-context')).toHaveTextContent('1 match')
  })

  it('C18 : arme jamais utilisée, pas de courbe et le texte dédié', () => {
    weaponQuery.mockReturnValue({
      data: series({ selected_weapon_id: 'br75', points: [] }),
      isError: false,
      isPlaceholderData: false,
    })
    renderCard(series())
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'br75' } })
    expect(screen.queryByTestId('precision-series-chart')).toBeNull()
    expect(screen.getByTestId('precision-series-unused')).toHaveTextContent('Arme non utilisée sur la période.')
  })

  it('les puces : « Toutes armes » puis un rôle par puce, la première pressée', () => {
    renderCard(series())
    const group = screen.getByRole('group', { name: 'Rôle' })
    const chips = Array.from(group.querySelectorAll('button'))
    expect(chips.map((b) => b.textContent)).toEqual(['Toutes armes', 'Automatique', 'Sniper'])
    expect(chips.map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false', 'false'])
  })

  it('choisir une puce charge la série du rôle et remet la liste sur « Une arme… »', () => {
    weaponQuery.mockImplementation((_s, _f, _h, _w: string, role: string) => ({
      data: role === 'sniper' ? series({ selected_role: 'sniper', points: [{ ...PT, ...KNOWN }] }) : undefined,
      isError: false,
      isPlaceholderData: false,
    }))
    renderCard(series())
    const list = screen.getByRole('combobox', { name: 'Arme' }) as HTMLSelectElement
    fireEvent.change(list, { target: { value: 'br75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sniper' }))
    expect(weaponQuery).toHaveBeenLastCalledWith('p', FILTERS, 'h', '', 'sniper')
    expect(list.value).toBe('')
    expect(screen.getByRole('button', { name: 'Sniper' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Toutes armes' })).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByTestId('precision-series-context')).toHaveTextContent('1 match')
  })

  it('choisir une arme désélectionne les puces ; « Toutes armes » les remet', () => {
    renderCard(series())
    fireEvent.click(screen.getByRole('button', { name: 'Sniper' }))
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'br75' } })
    expect(weaponQuery).toHaveBeenLastCalledWith('p', FILTERS, 'h', 'br75', '')
    const pressed = screen
      .getByRole('group', { name: 'Rôle' })
      .querySelectorAll('button[aria-pressed="true"]')
    expect(pressed).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: 'Toutes armes' }))
    expect(weaponQuery).toHaveBeenLastCalledWith('p', FILTERS, 'h', '', '')
    expect(screen.getByRole('button', { name: 'Toutes armes' })).toHaveAttribute('aria-pressed', 'true')
  })

  it('rôle sans tir : texte dédié, pas de courbe', () => {
    weaponQuery.mockReturnValue({
      data: series({ selected_role: 'sniper', points: [] }),
      isError: false,
      isPlaceholderData: false,
    })
    renderCard(series())
    fireEvent.click(screen.getByRole('button', { name: 'Sniper' }))
    expect(screen.getByTestId('precision-series-unused')).toHaveTextContent('Aucun tir de ce rôle sur la période.')
  })

  it('C20 Halo 5 : pas d’axe droit', () => {
    renderCard(
      series({
        weapons: [{ weapon_id: '', label: 'Toutes armes', head_state: 'unavailable' }],
        roles: [],
        points: [PT],
      }),
    )
    expect(chartProps.mock.calls.at(-1)?.[0]).toMatchObject({ headAxis: false })
    expect(screen.queryByTestId('precision-series-unused')).toBeNull()
  })

  it('une arme que les filtres ont retirée de la liste retombe sur « Toutes armes »', () => {
    const { rerender } = renderCard(series())
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'br75' } })
    rerender(
      <TimeseriesPrecisionCard
        series={series({ weapons: [{ weapon_id: '', label: 'Toutes armes', head_state: 'known' }] })}
        playerSlug="p"
        filters={FILTERS}
        filterHash="h2"
      />,
    )
    expect(weaponQuery).toHaveBeenLastCalledWith('p', FILTERS, 'h2', '', '')
  })

  it('échec du chargement d’une arme : message, pas de graphique', () => {
    weaponQuery.mockReturnValue({ data: undefined, isError: true, isPlaceholderData: false })
    renderCard(series())
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'br75' } })
    expect(screen.getByTestId('precision-series-error')).toBeInTheDocument()
    expect(screen.queryByTestId('precision-series-chart')).toBeNull()
  })
})
