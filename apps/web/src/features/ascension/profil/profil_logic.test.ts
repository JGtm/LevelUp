import { describe, it, expect } from 'vitest'
import type { AscensionDimension, AscensionMeasure, AscensionProfile } from '../types'
import {
  buildBriefFacts,
  buildLeverModel,
  buildContextRows,
  buildDetailRows,
  buildPositionRows,
  buildProofCards,
  buildSessionSeries,
  buildTierModel,
  contextScaleMax,
  dimensionsOf,
  formatMeasureValue,
  gapBar,
  profilePhase,
  relativeGap,
  resolveSelectedDimension,
  rankedTierAsTier,
  withoutLeverSubs,
  resolveWindow,
} from './profil_logic'

const measure = (over: Partial<AscensionMeasure> = {}): AscensionMeasure => ({
  key: 'fda',
  label: 'FDA',
  value: 6,
  reference: 5,
  position: 62,
  higher_is_better: true,
  matches: 40,
  source: 'api',
  unit: 'count',
  ...over,
})

const dim = (key: string, measures: AscensionMeasure[], over: Partial<AscensionDimension> = {}): AscensionDimension => ({
  key,
  label: key,
  measures,
  position: 55,
  previous_position: 48,
  ...over,
})

const profile = (over: Partial<AscensionProfile> = {}): AscensionProfile => ({
  contexts: null,
  dimension_history: null,
  dimensions: [dim('combat', [measure()])],
  enough_data: true,
  scope: 'all',
  scope_matches: { all: 40, ranked: 10, social: 30 },
  session_curve: null,
  strengths: null,
  to_improve: null,
  levers: null,
  weapon_ranges: null,
  window: { film_matches: 10, from: '2026-01-01', matches: 40, to: '2026-03-01', widened: false },
  ...over,
})

describe('resolveWindow', () => {
  it('garde une fenêtre connue et retombe sur 90 jours sinon', () => {
    expect(resolveWindow('30d')).toBe('30d')
    expect(resolveWindow('season')).toBe('season')
    expect(resolveWindow('nimporte')).toBe('90d')
    expect(resolveWindow(undefined)).toBe('90d')
  })
})

describe('relativeGap et gapBar', () => {
  it('oriente l écart selon le sens de la mesure', () => {
    expect(relativeGap(measure({ value: 6, reference: 5 }))).toBeCloseTo(0.2)
    expect(relativeGap(measure({ value: 6, reference: 5, higher_is_better: false }))).toBeCloseTo(-0.2)
  })
  it('est absent sans position, sans référence ou avec une référence nulle', () => {
    expect(relativeGap(measure({ position: undefined }))).toBeNull()
    expect(relativeGap(measure({ reference: undefined }))).toBeNull()
    expect(relativeGap(measure({ reference: 0 }))).toBeNull()
  })
  it('sature la barre et arrondit le pourcentage', () => {
    expect(gapBar(0.2)).toEqual({ side: 'better', fillPct: 40, percent: 20 })
    expect(gapBar(-0.9)).toEqual({ side: 'worse', fillPct: 100, percent: 90 })
  })
})

describe('formatMeasureValue', () => {
  it('met en forme chaque unité', () => {
    expect(formatMeasureValue(0.5, 'fraction', 'en-US')).toBe('50%')
    expect(formatMeasureValue(12.34, 'count', 'en-US')).toBe('12')
    expect(formatMeasureValue(2.5, 'count', 'en-US')).toBe('2.5')
    expect(formatMeasureValue(2.5, 'ratio', 'en-US')).toBe('2.5')
    expect(formatMeasureValue(4.77, 'ratio', 'fr-FR')).toBe('4,8')
    expect(formatMeasureValue(1234.6, 'damage', 'en-US')).toBe('1,235')
    expect(formatMeasureValue(3, 'seconds', 'en-US')).toContain('3')
    expect(formatMeasureValue(8, 'meters', 'en-US')).toContain('8')
  })
})

describe('dimensions', () => {
  it('écarte les dimensions sans mesure et retombe sur la première', () => {
    const p = profile({ dimensions: [dim('vide', []), dim('a', [measure()]), dim('b', [measure({ key: 'x' })])] })
    const dims = dimensionsOf(p)
    expect(dims.map((d) => d.key)).toEqual(['a', 'b'])
    expect(resolveSelectedDimension(dims, 'b')?.key).toBe('b')
    expect(resolveSelectedDimension(dims, 'disparue')?.key).toBe('a')
    expect(resolveSelectedDimension([], null)).toBeUndefined()
  })
  it('sert les positions de la période et de la précédente', () => {
    expect(buildPositionRows([dim('a', [measure()], { previous_position: undefined })])).toEqual([
      { key: 'a', label: 'a', position: 55, previous: null },
    ])
  })
})

describe('buildDetailRows', () => {
  it('montre seulement la valeur du joueur quand la mesure n a pas de position', () => {
    const rows = buildDetailRows(
      dim('a', [measure(), measure({ key: 'n', position: undefined, reference: undefined, matches: 8 })]),
      'en-US',
    )
    expect(rows[0].referenceText).toBe('5')
    expect(rows[0].gapBar?.side).toBe('better')
    expect(rows[1].referenceText).toBeNull()
    expect(rows[1].gap).toBeNull()
    expect(rows[1].gapBar).toBeNull()
    expect(rows[1].matches).toBe(8)
  })
})

describe('cartes de preuve et faits', () => {
  const p = profile({
    strengths: [{ kind: 'level', label: 'FDA', measure_key: 'fda', value: 6, reference: 5 }],
    to_improve: [{ kind: 'trend', label: 'Inconnue', measure_key: 'absente', value: 2 }],
  })
  it('prend l unité et la position de la mesure, ou une unité neutre si elle a disparu', () => {
    const { strengths, toWork } = buildProofCards(p, 'en-US')
    expect(strengths[0]).toMatchObject({ side: 'strength', kind: 'level', position: 62, matches: 40, referenceText: '5' })
    expect(strengths[0].scaleMax).toBeCloseTo(7.5)
    expect(toWork[0]).toMatchObject({ side: 'improve', kind: 'trend', position: null, matches: null, reference: null })
  })
  it('construit les faits du profil en bref', () => {
    const facts = buildBriefFacts(p.strengths, dimensionsOf(p), 'en-US')
    expect(facts).toEqual([{ key: 'fda', label: 'FDA', kind: 'level', valueText: '6', referenceText: '5' }])
    expect(buildBriefFacts(null, [], 'en-US')).toEqual([])
  })
})

describe('leviers de la note', () => {
  const tier = { scale: 'lusr', current: { label: 'Or', value: 1 }, next: { label: 'Platine', value: 2 }, gap: 10, components: [] }
  it('garde les deux premiers leviers et le palier qu ils visent', () => {
    const p = profile({
      next_tier: tier,
      levers: [
        { key: 'a', label: 'A', gain: 3, matches: 4, sub_levers: [] },
        { key: 'b', label: 'B', gain: 2, sub_levers: null },
        { key: 'c', label: 'C', gain: 1, sub_levers: [] },
      ],
    })
    expect(buildLeverModel(p, 'fr-FR')).toEqual({
      nextLabel: 'Platine',
      facts: [
        { key: 'a', label: 'A', gain: 3, matches: 4, subs: [] },
        { key: 'b', label: 'B', gain: 2, matches: null, subs: [] },
      ],
    })
  })
  it('sans palier suivant ou sans gain lisible : pas de levier', () => {
    expect(buildLeverModel(profile({ levers: [{ key: 'a', label: 'A', gain: 3, sub_levers: [] }] }), 'fr-FR')).toBeNull()
    expect(buildLeverModel(profile({ next_tier: tier, levers: [{ key: 'a', label: 'A', gain: 0.01, sub_levers: [] }] }), 'fr-FR')).toBeNull()
    expect(buildLeverModel(profile({ next_tier: tier, levers: null }), 'fr-FR')).toBeNull()
  })
  it('chaque levier porte ses sous-leviers, valeur du joueur et des autres dans l unité de la mesure', () => {
    const p = profile({
      next_tier: tier,
      dimensions: [dim('shooting', [measure({ key: 'accuracy', unit: 'fraction' })])],
      levers: [
        {
          key: 'accuracy_delta',
          label: 'Écart de précision',
          gain: 2,
          sub_levers: [{ key: 'accuracy', label: 'Précision', dimension: 'shooting', value: 0.42, reference: 0.47, position: 18 }],
        },
      ],
    })
    const [lever] = buildLeverModel(p, 'fr-FR')?.facts ?? []
    expect(lever.subs).toHaveLength(1)
    expect(lever.subs[0].label).toBe('Précision')
    expect(lever.subs[0].valueText).toMatch(/42/)
    expect(lever.subs[0].referenceText).toMatch(/47/)
  })
  it('un sous-levier classé par les seuils garde son marquage sous le levier', () => {
    const p = profile({
      next_tier: tier,
      levers: [
        {
          key: 'accuracy_delta',
          label: 'Écart de précision',
          gain: 2,
          sub_levers: [
            { key: 'accuracy', label: 'Précision', dimension: 'shooting', value: 0.42, position: 18, to_improve_kind: 'trend' },
            { key: 'weapon_accuracy', label: 'Précision par arme', dimension: 'shooting', value: 0.4, position: 30 },
          ],
        },
      ],
    })
    expect(buildLeverModel(p, 'fr-FR')?.facts[0].subs.map((s) => [s.key, s.kind])).toEqual([
      ['accuracy', 'trend'],
      ['weapon_accuracy', null],
    ])
  })
  it('la liste du bas perd les mesures affichées sous un levier et garde les autres', () => {
    const fact = (key: string) => ({ key, label: key, kind: 'level' as const, valueText: '1', referenceText: null })
    const p = profile({
      next_tier: tier,
      levers: [
        {
          key: 'accuracy_delta',
          label: 'A',
          gain: 2,
          sub_levers: [{ key: 'accuracy', label: 'Précision', dimension: 'shooting', value: 1, position: 18, to_improve_kind: 'level' }],
        },
        { key: 'c', label: 'C', gain: 0.5, sub_levers: [] },
      ],
    })
    const model = buildLeverModel(p, 'fr-FR')
    expect(withoutLeverSubs([fact('accuracy'), fact('assists')], model).map((f) => f.key)).toEqual(['assists'])
    expect(withoutLeverSubs([fact('accuracy')], null).map((f) => f.key)).toEqual(['accuracy'])
    // un levier non affiché (troisième rang) ne retire rien du bas
    const hidden = buildLeverModel(
      profile({
        next_tier: tier,
        levers: [
          { key: 'a', label: 'A', gain: 3, sub_levers: [] },
          { key: 'b', label: 'B', gain: 2, sub_levers: [] },
          { key: 'z', label: 'Z', gain: 1, sub_levers: [{ key: 'assists', label: 'Assistances', dimension: 'teamplay', value: 1, position: 5, to_improve_kind: 'level' }] },
        ],
      }),
      'fr-FR',
    )
    expect(withoutLeverSubs([fact('assists')], hidden).map((f) => f.key)).toEqual(['assists'])
  })
})

describe('palier suivant', () => {
  it('le palier des parties classées se lit en CSR, sans gains par composante', () => {
    const t = rankedTierAsTier({ playlist_label: 'Ranked Arena', current: { label: 'Or', value: 1200 }, next: { label: 'Platine', value: 1300 }, gap: 100 })
    expect(buildTierModel(t)).toMatchObject({ scale: 'csr', gap: 100, gains: [], currentLabel: 'Or', nextLabel: 'Platine' })
  })

  it('écarte les gains qui s affichent +0,0 : trois zéros n informent pas', () => {
    const m = buildTierModel({
      scale: 'lusr',
      current: { label: 'Or V', value: 1 },
      next: { label: 'Or VI', value: 2 },
      gap: 18,
      components: [
        { key: 'a', label: 'A', gain: 0.004 },
        { key: 'b', label: 'B', gain: 0.03 },
        { key: 'c', label: 'C', gain: 0.2 },
      ],
    })
    expect(m.gains.map((g) => g.key)).toEqual(['c'])
    expect(m.maxGain).toBe(0.2)
  })

  it('reprend les gains par composante et le plus grand', () => {
    const m = buildTierModel({
      scale: 'csr',
      current: { label: 'Or', value: 1200 },
      next: { label: 'Platine', value: 1300 },
      gap: 100,
      components: [
        { key: 'a', label: 'A', gain: 3 },
        { key: 'b', label: 'B', gain: 7 },
      ],
    })
    expect(m).toMatchObject({ scale: 'csr', currentLabel: 'Or', nextLabel: 'Platine', gap: 100, maxGain: 7 })
    expect(m.gains).toHaveLength(2)
  })
})

describe('contextes', () => {
  it('classe du meilleur écart au pire en points', () => {
    const rows = buildContextRows([
      { kind: 'map', key: 'a', label: 'A', matches: 12, win_rate_gap: -0.2 },
      { kind: 'mode', key: 'b', label: 'B', matches: 30, win_rate_gap: 0.12 },
    ])
    expect(rows.map((r) => r.label)).toEqual(['B', 'A'])
    expect(rows[0].pointsText).toBe('+12')
    expect(contextScaleMax(rows)).toBeCloseTo(20)
    expect(contextScaleMax([])).toBe(1)
    expect(buildContextRows(null)).toEqual([])
  })
})

describe('courbe de session', () => {
  it('trie par rang et reste vide sans courbe', () => {
    const s = buildSessionSeries(
      [
        { rank: 2, fda: 1 },
        { rank: 1, fda: 3 },
      ],
      'FDA',
    )
    expect(s[0].datapoints.map((d) => d.category)).toEqual(['1', '2'])
    expect(buildSessionSeries(null, 'FDA')).toEqual([])
    expect(buildSessionSeries([], 'FDA')).toEqual([])
  })
})

describe('profilePhase', () => {
  it('distingue profil en construction, sans dimension et prêt', () => {
    expect(profilePhase(profile({ enough_data: false }))).toBe('building')
    expect(profilePhase(profile({ dimensions: null }))).toBe('no-dimension')
    expect(profilePhase(profile())).toBe('ready')
  })
})

describe('formatMeasureValue, unités du jeu', () => {
  it('convertit en mètres à l’affichage (une unité du jeu = 3,048 m)', () => {
    expect(formatMeasureValue(10, 'game_units', 'en-US')).toBe('30m')
    expect(formatMeasureValue(10, 'meters', 'en-US')).toBe('10m')
  })
})
