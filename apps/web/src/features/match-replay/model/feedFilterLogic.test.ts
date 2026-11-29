/**
 * Tests — feedFilterLogic : les cases du fil ne portent que sur la liste AFFICHÉE.
 *
 * Ce qu'ils protègent : les catégories de chaque forme de ligne, la règle « une ligne se montre dès qu'une de ses
 * catégories est cochée », une catégorie sans ligne possible grisée (Objectifs seul, Répliques), et la pureté (le fil entier
 * n'est jamais modifié).
 */
import { describe, expect, it } from 'vitest'

import type { MedalEvent, ReplayFeedEntry, ReplayKill } from './killFeedLogic'
import {
  ALL_FEED_CATEGORIES,
  FEED_CATEGORY_IDS,
  availableFeedCategories,
  categoriesOfEntry,
  countByFeedCategory,
  filterFeedEntries,
  matchesFeedCategories,
  summarizeFeedCategories,
  type FeedCategories,
  type FeedCategoryId,
} from './feedFilterLogic'

function kill(over: Partial<ReplayKill> = {}): ReplayKill {
  return {
    tMs: 0,
    xuid: 'a',
    ally: true,
    teamID: 0,
    weaponKey: '',
    weaponLabel: '',
    weaponImageUrl: '',
    weaponTinted: false,
    assistState: '',
    assistGamertag: '',
    assistTeamID: null,
    killerDamagePct: null,
    assistDamagePct: null,
    victimXuid: 'b',
    victimGamertag: 'B',
    replayMs: 0,
    medals: [],
    ...over,
  } as ReplayKill
}

const MEDAL = { tMs: 0, xuid: 'a', gamertag: 'A', name: 'm', label: 'M', description: '', imageUrl: '' } as MedalEvent

function entry(key: string, over: Partial<ReplayFeedEntry>): ReplayFeedEntry {
  return { key, replayMs: 0, kill: null, medal: null, death: null, ...over }
}

const KILL = entry('k', { kill: kill() })
const KILL_MEDAL = entry('km', { kill: kill({ medals: [MEDAL] }) })
const KILL_ASSIST = entry('ka', { kill: kill({ assistState: 'named', assistGamertag: 'C' }) })
const MEDAL_ALONE = entry('m', { medal: MEDAL })
const DEATH = entry('d', { death: { replayMs: 0, xuid: 'a', kind: '', img: '', tinted: false, proven: false } })
const OBJECTIVE = entry('o', { event: { family: 'objectives', xuid: 'a', stat: 'flag_captures' } })
const PICKUP = entry('p', { event: { family: 'pickups', xuid: 'a', name: 'S7 Sniper', nature: 'power' } })
const VEHICLE = entry('v', { event: { family: 'vehicles', xuid: 'a', name: 'Warthog' } })
const ALL = [KILL, KILL_MEDAL, KILL_ASSIST, MEDAL_ALONE, DEATH, OBJECTIVE, PICKUP, VEHICLE]

/** Les cases : seules celles que l'on nomme sont cochées. */
function only(...ids: FeedCategoryId[]): FeedCategories {
  return Object.fromEntries(FEED_CATEGORY_IDS.map((id) => [id, ids.includes(id)])) as unknown as FeedCategories
}

/** Les cases : toutes cochées sauf celles que l'on nomme. */
function allBut(...ids: FeedCategoryId[]): FeedCategories {
  return { ...ALL_FEED_CATEGORIES, ...Object.fromEntries(ids.map((id) => [id, false])) }
}

const keys = (entries: readonly ReplayFeedEntry[]) => entries.map((e) => e.key)

describe('categoriesOfEntry — les catégories de chaque forme de ligne', () => {
  it("un frag est dans Éliminations ; ses médailles, son assistance nommée et son badge « porteur » l'ajoutent aux leurs", () => {
    expect(categoriesOfEntry(KILL)).toEqual(['kills'])
    expect(categoriesOfEntry(KILL_MEDAL)).toEqual(['kills', 'medals'])
    expect(categoriesOfEntry(KILL_ASSIST)).toEqual(['kills', 'assists'])
    expect(categoriesOfEntry(entry('kc', { kill: kill(), flagCarrierKill: true }))).toEqual(['kills', 'objectives'])
  })

  it('une médaille seule est dans Médailles, une mort sans tueur suit les Éliminations', () => {
    expect(categoriesOfEntry(MEDAL_ALONE)).toEqual(['medals'])
    expect(categoriesOfEntry(DEATH)).toEqual(['kills'])
  })

  it('une ligne d’événement est dans sa famille : Objectifs (manche, crâne, colline comprises), Armes et bonus, Véhicules', () => {
    expect(categoriesOfEntry(OBJECTIVE)).toEqual(['objectives'])
    expect(categoriesOfEntry(PICKUP)).toEqual(['pickups'])
    expect(categoriesOfEntry(VEHICLE)).toEqual(['vehicles'])
    const round = entry('r', { event: { family: 'objectives', kind: 'roundEnd', index: 1, scores: [] } })
    const skull = entry('s', { event: { family: 'objectives', kind: 'skull', xuid: 'a', change: 'taken' } })
    const hill = entry('h', { event: { family: 'objectives', kind: 'hill', teamId: 0 } })
    for (const e of [round, skull, hill]) expect(categoriesOfEntry(e)).toEqual(['objectives'])
  })
})

describe('matchesFeedCategories — une ligne se montre dès qu’une de ses catégories est cochée', () => {
  it('toutes cochées : chaque forme de ligne passe', () => {
    expect(ALL.every((e) => matchesFeedCategories(e, ALL_FEED_CATEGORIES))).toBe(true)
  })

  it('aucune cochée : rien ne passe', () => {
    expect(ALL.some((e) => matchesFeedCategories(e, only()))).toBe(false)
  })

  it('une seule case isole sa famille (Éliminations, Armes et bonus, Véhicules, Objectifs)', () => {
    expect(keys(filterFeedEntries(ALL, only('kills')))).toEqual(['k', 'km', 'ka', 'd'])
    expect(keys(filterFeedEntries(ALL, only('pickups')))).toEqual(['p'])
    expect(keys(filterFeedEntries(ALL, only('vehicles')))).toEqual(['v'])
    expect(keys(filterFeedEntries(ALL, only('objectives')))).toEqual(['o'])
  })

  it('Médailles isole les médailles seules et les frags qui en portent ; Assistances, les frags à assistance nommée', () => {
    expect(keys(filterFeedEntries(ALL, only('medals')))).toEqual(['km', 'm'])
    expect(keys(filterFeedEntries(ALL, only('assists')))).toEqual(['ka'])
  })

  it('tout sauf une catégorie : on décoche Armes et bonus, il reste tout le reste', () => {
    expect(keys(filterFeedEntries(ALL, allBut('pickups')))).toEqual(keys(ALL).filter((k) => k !== 'p'))
  })

  it('plusieurs catégories à la fois : tout sauf Armes et bonus et Véhicules', () => {
    expect(keys(filterFeedEntries(ALL, allBut('pickups', 'vehicles')))).toEqual(keys(ALL).filter((k) => k !== 'p' && k !== 'v'))
  })

  it('le badge « porteur » garde le frag dans Objectifs : la ligne repliée ne disparaît pas de la case', () => {
    const carrier = entry('kc', { kill: kill(), flagCarrierKill: true })
    expect(matchesFeedCategories(carrier, only('objectives'))).toBe(true)
    expect(matchesFeedCategories(KILL, only('objectives'))).toBe(false)
  })
})

describe('availableFeedCategories — les cases proposées au menu', () => {
  it('toutes les cases sont là, dans l’ordre du menu, avec leur nombre de lignes dans tout le match', () => {
    const options = availableFeedCategories(ALL)
    expect(options.map((o) => o.id)).toEqual([...FEED_CATEGORY_IDS])
    expect(Object.fromEntries(options.map((o) => [o.id, o.count]))).toEqual({
      kills: 4, objectives: 1, pickups: 1, vehicles: 1, medals: 2, assists: 1, replies: 0,
    })
    expect(countByFeedCategory([]).kills).toBe(0)
  })

  it('Objectifs reste là, grisé, sur un match sans ligne d’objectif ; Répliques de même sans réplique', () => {
    const options = availableFeedCategories([KILL, KILL_MEDAL, DEATH, PICKUP])
    expect(options.find((o) => o.id === 'objectives')?.available).toBe(false)
    expect(options.find((o) => o.id === 'replies')?.available).toBe(false)
    for (const id of ['kills', 'pickups', 'vehicles', 'medals', 'assists'] as const) {
      expect(options.find((o) => o.id === id)?.available).toBe(true)
    }
  })

  it('un match dont le seul objectif est un badge « porteur » propose quand même Objectifs', () => {
    const carrier = entry('kc', { kill: kill(), flagCarrierKill: true })
    expect(availableFeedCategories([carrier]).find((o) => o.id === 'objectives')?.available).toBe(true)
  })
})

describe('summarizeFeedCategories — ce que dit le titre', () => {
  const options = availableFeedCategories(ALL)

  it('Tout quand toutes les cases proposées sont cochées, même si une case grisée ne l’est pas', () => {
    expect(summarizeFeedCategories(options, ALL_FEED_CATEGORIES)).toEqual({ kind: 'all' })
    expect(summarizeFeedCategories(options, allBut('replies'))).toEqual({ kind: 'all' })
  })

  it('Aucune quand aucune case proposée n’est cochée', () => {
    expect(summarizeFeedCategories(options, only())).toEqual({ kind: 'none' })
    expect(summarizeFeedCategories(options, only('replies'))).toEqual({ kind: 'none' })
  })

  it('n sur m sinon, sur les cases proposées seulement', () => {
    expect(summarizeFeedCategories(options, allBut('pickups', 'vehicles'))).toEqual({ kind: 'some', on: 4, total: 6 })
  })
})

describe('filterFeedEntries — le fil entier reste entier', () => {
  it('ne modifie pas la liste reçue et rend une liste neuve', () => {
    const feed = Object.freeze([...ALL]) as ReplayFeedEntry[]
    const out = filterFeedEntries(feed, only('kills'))
    expect(out).not.toBe(feed)
    expect(feed).toHaveLength(ALL.length)
    expect(filterFeedEntries(feed, ALL_FEED_CATEGORIES)).toEqual(feed)
  })
})
