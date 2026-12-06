/**
 * Tests — logique de la carte « MVP / LVP au fil du match » : cases par joueur et par tranche, temps par
 * rôle, repères de phase, ordre des joueurs (celui du tableau des scores) et états sans rôle.
 */
import { describe, expect, it } from 'vitest'

import type { MatchRoleTimeline, MatchScoreboardRow } from '@/lib/api/types'

import { buildRoleTimelineModel, phaseOfSlice } from './matchRoleTimeline.logic'

const SLICE_MS = 30_000

function board(xuid: string, extra: Partial<MatchScoreboardRow> = {}): MatchScoreboardRow {
  return { xuid, gamertag: `GT-${xuid}`, is_me: false, ...extra }
}

/** `n` tranches de 30 s ; `roles[i]` = [mvp, lvp] de la tranche i. */
function slices(roles: ReadonlyArray<readonly [string | undefined, string | undefined]>) {
  return roles.map(([mvp, lvp], i) => ({
    start_ms: i * SLICE_MS,
    end_ms: (i + 1) * SLICE_MS,
    mvp_xuid: mvp,
    lvp_xuid: lvp,
  }))
}

function measured(over: Partial<MatchRoleTimeline> = {}): MatchRoleTimeline {
  return {
    status: 'measured',
    slice_ms: SLICE_MS,
    estimated: false,
    slices: slices([
      ['a', 'c'],
      ['a', 'c'],
      ['b', 'c'],
      ['b', 'a'],
      ['b', 'a'],
      ['a', 'c'],
    ]),
    players: [
      { xuid: 'a', mvp_ms: 90_000, lvp_ms: 60_000, ranked_ms: 180_000, joined_ms: 0 },
      { xuid: 'b', mvp_ms: 90_000, lvp_ms: 0, ranked_ms: 180_000, joined_ms: 0 },
      { xuid: 'c', mvp_ms: 0, lvp_ms: 90_000, ranked_ms: 180_000, joined_ms: 0 },
    ],
    ...over,
  }
}

const SCOREBOARD = [board('a', { is_me: true }), board('b'), board('c', { is_bot: true })]

describe('buildRoleTimelineModel — présence de la carte', () => {
  it('rend null sans bloc : le titre n’a pas la mesure, la carte est absente', () => {
    expect(buildRoleTimelineModel(undefined, SCOREBOARD)).toBeNull()
  })

  it('rend l’état « sans film » quand le serveur n’a aucune mesure rangée', () => {
    expect(buildRoleTimelineModel({ status: 'no_film' }, SCOREBOARD)).toEqual({
      kind: 'empty',
      reason: 'no_film',
    })
  })

  it('rend l’état « mesure impossible » quand le film ne la permet pas', () => {
    expect(buildRoleTimelineModel({ status: 'unmeasured' }, SCOREBOARD)).toEqual({
      kind: 'empty',
      reason: 'unmeasured',
    })
  })

  it('un bloc mesuré sans tranche ni joueur n’est pas une grille vide : état « mesure impossible »', () => {
    expect(buildRoleTimelineModel(measured({ slices: [], players: [] }), SCOREBOARD)).toEqual({
      kind: 'empty',
      reason: 'unmeasured',
    })
  })
})

describe('buildRoleTimelineModel — cases', () => {
  it('une case par tranche et par joueur, au rôle tenu à la fin de la tranche', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    const roles = (xuid: string) => model.rows.find((r) => r.xuid === xuid)!.cells.map((c) => c.role)
    expect(roles('a')).toEqual(['mvp', 'mvp', 'none', 'lvp', 'lvp', 'mvp'])
    expect(roles('b')).toEqual(['none', 'none', 'mvp', 'mvp', 'mvp', 'none'])
    expect(roles('c')).toEqual(['lvp', 'lvp', 'lvp', 'none', 'none', 'lvp'])
  })

  it('une case garde ses bornes, pour son nom accessible', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    const cell = model.rows[0]!.cells[2]!
    expect([cell.startMs, cell.endMs]).toEqual([60_000, 90_000])
  })

  it('les cases d’avant l’arrivée d’un joueur sont vides, pas « aucun des deux »', () => {
    const late = measured({
      players: [
        { xuid: 'a', mvp_ms: 90_000, lvp_ms: 60_000, ranked_ms: 180_000, joined_ms: 0 },
        { xuid: 'b', mvp_ms: 90_000, lvp_ms: 0, ranked_ms: 120_000, joined_ms: 60_000 },
        { xuid: 'c', mvp_ms: 0, lvp_ms: 90_000, ranked_ms: 180_000, joined_ms: 0 },
      ],
    })
    const model = buildRoleTimelineModel(late, SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    const b = model.rows.find((r) => r.xuid === 'b')!
    expect(b.cells.map((c) => c.role)).toEqual([null, null, 'mvp', 'mvp', 'mvp', 'none'])
  })

  it('un joueur qui n’a le rôle dans aucune tranche reste « aucun des deux » partout', () => {
    const model = buildRoleTimelineModel(
      measured({
        slices: slices([
          ['a', 'c'],
          ['a', 'c'],
        ]),
        players: [
          { xuid: 'a', mvp_ms: 60_000, lvp_ms: 0, ranked_ms: 60_000, joined_ms: 0 },
          { xuid: 'b', mvp_ms: 0, lvp_ms: 0, ranked_ms: 60_000, joined_ms: 0 },
          { xuid: 'c', mvp_ms: 0, lvp_ms: 60_000, ranked_ms: 60_000, joined_ms: 0 },
        ],
      }),
      SCOREBOARD,
    )
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows.find((r) => r.xuid === 'b')!.cells.map((c) => c.role)).toEqual(['none', 'none'])
  })
})

describe('buildRoleTimelineModel — totaux', () => {
  it('lit les temps du serveur, en secondes, et déduit « aucun des deux » du temps classé', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows.find((r) => r.xuid === 'a')!.totals).toEqual({ mvp: 90, lvp: 60, none: 30 })
    expect(model.rows.find((r) => r.xuid === 'b')!.totals).toEqual({ mvp: 90, lvp: 0, none: 90 })
  })

  it('MVP + LVP + aucun = temps classé, pour chaque joueur', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    for (const r of model.rows) {
      expect(r.totals.mvp + r.totals.lvp + r.totals.none).toBe(180)
    }
  })

  it('ne rend jamais un « aucun des deux » négatif si le serveur sert des temps incohérents', () => {
    const model = buildRoleTimelineModel(
      measured({
        players: [{ xuid: 'a', mvp_ms: 100_000, lvp_ms: 90_000, ranked_ms: 120_000, joined_ms: 0 }],
      }),
      SCOREBOARD,
    )
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows[0]!.totals.none).toBe(0)
  })
})

describe('buildRoleTimelineModel — ordre des joueurs', () => {
  it('suit le tableau des scores, équipes rangées comme lui, bots compris', () => {
    const scoreboard = [
      board('x', { team_side: '1' }),
      board('y', { team_side: '0' }),
      board('z', { team_side: '0', is_bot: true }),
      board('w', { team_side: '1' }),
    ]
    const model = buildRoleTimelineModel(
      measured({
        slices: slices([['x', 'z']]),
        players: ['w', 'z', 'x', 'y'].map((xuid) => ({
          xuid,
          mvp_ms: 0,
          lvp_ms: 0,
          ranked_ms: 30_000,
          joined_ms: 0,
        })),
      }),
      scoreboard,
    )
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows.map((r) => r.xuid)).toEqual(['y', 'z', 'x', 'w'])
    expect(model.rows.map((r) => r.isBot)).toEqual([false, true, false, false])
  })

  it('porte le gamertag du tableau des scores et marque le joueur de la page', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows.map((r) => r.gamertag)).toEqual(['GT-a', 'GT-b', 'GT-c'])
    expect(model.rows.map((r) => r.isMe)).toEqual([true, false, false])
  })

  it('écarte un joueur mesuré que le tableau des scores ne nomme pas', () => {
    const model = buildRoleTimelineModel(measured(), [board('a'), board('b')])
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.rows.map((r) => r.xuid)).toEqual(['a', 'b'])
  })
})

describe('phases du match', () => {
  it('découpe les tranches en trois tiers : début, milieu, fin', () => {
    expect([0, 1, 2, 3, 4, 5].map((i) => phaseOfSlice(i, 6))).toEqual([0, 0, 1, 1, 2, 2])
  })

  it('range les tranches en trop dans le milieu puis la fin, sans en perdre', () => {
    const phases = Array.from({ length: 8 }, (_, i) => phaseOfSlice(i, 8))
    expect(phases).toEqual([0, 0, 0, 1, 1, 1, 2, 2])
  })

  it('compte les cases de chaque phase, pour les repères Début, Milieu, Fin', () => {
    const model = buildRoleTimelineModel(measured(), SCOREBOARD)
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.phaseCounts).toEqual([2, 2, 2])
    expect(model.rows[0]!.cells.map((c) => c.phase)).toEqual([0, 0, 1, 1, 2, 2])
  })

  it('un match d’une seule tranche n’a que la phase de début', () => {
    const model = buildRoleTimelineModel(
      measured({
        slices: slices([['a', 'c']]),
        players: [{ xuid: 'a', mvp_ms: 30_000, lvp_ms: 0, ranked_ms: 30_000, joined_ms: 0 }],
      }),
      SCOREBOARD,
    )
    if (model?.kind !== 'grid') throw new Error('grille attendue')
    expect(model.phaseCounts).toEqual([1, 0, 0])
  })
})

describe('buildRoleTimelineModel — estimation', () => {
  it('reporte le drapeau « estimé » du serveur', () => {
    const a = buildRoleTimelineModel(measured({ estimated: true }), SCOREBOARD)
    const b = buildRoleTimelineModel(measured({ estimated: false }), SCOREBOARD)
    expect(a?.kind === 'grid' && a.estimated).toBe(true)
    expect(b?.kind === 'grid' && b.estimated).toBe(false)
  })
})
