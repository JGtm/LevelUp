/**
 * ObjectiveKillsCard.test — « Éliminations liées à l'objectif, par match à objectif » (Escouade, Sessions) :
 * le modèle range les valeurs du serveur sur l'axe des matchs mesurés ; la carte garde son titre et un état
 * vide en pointillé sans match mesuré ; la vue compacte ne montre que la valeur normalisée.
 */
import { screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { SquadFormesBlock } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import { buildObjectiveKillsOption, killsPlayerToken } from './objectiveKillsChart'
import { buildObjectiveKillsModel, hasObjectiveKills } from './objectiveKills.logic'
import { ObjectiveKillsCard } from './ObjectiveKillsCard'
import { OBJECTIVE_KILLS_TEXT } from './objectiveKillsText'

vi.mock('echarts-for-react', () => ({
  default: () => <div data-testid="echarts-mock" />,
}))

const TOTALS = { flag_carriers_killed: 4, zone_offensive_kills: 2, vip_assists: 3 }

const BLOCK = {
  available: true,
  matches_total: 4,
  matches_measured: 4,
  main_xuid: 'moi',
  squad: [
    { xuid: 'moi', gamertag: 'Alpha' },
    { xuid: 'cop', gamertag: 'Bravo' },
  ],
  matches: [
    { match_id: 'm1', start_time: '2026-11-01T19:00:00Z', mode_label: 'Drapeau' },
    { match_id: 'm2', start_time: '2026-11-01T19:10:00Z', mode_label: 'VIP' },
    { match_id: 'm3', start_time: '2026-11-01T19:20:00Z', mode_label: 'Bases' },
  ],
  objective_kills: [
    {
      xuid: 'moi', totals: TOTALS, measured_matches: 2, kills: 6, per_match: 3,
      matches: [
        { match_id: 'm1', kills: 4, start_time: '2026-11-01T19:00:00Z', mode_label: 'Drapeau' },
        { match_id: 'm3', kills: 2, start_time: '2026-11-01T19:20:00Z', mode_label: 'Bases' },
      ],
    },
    {
      xuid: 'cop', totals: { flag_carriers_killed: 7 }, measured_matches: 1, kills: 7, per_match: 7,
      matches: [{ match_id: 'm1', kills: 7, start_time: '2026-11-01T19:00:00Z', mode_label: 'Drapeau' }],
    },
  ],
} as unknown as SquadFormesBlock

const SOLO = { ...BLOCK, squad: [{ xuid: 'moi', gamertag: 'Alpha' }], objective_kills: [BLOCK.objective_kills![0]] } as SquadFormesBlock
const name = (x: string) => ({ moi: 'Alpha', cop: 'Bravo' })[x] ?? ''

describe('buildObjectiveKillsModel', () => {
  it('les matchs mesurés seuls forment l’axe ; un joueur sans mesure sur un match n’a pas de barre', () => {
    const m = buildObjectiveKillsModel(BLOCK)!
    expect(m.matches.map((x) => x.matchId)).toEqual(['m1', 'm3'])
    expect(m.players.map((p) => p.values)).toEqual([[4, 2], [7, null]])
  })

  it('l’axe vient des entrées, non de `matches` du bloc : un match mesuré à zéro y figure', () => {
    const zero = {
      ...BLOCK,
      matches: [],
      objective_kills: [
        { xuid: 'moi', totals: {}, measured_matches: 1, kills: 0, per_match: 0, matches: [{ match_id: 'z1', kills: 0, start_time: '2026-11-02T10:00:00Z' }] },
      ],
    } as unknown as SquadFormesBlock
    expect(buildObjectiveKillsModel(zero)!.matches.map((x) => x.matchId)).toEqual(['z1'])
    expect(hasObjectiveKills(zero)).toBe(true)
  })

  it('rien à dire : pas de modèle', () => {
    expect(buildObjectiveKillsModel(undefined)).toBeNull()
    expect(buildObjectiveKillsModel({ ...BLOCK, objective_kills: undefined })).toBeNull()
    expect(buildObjectiveKillsModel({ ...BLOCK, objective_kills: [{ ...BLOCK.objective_kills![0], measured_matches: 0, matches: [] }] })).toBeNull()
  })
})

describe('buildObjectiveKillsOption', () => {
  it('une série de barres par joueur, valeurs du serveur, trou et non zéro', () => {
    const opt = buildObjectiveKillsOption(buildObjectiveKillsModel(BLOCK)!, {
      matchLabel: (i) => `#${i + 1}`, playerName: name, barTip: (m, p, k) => `${m} ${p} ${k}`, axisName: 'K',
    }) as unknown as { series: Array<{ type: string; name: string; data: Array<number | null> }> }
    expect(opt.series.map((s) => [s.type, s.name, s.data])).toEqual([['bar', 'Alpha', [4, 2]], ['bar', 'Bravo', [7, null]]])
  })

  it('les couleurs de joueur suivent le rang, en cycle de quatre', () => {
    expect(killsPlayerToken(0)).toBe('squad-player-1')
    expect(killsPlayerToken(5)).toBe('squad-player-2')
  })
})

describe('ObjectiveKillsCard', () => {
  it('pleine page : titre, graphique, légende par joueur, valeur par match et tuiles de cumul', async () => {
    renderWithProviders(<ObjectiveKillsCard block={BLOCK} playerName={name} locale="fr" />)
    expect(screen.getByText('Éliminations liées à l’objectif, par match à objectif')).toBeInTheDocument()
    expect(await screen.findByTestId('echarts-mock')).toBeInTheDocument()
    const legende = screen.getByRole('list', { name: 'Éliminations liées à l’objectif, match par match' })
    expect(within(legende).getByText('Alpha')).toBeInTheDocument()
    expect(within(legende).getByText('Bravo')).toBeInTheDocument()
    const totaux = screen.getByTestId('objective-kills-totals')
    expect(totaux).toHaveTextContent('3')
    expect(totaux).toHaveTextContent('2 matchs à objectif')
    // Chaque joueur a ses tuiles : le premier (Alpha) porte 4 porteurs de drapeau, le second (Bravo) 7.
    expect(within(totaux).getAllByText('Porteurs de drapeau éliminés').map((e) => e.nextElementSibling?.textContent)).toEqual(['4', '7'])
    expect(within(totaux).getByText('Aides sur le VIP').nextElementSibling).toHaveTextContent('3') // Bravo n'en a pas : une seule tuile
  })

  it('des matchs à objectif mesurés à zéro : « 0 par match à objectif » avec son dénominateur, pas l’état vide', async () => {
    const zero = {
      ...SOLO,
      matches: [],
      objective_kills: [
        {
          xuid: 'moi', totals: {}, measured_matches: 2, kills: 0, per_match: 0,
          matches: [
            { match_id: 'z1', kills: 0, start_time: '2026-11-02T10:00:00Z' },
            { match_id: 'z2', kills: 0, start_time: '2026-11-02T10:10:00Z' },
          ],
        },
      ],
    } as unknown as SquadFormesBlock
    renderWithProviders(<ObjectiveKillsCard block={zero} playerName={name} locale="fr" />)
    await screen.findByTestId('echarts-mock')
    expect(screen.queryByTestId('objective-kills-empty')).toBeNull()
    const totaux = screen.getByTestId('objective-kills-totals')
    expect(totaux).toHaveTextContent('Par match à objectif')
    expect(totaux).toHaveTextContent('0')
    expect(totaux).toHaveTextContent('2 matchs à objectif')
  })

  it('un joueur seul : pas de légende ni de nom répété', async () => {
    renderWithProviders(<ObjectiveKillsCard block={SOLO} playerName={name} locale="fr" />)
    await screen.findByTestId('echarts-mock')
    expect(screen.queryByRole('list')).toBeNull()
    expect(screen.queryByText('Alpha')).toBeNull()
  })

  it('vue compacte : la valeur normalisée seule, sans graphe ni totaux', () => {
    renderWithProviders(<ObjectiveKillsCard block={SOLO} playerName={name} locale="fr" compact />)
    const c = screen.getByTestId('objective-kills-compact')
    expect(c).toHaveTextContent('Par match à objectif')
    expect(c).toHaveTextContent('3')
    expect(c).toHaveTextContent('2 matchs à objectif')
    expect(screen.queryByTestId('echarts-mock')).toBeNull()
    expect(screen.queryByTestId('objective-kills-totals')).toBeNull()
  })

  it('compacte à plusieurs joueurs : une valeur par joueur, nommé', () => {
    renderWithProviders(<ObjectiveKillsCard block={BLOCK} playerName={name} locale="fr" compact />)
    expect(screen.getByText('Alpha')).toBeInTheDocument()
    expect(screen.getByText('Bravo')).toBeInTheDocument()
  })

  it('sans match mesuré : la carte garde son titre et le dit dans un bloc en pointillé', () => {
    const { container } = renderWithProviders(
      <ObjectiveKillsCard block={{ ...BLOCK, objective_kills: undefined }} playerName={name} locale="fr" />,
    )
    expect(screen.getByText('Éliminations liées à l’objectif, par match à objectif')).toBeInTheDocument()
    expect(screen.getByTestId('objective-kills-empty')).toHaveTextContent('Aucune élimination liée à l’objectif mesurée')
    expect(container.querySelector('.border-dashed')).not.toBeNull()
  })

  it('en anglais, les textes sont traduits', () => {
    renderWithProviders(<ObjectiveKillsCard block={undefined} playerName={name} locale="en" />)
    expect(screen.getByText(OBJECTIVE_KILLS_TEXT.en.title)).toBeInTheDocument()
    expect(screen.getByTestId('objective-kills-empty')).toHaveTextContent('No objective kills measured')
  })
})
