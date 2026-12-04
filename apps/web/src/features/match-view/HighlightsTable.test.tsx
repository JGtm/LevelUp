/**
 * HighlightsTable — l'emplacement des colonnes ajoutées par un autre lot (case, état du clip, « Ignorer ») : elles se
 * posent sans refaire le tableau, et ne se trient pas. Le tableau seul ne pose rien pour elles.
 */
import { screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/highlights/useInstantLabels', async () => (await import('@/test/instantLabelsMock')).instantLabelsMock)

vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  Link: ({ children }: { children?: React.ReactNode }) => <a href="#rejeu">{children}</a>,
}))

import type { HighlightMoment } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import { HighlightsTable } from './HighlightsTable'
import { INSTANT_COLUMN_IDS } from '@/lib/highlights/instantColumns'

import type { HighlightExtraColumn } from './highlightsTable.logic'

const MOMENT: HighlightMoment = {
  id: 'a',
  rank: 1,
  kind: 'series',
  kind_label: 'Série',
  score: 3,
  xuid: '1',
  gamertag: 'Alice',
  start_replay_ms: 40_000,
  end_replay_ms: 48_000,
  start_match_ms: 32_000,
}

function monter(extraColumns?: readonly HighlightExtraColumn[]) {
  renderWithProviders(
    <HighlightsTable
      moments={[MOMENT]}
      playerSlug="jgtm"
      matchId="m1"
      replayAvailable={false}
      replay3d={false}
      locale="fr"
      extraColumns={extraColumns}
    />,
  )
  return screen.getByRole('table')
}

describe('HighlightsTable — colonnes ajoutées', () => {
  it('sans colonne ajoutée : les cinq colonnes de base, puis les colonnes « à l’instant »', () => {
    const table = monter()
    expect(within(table).getAllByRole('columnheader')).toHaveLength(5 + INSTANT_COLUMN_IDS.length)
  })

  it('une colonne en tête et une après « Type » : en-tête et cellule à leur place, la cellule reçoit le moment', () => {
    const cell = vi.fn((m: HighlightMoment) => `etat-${m.id}`)
    const table = monter([
      { id: 'case', after: 'start', header: 'Case', cell: () => 'coche' },
      { id: 'etat', after: 'kind', header: 'Etat', cell },
    ])
    const entetes = within(table).getAllByRole('columnheader').map((h) => h.textContent?.replace(/[▲▼]/g, '').trim())
    expect(entetes.slice(0, 7)).toEqual(['Case', 'Rejeu', 'Moment', 'Type', 'Etat', 'Joueur', 'Clip'])
    const cellules = within(within(table).getAllByRole('row')[1]).getAllByRole('cell').map((c) => c.textContent)
    expect(cellules.slice(0, 7)).toEqual(['coche', '', '0:32', 'Série', 'etat-a', 'Alice', '8 s'])
  })

  it('l’en-tête d’une colonne ajoutée n’est pas un bouton de tri', () => {
    const table = monter([{ id: 'etat', after: 'clip', header: 'Etat', cell: () => '' }])
    expect(within(table).queryByRole('button', { name: 'Etat' })).not.toBeInTheDocument()
  })
})

describe('HighlightsTable — colonnes « à l’instant »', () => {
  const instant: HighlightMoment = {
    ...MOMENT,
    instant: {
      score_own: 30, score_opponent: 25, dominance: 'opponent', alive_own: 4, alive_opponent: 3, time_left_s: 523,
      kills: 7, deaths: 2, assists: 4, fda: 7 + 4 / 3 - 2, streak: 3,
    },
  }

  it('l’en-tête dit « à l’instant » et la ligne porte score, dominance, F, D, A et FDA au format de l’Explorer', () => {
    renderWithProviders(
      <HighlightsTable
        moments={[instant]}
        playerSlug="jgtm"
        matchId="m1"
        replayAvailable={false}
        replay3d={false}
        locale="fr"
      />,
    )
    const table = screen.getByRole('table')
    const entetes = within(table).getAllByRole('columnheader').map((h) => h.textContent)
    expect(entetes.slice(5)).toEqual([
      'Score à l’instant', 'Écart à l’instant', 'Dominance à l’instant', 'En vie à l’instant', 'Temps restant à l’instant',
      'F à l’instant', 'D à l’instant', 'A à l’instant', 'FDA à l’instant', 'Série à l’instant',
    ])
    const cellules = within(within(table).getAllByRole('row')[1]).getAllByRole('cell').map((c) => c.textContent)
    expect(cellules.slice(5)).toEqual(['30-25', '+5', 'Adverse', '4 v 3', '8:43', '7', '2', '4', '6.33', '3'])
  })

  it('une valeur non lue s’écrit « - »', () => {
    const table = monter()
    const cellules = within(within(table).getAllByRole('row')[1]).getAllByRole('cell').map((c) => c.textContent)
    expect(cellules.slice(5)).toEqual(['-', '-', '-', '-', '-', '-', '-', '-', '-', '-'])
  })
})

describe('HighlightsTable — durée de la colonne « Clip »', () => {
  function duree(startMs: number, endMs: number) {
    renderWithProviders(
      <HighlightsTable
        moments={[{ ...MOMENT, start_replay_ms: startMs, end_replay_ms: endMs }]}
        playerSlug="jgtm"
        matchId="m1"
        replayAvailable={false}
        replay3d={false}
        locale="fr"
      />,
    )
    const cellules = within(within(screen.getByRole('table')).getAllByRole('row')[1]).getAllByRole('cell')
    return cellules[4].textContent
  }

  it('un moment de 5 s affiche 8 s, la durée du clip que la page de rendu produira', () => {
    expect(duree(40_000, 45_000)).toBe('8 s')
  })

  it('un moment de 30 s affiche 20 s', () => {
    expect(duree(40_000, 70_000)).toBe('20 s')
  })
})
