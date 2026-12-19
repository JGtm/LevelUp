/**
 * clipDuration — la durée de clip qu'affichent les colonnes « Clip » et le total « environ X s » : celle que la page de
 * rendu produit pour le moment, par la même règle que `clipWindow` (de 8 à 20 s).
 */
import { describe, expect, it } from 'vitest'

import { CLIP_LEAD_EXTRA_MS, CLIP_MAX_MS, CLIP_MIN_MS, clipDurationMs, clipSecondsOf } from './clipDuration'

/** Un moment dont les bornes sont données en secondes. */
const span = (startS: number, endS: number) => ({ start_replay_ms: startS * 1000, end_replay_ms: endS * 1000 })

describe('clipSecondsOf', () => {
  it('un moment de 5 s donne un clip de 8 s (minimum)', () => {
    expect(clipSecondsOf(span(100, 105))).toBe(8)
  })

  it('un moment de 30 s donne un clip de 20 s (maximum)', () => {
    expect(clipSecondsOf(span(100, 130))).toBe(20)
  })

  it('un moment de 12 s reste de 12 s', () => {
    expect(clipSecondsOf(span(100, 112))).toBe(12)
  })

  it('une durée fractionnaire s’arrondit à la seconde supérieure', () => {
    expect(clipSecondsOf({ start_replay_ms: 0, end_replay_ms: 12_300 })).toBe(13)
  })

  it('des bornes vides ou inversées donnent le minimum', () => {
    expect(clipSecondsOf(span(100, 100))).toBe(8)
    expect(clipSecondsOf(span(100, 90))).toBe(8)
  })
})

describe('clipDurationMs', () => {
  it('borne la durée entre le minimum et le maximum de la règle', () => {
    expect(clipDurationMs(0)).toBe(CLIP_MIN_MS)
    expect(clipDurationMs(CLIP_MIN_MS)).toBe(CLIP_MIN_MS)
    expect(clipDurationMs(15_000)).toBe(15_000)
    expect(clipDurationMs(CLIP_MAX_MS)).toBe(CLIP_MAX_MS)
    expect(clipDurationMs(60_000)).toBe(CLIP_MAX_MS)
  })
})

describe('marge d’avant d’un clutch ou d’un objectif', () => {
  it('ajoute 3 s au début : un moment de 12 s dure 15 s', () => {
    expect(CLIP_LEAD_EXTRA_MS).toBe(3_000)
    expect(clipSecondsOf({ ...span(100, 112), kind: 'clutch' })).toBe(15)
    expect(clipSecondsOf({ ...span(100, 112), kind: 'objective' })).toBe(15)
  })

  it('ne change rien aux autres natures ni à une nature absente', () => {
    expect(clipSecondsOf({ ...span(100, 112), kind: 'series' })).toBe(12)
    expect(clipSecondsOf(span(100, 112))).toBe(12)
  })

  it('reste dans les bornes de 8 à 20 s', () => {
    expect(clipSecondsOf({ ...span(100, 118), kind: 'clutch' })).toBe(20)
    expect(clipSecondsOf({ ...span(100, 103), kind: 'clutch' })).toBe(8)
    expect(clipDurationMs(25_000, 'clutch')).toBe(CLIP_MAX_MS)
  })
})
