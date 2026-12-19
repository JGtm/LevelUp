import { describe, it, expect } from 'vitest'
import {
  buildFriendRows,
  buildFriendScale,
  buildGameModel,
  buildMilestoneRows,
  buildRatingModel,
  buildRecordRows,
  buildStreakRows,
  buildWeeklyPrestige,
  calendarWindow,
  EVENT_KINDS,
  RATING_MARK_SHAPES,
  RATING_MARK_TOKENS,
  filterEvents,
  journalKinds,
  filterForTarget,
  findTargetEvent,
  initialFilter,
  kindLabelKey,
  parseTargetEvent,
  prestigeRatio,
  targetBlock,
  targetFromSearch,
} from './parcours_logic'
import type { AscensionJourneyEvent } from '../types'

const ev = (kind: string, id: string, date = '2026-11-10T00:00:00Z'): AscensionJourneyEvent => ({ kind, id, date, label: `${kind} ${id}` })

describe('adresse et filtre du journal', () => {
  it('lit un genre seul, un genre et un identifiant, ou rien', () => {
    expect(parseTargetEvent(undefined)).toBeNull()
    expect(parseTargetEvent('')).toBeNull()
    expect(parseTargetEvent(':x')).toBeNull()
    expect(parseTargetEvent('record')).toEqual({ kind: 'record', id: null })
    expect(parseTargetEvent('objectif:o1')).toEqual({ kind: 'objectif', id: 'o1' })
    expect(parseTargetEvent('arc:')).toEqual({ kind: 'arc', id: null })
  })

  it('reprend les anciens paramètres de notification', () => {
    expect(targetFromSearch({ selectedObjectiveId: 'o9' })).toEqual({ kind: 'objectif', id: 'o9' })
    expect(targetFromSearch({ selectedChallengeId: 'c1' })).toEqual({ kind: 'defi', id: null })
    expect(targetFromSearch({ evenement: 'arc:a1', selectedObjectiveId: 'o9' })).toEqual({ kind: 'arc', id: 'a1' })
    expect(targetFromSearch({})).toBeNull()
  })

  it('filtre initial : le genre visé sans identifiant, sinon tout', () => {
    expect(initialFilter({ kind: 'record', id: null })).toBe('record')
    expect(initialFilter({ kind: 'record', id: 'r1' })).toBe('all')
    expect(initialFilter({ kind: 'niveau', id: null })).toBe('niveau')
    expect(initialFilter({ kind: 'inconnu', id: null })).toBe('all')
    expect(initialFilter(null)).toBe('all')
  })

  it('filtre les événements et retrouve la ligne ciblée', () => {
    const events = [ev('objectif', 'o1'), ev('record', 'r1'), ev('objectif', 'o2')]
    expect(filterEvents(events, 'objectif').map((e) => e.id)).toEqual(['o1', 'o2'])
    expect(filterEvents(events, 'all')).toHaveLength(3)
    expect(findTargetEvent(events, { kind: 'record', id: 'r1' })?.id).toBe('r1')
    expect(findTargetEvent(events, { kind: 'record', id: 'zz' })).toBeNull()
    expect(findTargetEvent(events, { kind: 'record', id: null })).toBeNull()
  })

  it('la réussite d un objectif d étape d arc se retrouve sous le genre arc, quelle que soit la cible', () => {
    // La notification vise `objectif:<id>` ; le journal range l'étape d'un arc sous le genre `arc`.
    const events = [ev('arc', 'ch-step'), ev('objectif', 'ch-1')]
    expect(findTargetEvent(events, { kind: 'objectif', id: 'ch-step' })?.kind).toBe('arc')
    expect(findTargetEvent(events, { kind: 'objectif', id: 'ch-1' })?.kind).toBe('objectif')
    expect(findTargetEvent(events, { kind: 'record', id: 'ch-step' })).toBeNull()
  })

  it('le filtre suit la cible : genre seul = ce genre, ligne précise = tous les genres', () => {
    expect(filterForTarget({ kind: 'record', id: null })).toBe('record')
    expect(filterForTarget({ kind: 'objectif', id: 'ch-step' })).toBe('all')
    expect(filterForTarget(null)).toBeNull()
  })

  it('le serveur reçoit le genre filtré, rien pour tous les genres', () => {
    expect(journalKinds('all')).toBe('')
    expect(journalKinds('cap')).toBe('cap')
  })

  it('le genre cap est connu du journal', () => {
    expect(EVENT_KINDS).toContain('cap')
    expect(kindLabelKey('cap')).not.toBe(kindLabelKey('objectif'))
  })

  it('chaque genre posé en repère a sa forme et sa couleur', () => {
    const kinds = Object.keys(RATING_MARK_TOKENS)
    expect(Object.keys(RATING_MARK_SHAPES).sort()).toEqual([...kinds].sort())
    expect(new Set(Object.values(RATING_MARK_SHAPES)).size).toBe(kinds.length)
  })

  it('bloc visé : défis du jeu et niveau de prestige', () => {
    expect(targetBlock({ kind: 'defi', id: null }, [])).toBe('game')
    expect(targetBlock({ kind: 'niveau', id: '4' }, [])).toBe('prestige')
    expect(targetBlock({ kind: 'niveau', id: '4' }, [ev('niveau', '4')])).toBeNull()
    expect(targetBlock({ kind: 'objectif', id: 'o1' }, [])).toBeNull()
    expect(targetBlock(null, [])).toBeNull()
  })

  it('un genre inconnu se range avec les objectifs', () => {
    expect(kindLabelKey('inconnu')).toBe(kindLabelKey('objectif'))
  })
})

describe('modèles de la page', () => {
  it('note : pose les repères sur le dernier point qui précède, ignore un événement antérieur', () => {
    const rating = [
      { date: '2026-11-01', value: 1 },
      { date: '2026-11-08', value: 2 },
      { date: '2026-11-15', value: 3 },
    ]
    const events = [ev('record', 'r', '2026-11-10T12:00:00Z'), ev('arc', 'a', '2026-10-01T00:00:00Z'), ev('jalon', 'j', '2026-11-12T00:00:00Z')]
    const m = buildRatingModel(rating, events, 'fr-FR', (d, v) => `${d} ${v}`)
    expect(m.points).toHaveLength(3)
    expect(m.marks).toHaveLength(1)
    expect(m.marks[0].index).toBe(1)
    expect(m.markKinds).toEqual(['record'])
  })

  it('prestige : ratio borné, absent au niveau maximal', () => {
    const base = { bonus: 0, friends: [], level: 3, level_name: 'x', levels: [], points: 50, weekly: [] }
    expect(prestigeRatio({ ...base, next_threshold: 200 })).toBe(0.25)
    expect(prestigeRatio({ ...base, next_threshold: 20 })).toBe(1)
    expect(prestigeRatio(base)).toBeNull()
  })

  it('points par semaine : une source sans point n a ni barre ni légende', () => {
    const weekly = [
      { week: '2026-11-02', objectives: 10, arcs: 0, streak_bonus: 5 },
      { week: '2026-11-09', objectives: 20, arcs: 0, streak_bonus: 0 },
    ]
    const m = buildWeeklyPrestige(weekly, 'fr-FR', (k) => k)
    expect(m.bars.map((b) => b.key)).toEqual(['objectives', 'streak_bonus'])
    expect(m.totals).toEqual([15, 20])
  })

  it('amis : joueur inclus, du plus haut au plus bas', () => {
    const rows = buildFriendRows([{ gamertag: 'A', points: 10 }, { gamertag: 'B', points: 90 }], { gamertag: 'Moi', points: 50 })
    expect(rows.map((r) => r.gamertag)).toEqual(['B', 'Moi', 'A'])
    expect(rows[1].self).toBe(true)
    expect(buildFriendRows([], null)).toEqual([])
  })

  it('défis du jeu : totaux de défis et d XP', () => {
    const m = buildGameModel(
      [
        { week: '2026-11-02', completed: 3, xp: 1000 },
        { week: '2026-11-09', completed: 2, xp: 500 },
      ],
      'fr-FR',
    )
    expect(m.totalCompleted).toBe(5)
    expect(m.totalXp).toBe(1500)
    expect(m.completed).toEqual([3, 2])
  })

  it('records et jalons', () => {
    const r = buildRecordRows([{ metric: 'kills', label: 'Frags', recent_best: 20 }, { metric: 'x', label: 'X', recent_best: 5, career_best: 30 }])
    expect(r[0].career).toBeNull()
    expect(r[0].scale).toBe(20)
    expect(r[1].scale).toBe(30)
    const m = buildMilestoneRows([{ label: 'a', threshold: 10, value: 4 }, { label: 'b', threshold: 0, value: 1 }, { label: 'c', threshold: 2, value: 9 }])
    expect(m.map((x) => x.ratio)).toEqual([0.4, 0, 1])
  })

  it('records : une précision est une part 0..1 lue en pourcentage', () => {
    const r = buildRecordRows([{ metric: 'accuracy', label: 'Précision', recent_best: 0.73 }, { metric: 'kpm', label: 'KPM', recent_best: 0.73 }])
    expect(r.map((x) => x.isRatio)).toEqual([true, false])
  })

  it('calendrier : treize semaines, jour suivant', () => {
    expect(calendarWindow(new Date('2026-12-13T10:00:00Z'))).toEqual({ since: '2026-09-14', until: '2026-12-13' })
  })

  it('séries : la rupture est la date servie, jamais déduite', () => {
    const rows = buildStreakRows([
      { from: '2026-11-01', to: '2026-11-09', status: 'broken', broken_at: '2026-11-10' },
      { from: '2026-11-20', to: '2026-12-12', status: 'active' },
    ])
    expect(rows[0].brokenOn).toBe('2026-11-10')
    expect(rows[1].brokenOn).toBeNull()
    expect(buildStreakRows([{ from: '2026-11-01', to: '2026-11-09', status: 'broken' }])[0].brokenOn).toBeNull()
  })

  it('échelle des amis : prolongée au seuil suivant, seuil 0 ignoré', () => {
    const rows = buildFriendRows([{ gamertag: 'A', points: 300 }], null)
    const levels = [{ threshold: 0 }, { threshold: 100 }, { threshold: 400 }, { threshold: 900 }]
    expect(buildFriendScale(rows, levels)).toEqual({ max: 400, thresholds: [100, 400] })
    expect(buildFriendScale(rows, [{ threshold: 0 }])).toEqual({ max: 300, thresholds: [] })
    expect(buildFriendScale([], levels)).toEqual({ max: 100, thresholds: [100] })
  })
})
