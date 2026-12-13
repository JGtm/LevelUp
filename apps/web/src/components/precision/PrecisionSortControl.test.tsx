/**
 * Tests de la commande de tri du bloc « Précision » (C9 du tableau de conformité) : liste et bouton,
 * défaut tirs décroissant, libellés accessibles, focus gardé, « Toutes armes » fixe en tête.
 */
import { act, fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import type { PrecisionBlock as PrecisionBlockData, PrecisionLine } from '@/lib/api/types'
import { PrecisionBlock } from './PrecisionBlock'
import { DEFAULT_PRECISION_SORT, precisionRowsFromBlock, type PrecisionSort } from './precisionBlock.logic'
import { PrecisionSortControl } from './PrecisionSortControl'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const line = (id: string, shots: number, accuracy: number): PrecisionLine => ({
  weapon_id: id,
  label: id,
  shots,
  hits: shots * accuracy,
  accuracy,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
})

const DATA: PrecisionBlockData = {
  total: { label: '', shots: 600, hits: 240, accuracy: 0.4, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons: [line('A', 100, 0.6), line('B', 300, 0.3), line('C', 200, 0.45)],
  zones_capable: true,
  detail: 'available',
  match_count: 3,
}

/** Une page minimale : l'état du tri vit au-dessus du bloc, comme dans Sessions et Synthèse. */
function Page() {
  const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
  const { total, rows } = precisionRowsFromBlock(DATA, sort, useAppShellStore.getState().locale)
  return (
    <PrecisionBlock
      zonesCapable
      total={total}
      rows={rows}
      tools={<PrecisionSortControl value={sort} onChange={setSort} />}
    />
  )
}

const order = () => screen.getAllByTestId(/^precision-row-/).map((r) => r.dataset.testid?.replace('precision-row-', ''))

describe('C9 — tri dans l’en-tête du bloc', () => {
  it('liste « Nombre de tirs » / « Précision » et bouton ; défaut tirs décroissant', () => {
    render(<Page />)
    const select = screen.getByRole('combobox', { name: 'Trier par' }) as HTMLSelectElement
    expect(Array.from(select.options).map((o) => o.textContent)).toEqual(['Nombre de tirs', 'Précision'])
    expect(select.value).toBe('shots')
    const btn = screen.getByRole('button', { name: 'Décroissant, passer en croissant' })
    expect(btn.getAttribute('title')).toBe('Décroissant')
    expect(btn.textContent).toBe('↓')
    expect(order()).toEqual(['total', 'B', 'C', 'A'])
  })

  it('le bouton bascule le sens, « Toutes armes » reste en tête, le focus reste sur le bouton', () => {
    render(<Page />)
    const btn = screen.getByRole('button', { name: 'Décroissant, passer en croissant' })
    btn.focus()
    fireEvent.click(btn)
    expect(order()).toEqual(['total', 'A', 'C', 'B'])
    const after = screen.getByRole('button', { name: 'Croissant, passer en décroissant' })
    expect(after.getAttribute('title')).toBe('Croissant')
    expect(after.textContent).toBe('↑')
    expect(after).toBe(btn)
    expect(document.activeElement).toBe(btn)
  })

  it('la liste range par précision, le focus reste sur la liste', () => {
    render(<Page />)
    const select = screen.getByRole('combobox', { name: 'Trier par' })
    select.focus()
    fireEvent.change(select, { target: { value: 'accuracy' } })
    expect(order()).toEqual(['total', 'A', 'C', 'B'])
    expect(document.activeElement).toBe(select)
  })

  it('contrôlée : rien ne change sans la page', () => {
    const calls: PrecisionSort[] = []
    render(<PrecisionSortControl value={{ key: 'accuracy', dir: 'asc' }} onChange={(s) => calls.push(s)} />)
    fireEvent.click(screen.getByRole('button', { name: 'Croissant, passer en décroissant' }))
    expect(calls).toEqual([{ key: 'accuracy', dir: 'desc' }])
    expect(screen.getByRole('button').textContent).toBe('↑')
  })

  it('en anglais', () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    render(<Page />)
    const select = screen.getByRole('combobox', { name: 'Sort by' }) as HTMLSelectElement
    expect(Array.from(select.options).map((o) => o.textContent)).toEqual(['Number of shots', 'Accuracy'])
    const btn = screen.getByRole('button', { name: 'Descending, switch to ascending' })
    expect(btn.getAttribute('title')).toBe('Descending')
    fireEvent.click(btn)
    expect(screen.getByRole('button', { name: 'Ascending, switch to descending' }).getAttribute('title')).toBe(
      'Ascending',
    )
  })
})
