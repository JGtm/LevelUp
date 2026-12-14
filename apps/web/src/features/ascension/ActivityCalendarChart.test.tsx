/**
 * Tests ActivityCalendarChart — construction de la grille 13 semaines × 7 jours (jours vides inclus),
 * rendu DOM (cases carrées, jours vides visibles) et états vide / indisponible.
 */
import { describe, it, expect } from 'vitest'
import { screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { ActivityDay } from './types'
import {
  ActivityCalendarChart,
  ActivityCalendarUnavailable,
  buildCalendarGrid,
  intensityLevel,
} from './ActivityCalendarChart'

describe('buildCalendarGrid — grille complète', () => {
  it('produit toujours 13 semaines x 7 jours, même avec un seul jour joué', () => {
    const grid = buildCalendarGrid('2026-12-14', [{ date: '2026-12-10', count: 3 }])
    expect(grid.weeks).toBe(13)
    expect(grid.cells).toHaveLength(91)
    expect(grid.cells.filter((c) => c.count > 0)).toHaveLength(1)
    expect(grid.cells.filter((c) => c.count === 0)).toHaveLength(90)
    expect(grid.maxCount).toBe(3)
  })

  it('range les colonnes par semaine (lundi en haut) et finit sur la semaine de `until`', () => {
    // 2026-12-14 est un lundi : la dernière colonne commence ce jour-là.
    const grid = buildCalendarGrid('2026-12-14', [])
    expect(grid.cells[0]).toMatchObject({ week: 0, weekday: 0, date: '2026-09-21' })
    const last = grid.cells.filter((c) => c.week === 12)
    expect(last.map((c) => c.weekday)).toEqual([0, 1, 2, 3, 4, 5, 6])
    expect(last[0].date).toBe('2026-12-14')
    expect(last[6].date).toBe('2026-12-20')
    expect(new Set(grid.cells.map((c) => c.date)).size).toBe(91)
  })

  it('un jour joué tombe sur sa case (jour de semaine et semaine)', () => {
    const grid = buildCalendarGrid('2026-12-16', [{ date: '2026-12-09', count: 2 }]) // mercredi précédent
    const cell = grid.cells.find((c) => c.date === '2026-12-09')
    expect(cell).toMatchObject({ week: 11, weekday: 2, count: 2 })
  })

  it('ignore les jours hors des 13 semaines', () => {
    const grid = buildCalendarGrid('2026-12-14', [{ date: '2026-01-02', count: 9 }])
    expect(grid.cells).toHaveLength(91)
    expect(grid.maxCount).toBe(0)
  })
})

describe('intensityLevel', () => {
  it('0 pour un jour vide, 1 à 4 pour un jour joué, le maximum au niveau 4', () => {
    expect(intensityLevel(0, 5)).toBe(0)
    expect(intensityLevel(1, 8)).toBe(1)
    expect(intensityLevel(8, 8)).toBe(4)
    expect(intensityLevel(5, 8)).toBe(3)
  })
})

describe('ActivityCalendarChart — rendu', () => {
  const days: ActivityDay[] = [
    { date: '2026-12-10', count: 2 },
    { date: '2026-12-12', count: 1 },
  ]

  it('dessine 91 cases carrées, jours vides compris, et la légende', () => {
    renderWithProviders(<ActivityCalendarChart bare until="2026-12-14" days={days} />)
    const cells = screen.getAllByTestId(/^activity-cell-/)
    expect(cells).toHaveLength(91)
    for (const c of cells) expect(c.style.aspectRatio).toBe('1 / 1')
    expect(cells.filter((c) => c.getAttribute('data-count') === '0')).toHaveLength(89)
    expect(screen.getByText('Lun')).toBeInTheDocument()
    expect(screen.getByText('Dim')).toBeInTheDocument()
    expect(screen.getByText('Moins')).toBeInTheDocument()
  })

  it('une case vide a le fond discret, une case jouée une teinte propre', () => {
    renderWithProviders(<ActivityCalendarChart bare until="2026-12-14" days={days} />)
    expect(screen.getByTestId('activity-cell-2026-12-01').className).toContain('bg-muted')
    const played = screen.getByTestId('activity-cell-2026-12-10')
    expect(played.className).not.toContain('bg-muted')
    expect(played.style.backgroundColor).not.toBe('')
  })

  it('affiche l\'état vide quand aucun jour joué', async () => {
    renderWithProviders(<ActivityCalendarChart until="2026-12-14" days={[]} />)
    expect(await screen.findByText("Calendrier d'activité")).toBeInTheDocument()
    expect(screen.getByTestId('chart-card-empty').textContent).toContain('Aucun match sur les 90 derniers jours.')
    expect(screen.queryByTestId('activity-calendar-grid')).not.toBeInTheDocument()
  })
})

describe('calendrier d’activité — lecture en échec', () => {
  it('le bloc reste, avec son titre, et dit que le calendrier est indisponible', () => {
    renderWithProviders(<ActivityCalendarUnavailable />)
    const bloc = screen.getByTestId('activity-calendar-unavailable')
    expect(bloc.textContent).toContain("Calendrier d'activité")
    expect(screen.getByRole('alert').textContent).toBe("Calendrier d'activité indisponible.")
  })
})
