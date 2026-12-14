/**
 * Rendu du bloc « Précision » d'Escouade (jsdom) : une fiche par joueur (C17), lignes par rôle alignées et dépliées
 * ensemble, une seule légende, tri commun, Halo 5 sans tête (C20) et contexte de l'en-tête (C22).
 */
import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { SquadPrecision } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import { SquadPrecisionBlock } from './SquadPrecisionBlock'

const head = { state: 'known', head_hits: 26, share: 26 / 91 }
const line = (id: string | undefined, label: string, shots: number, hits: number, state = 'known', extra = {}) => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: state === 'unavailable' ? 'unavailable' : 'unknown' },
  head: state === 'known' ? head : { state },
  ...extra,
})
const arm = (id: string, label: string, shots: number, hits: number, weapon_class: string, weapon_role: string) =>
  line(id, label, shots, hits, 'known', { weapon_class, weapon_role })
const block = (detail: string, weapons: ReturnType<typeof line>[], state = 'known') => ({
  total: line(undefined, '', 400, 160, state),
  weapons,
  zones_capable: state !== 'unavailable',
  detail,
  match_count: 14,
})

const PRECISION: SquadPrecision = {
  weapons: [{ label: 'Toutes armes' }],
  players: [
    {
      gamertag: 'Main',
      match_count: 14,
      block: block('available', [
        arm('br75', 'BR75', 212, 91, 'shoulder', 'precision'),
        arm('mk50', 'MK50', 60, 20, 'shoulder', 'precision'),
        arm('sidekick', 'Sidekick', 80, 30, 'sidearm', 'sidearm'),
      ]),
    },
    { gamertag: 'Zed', match_count: 9, block: block('available', [arm('br75', 'BR75', 200, 90, 'shoulder', 'precision')]) },
    { gamertag: 'Inc', match_count: 5, block: block('incomplete', []) },
  ],
}
const ORDER = ['Main', 'Zed', 'Inc']
const inkOf = (p: string) => `var(--ink-${p})`

const renderBlock = (precision: SquadPrecision = PRECISION, locale: 'fr' | 'en' = 'fr') => {
  useAppShellStore.setState({ locale })
  return render(<SquadPrecisionBlock precision={precision} playerOrder={ORDER} inkOf={inkOf} locale={locale} />)
}
const sheet = (gamertag: string) => screen.getByTestId(`squad-precision-sheet-${gamertag}`)
const rowIds = (root: HTMLElement) =>
  [...root.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => n.dataset.testid)

beforeEach(() => {
  act(() => useSquadFilterStore.getState().setPeriod({ start_date: '2026-11-12', end_date: '2026-12-12' }))
})
afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('SquadPrecisionBlock', () => {
  it('C17 : une fiche par joueur dans l’ordre de l’escouade, à l’encre du joueur, « 14 matchs · 400 tirs » sous « Toutes armes »', () => {
    renderBlock()
    const grid = screen.getByTestId('squad-precision-sheets')
    expect([...grid.children].map((c) => (c as HTMLElement).dataset.testid)).toEqual([
      'squad-precision-sheet-Main',
      'squad-precision-sheet-Zed',
      'squad-precision-sheet-Inc',
    ])
    expect((sheet('Main') as HTMLElement).style.borderLeft).toContain('var(--ink-Main)')
    expect(within(sheet('Main')).getByText('Main')).toBeTruthy()
    expect(within(sheet('Main')).getByTestId('precision-row-total').textContent).toMatch(/14 matchs · 400\s+tirs/)
    expect(grid.className).toContain('grid-cols-1')
  })

  it('les lignes sont alignées : mêmes rôles dans chaque fiche, le rôle non utilisé grisé « arme non utilisée »', () => {
    renderBlock()
    expect(rowIds(sheet('Main'))).toEqual(['precision-row-total', 'precision-row-role:precision', 'precision-row-role:sidearm'])
    expect(rowIds(sheet('Zed'))).toEqual(rowIds(sheet('Main')))
    expect(rowIds(sheet('Inc'))).toEqual(rowIds(sheet('Main')))
    expect(within(sheet('Zed')).getByTestId('precision-row-role:sidearm').getAttribute('data-off')).toBe('weapon_unused')
    expect(within(sheet('Inc')).getByTestId('precision-row-role:precision').getAttribute('data-off')).toBe('film_incomplete')
  })

  it('déplier un rôle dans une fiche le déplie dans toutes celles qui l’ont, armes alignées et pastille de classe', () => {
    renderBlock()
    fireEvent.click(within(sheet('Zed')).getByTestId('precision-toggle-role:precision'))
    const expected = ['precision-row-total', 'precision-row-role:precision', 'precision-row-br75', 'precision-row-mk50', 'precision-row-role:sidearm']
    for (const g of ['Main', 'Zed']) {
      expect(within(sheet(g)).getByTestId('precision-toggle-role:precision').getAttribute('aria-expanded')).toBe('true')
      expect(rowIds(sheet(g))).toEqual(expected)
    }
    expect(within(sheet('Zed')).getByTestId('precision-row-mk50').getAttribute('data-off')).toBe('weapon_unused')
    expect(within(within(sheet('Main')).getByTestId('precision-row-mk50')).getByRole('img', { name: "Arme d'épaule" })).toBeTruthy()
    // Un joueur sans film complet n'a pas le rôle : ligne grisée, sans chevron.
    expect(within(sheet('Inc')).queryByTestId('precision-toggle-role:precision')).toBeNull()
  })

  it('une seule légende sous l’ensemble, avec la rangée des classes présentes', () => {
    renderBlock()
    expect(screen.getAllByTestId('precision-legend')).toHaveLength(1)
    expect(screen.queryByTestId('precision-class-legend')).toBeNull()
    fireEvent.click(within(sheet('Main')).getByTestId('precision-toggle-role:precision'))
    const classes = within(screen.getByTestId('precision-class-legend')).getAllByRole('listitem')
    expect(classes.map((c) => c.dataset.classKey)).toEqual(['shoulder'])
  })

  it('un tri commun au-dessus des fiches range les rôles de toutes', () => {
    renderBlock()
    expect(screen.getAllByLabelText('Trier par')).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: /Décroissant, passer en croissant/ }))
    expect(rowIds(sheet('Main'))).toEqual(['precision-row-total', 'precision-row-role:sidearm', 'precision-row-role:precision'])
    expect(rowIds(sheet('Zed'))).toEqual(rowIds(sheet('Main')))
  })

  it('plus de liste « Arme »', () => {
    renderBlock()
    expect(screen.queryByRole('combobox', { name: /Arme|Weapon/ })).toBeNull()
  })

  it('C22 : le contexte est le libellé de la période des filtres', () => {
    renderBlock()
    expect(screen.getByText('Du 12 nov. 2026 au 12 déc. 2026')).toBeTruthy()
  })

  it('C20 : Halo 5, légende Touché / Manqué, aucune part de têtes', () => {
    const h5: SquadPrecision = {
      weapons: [{ label: 'Toutes armes' }],
      players: [{ gamertag: 'Main', match_count: 14, block: block('available', [], 'unavailable') }],
    }
    renderBlock(h5)
    expect(screen.queryByTestId('precision-caption-total')).toBeNull()
    const legend = screen.getByTestId('precision-legend')
    expect(legend.textContent).toContain('Touché')
    expect(legend.textContent).toContain('Manqué')
    expect(legend.textContent).not.toContain('Tête')
    expect(document.querySelector('[data-segment="head"]')).toBeNull()
  })

  it('anglais : « 14 matches », contexte en anglais', () => {
    renderBlock(PRECISION, 'en')
    expect(within(sheet('Main')).getByTestId('precision-row-total').textContent).toMatch(/14 matches/)
    expect(screen.getByText('From Nov 12, 2026 to Dec 12, 2026')).toBeTruthy()
  })
})

describe('Z22 / Z23 — barre décomposée, pas de silhouette', () => {
  const zoned = (id: string | undefined, label: string, shots: number, hits: number) => ({
    ...line(id, label, shots, hits),
    zones: { state: 'known', hits, head: hits / 2, chest: hits / 4, pelvis: hits / 8, none: hits / 8 },
  })

  it('zones lues : segments par zone sur la ligne de tête, aucune carte ni ligne cliquable', () => {
    const p: SquadPrecision = {
      weapons: [{ label: 'Toutes armes' }],
      players: [{ gamertag: 'Main', match_count: 14, block: { ...block('available', []), total: zoned(undefined, '', 400, 160) } }],
    }
    renderBlock(p)
    const kinds = [...screen.getByTestId('precision-bar-total').querySelectorAll<HTMLElement>('[data-segment]')].map((s) => s.dataset.segment)
    expect(kinds).toEqual(['head', 'chest', 'pelvis', 'arms', 'legs', 'none'])
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
    expect(document.querySelectorAll('[aria-pressed]')).toHaveLength(0)
  })

  it('titre sans zones : barre bleue, aucune carte', () => {
    const h5: SquadPrecision = {
      weapons: [{ label: 'Toutes armes' }],
      players: [{ gamertag: 'Main', match_count: 3, block: block('available', [], 'unavailable') }],
    }
    renderBlock(h5)
    expect(document.querySelector('[data-segment="hit"]')).not.toBeNull()
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
  })
})
