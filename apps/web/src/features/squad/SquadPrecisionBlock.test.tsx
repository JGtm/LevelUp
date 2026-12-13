/**
 * Rendu du bloc « Précision » d'Escouade (jsdom) : C17 (une ligne par joueur, liste « Arme », lignes
 * grisées), C20 (Halo 5 sans tête) et C22 (contexte de l'en-tête).
 */
import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { SquadPrecision } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import { getSquadText } from './i18n'
import { SquadPrecisionBlock } from './SquadPrecisionBlock'

const head = { state: 'known', head_hits: 26, share: 26 / 91, bar_share: 26 / 91 }
const line = (id: string | undefined, label: string, shots: number, hits: number, state = 'known') => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: state === 'unavailable' ? 'unavailable' : 'unknown' },
  head: state === 'known' ? head : { state },
})
const block = (detail: string, weapons: ReturnType<typeof line>[], state = 'known') => ({
  total: line(undefined, '', 400, 160, state),
  weapons,
  zones_capable: state !== 'unavailable',
  detail,
  match_count: 14,
})

const PRECISION: SquadPrecision = {
  weapons: [{ label: 'Toutes armes' }, { weapon_id: 'br75', label: 'BR75' }, { weapon_id: 'sidekick', label: 'Sidekick' }],
  players: [
    { gamertag: 'Main', match_count: 14, block: block('available', [line('br75', 'BR75', 212, 91), line('sidekick', 'Sidekick', 80, 30)]) },
    { gamertag: 'Zed', match_count: 9, block: block('available', [line('br75', 'BR75', 200, 90)]) },
    { gamertag: 'Inc', match_count: 5, block: block('incomplete', []) },
  ],
}
const ORDER = ['Main', 'Zed', 'Inc']

const renderBlock = (precision: SquadPrecision = PRECISION, locale: 'fr' | 'en' = 'fr') => {
  useAppShellStore.setState({ locale })
  return render(<SquadPrecisionBlock precision={precision} playerOrder={ORDER} locale={locale} t={getSquadText(locale)} />)
}
const rowsOf = () => allRows()
const allRows = () => Array.from(document.querySelectorAll('[data-testid^="precision-row-"]')) as HTMLElement[]

beforeEach(() => {
  act(() => useSquadFilterStore.getState().setPeriod({ start_date: '2026-11-12', end_date: '2026-12-12' }))
})
afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('SquadPrecisionBlock', () => {
  it('C17 : une ligne par joueur dans l\'ordre de l\'escouade, sans ligne « Toutes armes », « 14 matchs » dessous', () => {
    renderBlock()
    const rows = rowsOf()
    expect(allRows().map((r) => r.getAttribute('data-testid'))).toEqual(['precision-row-Main', 'precision-row-Zed', 'precision-row-Inc'])
    expect(rows.map((r) => r.querySelector('[title]')?.textContent)).toEqual(['Main', 'Zed', 'Inc'])
    expect(within(rows[0]).getByText('14 matchs')).toBeTruthy()
    expect(screen.queryByTestId('precision-row-total')).toBeNull()
    // Pas de tri (4.5) : ni liste « Nombre de tirs » ni bouton du sens.
    expect(screen.queryByRole('button', { name: /croissant/i })).toBeNull()
    expect(screen.queryByRole('combobox', { name: /tirs/i })).toBeNull()
  })

  it('C17 : la liste « Arme » (Toutes armes puis les armes) change la ligne de chaque joueur', () => {
    renderBlock()
    const list = screen.getByRole('combobox', { name: 'Arme' }) as HTMLSelectElement
    expect(Array.from(list.options).map((o) => o.textContent)).toEqual(['Toutes armes', 'BR75', 'Sidekick'])
    fireEvent.change(list, { target: { value: 'sidekick' } })
    // 30 touches sur 80 tirs pour Main (au lieu de 160 sur 400 en « Toutes armes »).
    expect(screen.getByTestId('precision-value-Main').textContent).toMatch(/^37,5/)
    expect(screen.getByTestId('precision-row-Zed').getAttribute('data-off')).toBe('weapon_unused')
  })

  it('C17 : joueur sans l\'arme = « arme non utilisée » ; sans film complet = « film incomplet » (lignes sans barre)', () => {
    renderBlock()
    fireEvent.change(screen.getByRole('combobox', { name: 'Arme' }), { target: { value: 'sidekick' } })
    const rows = rowsOf()
    expect(rows[1].textContent).toContain('arme non utilisée')
    expect(rows[2].textContent).toContain('film incomplet')
    expect(screen.queryByTestId('precision-bar-Zed')).toBeNull()
    expect(screen.queryByTestId('precision-bar-Inc')).toBeNull()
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
    expect(screen.queryByTestId('precision-caption-Main')).toBeNull()
    const legend = screen.getByTestId('precision-legend')
    expect(legend.textContent).toContain('Touché')
    expect(legend.textContent).toContain('Manqué')
    expect(legend.textContent).not.toContain('Tête')
    expect(rowsOf()[0].textContent).not.toContain('têtes')
    expect(document.querySelector('[data-segment="head"]')).toBeNull()
  })

  it('anglais : liste « Weapon », « 14 matches », contexte en anglais', () => {
    renderBlock(PRECISION, 'en')
    expect(screen.getByRole('combobox', { name: 'Weapon' })).toBeTruthy()
    expect(within(rowsOf()[0]).getByText('14 matches')).toBeTruthy()
    expect(screen.getByText('From Nov 12, 2026 to Dec 12, 2026')).toBeTruthy()
  })
})

describe('Z22 / Z23 — barre décomposée, pas de silhouette', () => {
  const zoned = (id: string | undefined, label: string, shots: number, hits: number) => ({
    ...line(id, label, shots, hits),
    zones: { state: 'known', hits, head: hits / 2, chest: hits / 4, pelvis: hits / 8, none: hits / 8 },
  })
  const withZones = (hitsA: number): SquadPrecision => ({
    weapons: [{ label: 'Toutes armes' }, { weapon_id: 'br75', label: 'BR75' }],
    players: [
      { gamertag: 'Main', match_count: 14, block: { ...block('available', [zoned('br75', 'BR75', 200, hitsA)]), total: zoned(undefined, '', 400, 160) } },
      { gamertag: 'Zed', match_count: 9, block: { ...block('available', [zoned('br75', 'BR75', 200, 90)]), total: zoned(undefined, '', 400, 160) } },
    ],
  })

  it('zones lues : segments par zone sur chaque joueur, aucune carte ni ligne cliquable', () => {
    renderBlock(withZones(100))
    const kinds = [...screen.getByTestId('precision-bar-Main').querySelectorAll<HTMLElement>('[data-segment]')].map((s) => s.dataset.segment)
    expect(kinds).toEqual(['head', 'chest', 'pelvis', 'left_arm', 'right_arm', 'left_leg', 'right_leg', 'none'])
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
