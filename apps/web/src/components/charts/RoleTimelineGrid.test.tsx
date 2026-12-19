/**
 * RoleTimelineGrid.test.tsx — la grille des rôles par joueur et par tranche : ordre des lignes, une case par
 * tranche au jeton du rôle, case vide avant l'arrivée, noms accessibles, repères de phase, colonne de totaux.
 */
import { describe, expect, it } from 'vitest'
import { render, screen, within } from '@testing-library/react'

import { RoleTimelineGrid, type RoleTimelineGridRow } from './RoleTimelineGrid'

const PHASES = [
  { key: 'start', label: 'Début', count: 2 },
  { key: 'middle', label: 'Milieu', count: 2 },
  { key: 'end', label: 'Fin', count: 2 },
]

function row(key: string, name: string, roles: RoleTimelineGridRow['cells'][number]['role'][]): RoleTimelineGridRow {
  return {
    key,
    name,
    cells: roles.map((role, i) => ({
      key: `${key}:${i}`,
      role,
      phase: Math.floor(i / 2),
      ariaLabel: role ? `${name}, tranche ${i} : ${role}` : undefined,
    })),
    totals: { mvp: '1:00', lvp: '0:30', none: '1:30' },
    totalsAriaLabel: `${name} : MVP 1:00, LVP 0:30, aucun 1:30`,
  }
}

const ROWS = [
  row('a', 'Alpha', ['mvp', 'mvp', 'none', 'lvp', 'none', 'none']),
  row('b', 'Bravo', [null, null, 'mvp', 'none', 'none', 'lvp']),
]

function renderGrid(rows = ROWS) {
  return render(
    <RoleTimelineGrid rows={rows} phases={PHASES} totalsHeader="MVP · LVP · aucun" ariaLabel="Rôles par joueur" />,
  )
}

describe('RoleTimelineGrid', () => {
  it('rend une ligne par joueur, dans l’ordre reçu', () => {
    renderGrid()
    const rows = screen.getAllByTestId('role-grid-row')
    expect(rows.map((r) => within(r).getByTestId('role-grid-name').textContent)).toEqual(['Alpha', 'Bravo'])
  })

  it('rend une case par tranche et par joueur', () => {
    renderGrid()
    for (const r of screen.getAllByTestId('role-grid-row')) {
      expect(within(r).getAllByTestId('role-grid-cell')).toHaveLength(6)
    }
  })

  it('colore chaque case par le jeton de son rôle, sans valeur de couleur codée', () => {
    renderGrid()
    const first = screen.getAllByTestId('role-grid-row')[0]!
    const colors = within(first)
      .getAllByTestId('role-grid-cell')
      .map((c) => c.style.backgroundColor)
    expect(colors).toEqual([
      'var(--ac-outcome-win)',
      'var(--ac-outcome-win)',
      'var(--ac-role-none)',
      'var(--ac-outcome-loss)',
      'var(--ac-role-none)',
      'var(--ac-role-none)',
    ])
  })

  it('laisse vide, sans couleur ni nom, une case d’avant l’arrivée du joueur', () => {
    renderGrid()
    const second = screen.getAllByTestId('role-grid-row')[1]!
    const [c0, c1, c2] = within(second).getAllByTestId('role-grid-cell')
    expect(c0!.style.backgroundColor).toBe('')
    expect(c1!.style.backgroundColor).toBe('')
    expect(c0!.getAttribute('aria-label')).toBeNull()
    expect(c0!.getAttribute('role')).toBeNull()
    expect(c2!.style.backgroundColor).toBe('var(--ac-outcome-win)')
  })

  it('donne à chaque case mesurée son nom accessible', () => {
    renderGrid()
    expect(screen.getByRole('img', { name: 'Alpha, tranche 3 : lvp' })).toBeInTheDocument()
    expect(screen.getAllByRole('img').length).toBe(6 + 4)
  })

  it('pose les trois repères de phase au-dessus des cases, chacun sur ses colonnes', () => {
    renderGrid()
    const marks = screen.getByTestId('role-grid-phases')
    const labels = Array.from(marks.querySelectorAll('[data-testid="role-grid-phase"]'))
    expect(labels.map((l) => l.textContent)).toEqual(['Début', 'Milieu', 'Fin'])
    expect(labels.map((l) => (l as HTMLElement).style.gridColumn)).toEqual(['span 2', 'span 2', 'span 2'])
  })

  it('n’affiche pas un repère de phase sans case', () => {
    render(
      <RoleTimelineGrid
        rows={[row('a', 'Alpha', ['mvp'])]}
        phases={[
          { key: 'start', label: 'Début', count: 1 },
          { key: 'middle', label: 'Milieu', count: 0 },
          { key: 'end', label: 'Fin', count: 0 },
        ]}
        totalsHeader="MVP · LVP · aucun"
        ariaLabel="Rôles par joueur"
      />,
    )
    expect(screen.queryByText('Milieu')).toBeNull()
    expect(screen.getByText('Début')).toBeInTheDocument()
  })

  it('sépare les phases : la première case de la deuxième et de la troisième phase porte un filet', () => {
    renderGrid()
    const first = screen.getAllByTestId('role-grid-row')[0]!
    const cells = within(first).getAllByTestId('role-grid-cell')
    expect(cells.map((c) => c.getAttribute('data-phase-start'))).toEqual([null, null, '', null, '', null])
  })

  it('aligne les totaux à droite : MVP, LVP, aucun, avec leur nom accessible', () => {
    renderGrid()
    const first = screen.getAllByTestId('role-grid-row')[0]!
    const totals = within(first).getByTestId('role-grid-totals')
    expect(totals.textContent).toBe('1:00 · 0:30 · 1:30')
    expect(totals.getAttribute('aria-label')).toBe('Alpha : MVP 1:00, LVP 0:30, aucun 1:30')
    const parts = Array.from(totals.querySelectorAll<HTMLElement>('[data-role]'))
    expect(parts.map((p) => [p.dataset.role, p.style.color])).toEqual([
      ['mvp', 'var(--ac-outcome-win)'],
      ['lvp', 'var(--ac-outcome-loss)'],
    ])
  })

  it('titre la colonne des totaux', () => {
    renderGrid()
    expect(screen.getByTestId('role-grid-totals-header').textContent).toBe('MVP · LVP · aucun')
  })

  it('porte un nom accessible de groupe', () => {
    renderGrid()
    expect(screen.getByRole('group', { name: 'Rôles par joueur' })).toBeInTheDocument()
  })

  it('marque le joueur de la page et les bots sans changer l’ordre', () => {
    renderGrid([
      { ...row('a', 'Alpha', ['mvp']), isMe: true },
      { ...row('b', 'Bravo', ['none']), isBot: true },
    ])
    const rows = screen.getAllByTestId('role-grid-row')
    expect(rows.map((r) => [r.getAttribute('data-me'), r.getAttribute('data-bot')])).toEqual([
      ['true', null],
      [null, 'true'],
    ])
  })
})
