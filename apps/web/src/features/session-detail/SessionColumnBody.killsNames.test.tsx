/**
 * SessionColumnBody.killsNames.test.tsx — « Éliminations liées à l'objectif » d'une colonne de session sans lecture de
 * film : chaque joueur garde SON nom, lu dans l'escouade du bloc d'objectif, et non le nom du joueur principal.
 */
import { describe, expect, it, vi } from 'vitest'
import { screen, within } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { SquadFormesBlock } from '@/lib/api/types'

import { SessionColumnBody } from './SessionColumnBody'
import { sessionSolo } from './sessionEmprise.fixtures'

vi.mock('echarts-for-react', () => ({ default: () => null }))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, useParams: () => ({ playerSlug: 'moi' }), useSearch: () => ({}), useNavigate: () => vi.fn() }
})

const FORMES = {
  available: true,
  matches_total: 2,
  matches_measured: 0,
  main_xuid: 'moi',
  squad: [
    { xuid: 'moi', gamertag: 'Alpha' },
    { xuid: 'cop', gamertag: 'Bravo' },
  ],
  matches: [],
  objective_kills: [
    { xuid: 'moi', totals: {}, measured_matches: 1, kills: 4, per_match: 4, matches: [{ match_id: 'm1', kills: 4, start_time: '2026-11-01T19:00:00Z' }] },
    { xuid: 'cop', totals: {}, measured_matches: 1, kills: 7, per_match: 7, matches: [{ match_id: 'm1', kills: 7, start_time: '2026-11-01T19:00:00Z' }] },
  ],
} as unknown as SquadFormesBlock

describe('SessionColumnBody — noms des éliminations d’objectif sans film', () => {
  it('deux joueurs sans lecture de film : chacun son gamertag, jamais celui du joueur principal pour les deux', () => {
    renderWithProviders(
      <SessionColumnBody blocks={{ ...sessionSolo(), emprise: null, formes: FORMES }} playerSlug="moi" compact />,
    )
    const compact = within(screen.getByTestId('objective-kills')).getByTestId('objective-kills-compact')
    expect(within(compact).getByText('Alpha')).toBeInTheDocument()
    expect(within(compact).getByText('Bravo')).toBeInTheDocument()
  })
})
