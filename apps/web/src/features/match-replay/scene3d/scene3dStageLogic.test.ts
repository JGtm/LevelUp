/**
 * scene3dStageLogic.test.ts — ce que la vue 3D montre selon l'état de préparation : la scène sur un match prêt, un
 * bandeau pour tout le reste ; la barre de la haute définition.
 */
import { describe, expect, it } from 'vitest'

import type { Replay3DMatchState, Replay3DQualityState } from './replay3dQueries'
import { bandOf, highBarOf, percentOf, stageViewOf } from './scene3dStageLogic'

const q = (over: Partial<Replay3DQualityState> = {}): Replay3DQualityState => ({
  state: 'absent', position: 0, progress: 0, waiting_for_game: false, retryable: false, missing_bytes: 0, message: '', ...over,
})
const match = (standard: Partial<Replay3DQualityState>, high: Partial<Replay3DQualityState> = {}): Replay3DMatchState => ({
  standard: q(standard), high: q(high),
})

describe('bandOf', () => {
  it('file : attente de la partie ou rang', () => {
    expect(bandOf(q({ state: 'queued', waiting_for_game: true, position: 3 }))).toEqual({ kind: 'queued', waiting: true, position: 3 })
  })

  it('construction : « préparation » à l’étape d’enregistrement ou sous 1 %, sinon le pourcentage', () => {
    expect(bandOf(q({ state: 'building', step: 'registering', progress: 0.5 }))).toMatchObject({ preparing: true })
    expect(bandOf(q({ state: 'building', step: 'building', progress: 0.005 }))).toMatchObject({ preparing: true })
    expect(bandOf(q({ state: 'building', step: 'building', progress: 0.42 }))).toEqual({ kind: 'building', preparing: false, progress: 0.42 })
  })

  it('échec : le texte du serveur et la possibilité de réessayer ; place : son texte', () => {
    expect(bandOf(q({ state: 'failed', retryable: true, message: 'Raté.' }))).toEqual({ kind: 'failed', retryable: true, message: 'Raté.' })
    expect(bandOf(q({ state: 'no_space', message: 'Il manque 3 Go.' }))).toEqual({ kind: 'no_space', message: 'Il manque 3 Go.' })
  })

  it('ancien format, non servi, jamais généré', () => {
    expect(bandOf(q({ state: 'outdated' })).kind).toBe('outdated')
    expect(bandOf(q({ state: 'unavailable' })).kind).toBe('unavailable')
    expect(bandOf(q({ state: 'absent' })).kind).toBe('absent')
  })
})

describe('stageViewOf', () => {
  it('état en lecture : chargement', () => {
    expect(stageViewOf(undefined, 'loading')).toEqual({ kind: 'band', band: { kind: 'loading' } })
  })

  it('standard prêt, document lu : la scène en qualité standard', () => {
    expect(stageViewOf(match({ state: 'ready' }), 'ready')).toEqual({ kind: 'scene', quality: 'standard' })
  })

  it('haute définition prête : la scène en haute définition', () => {
    expect(stageViewOf(match({ state: 'ready' }, { state: 'ready' }), 'ready')).toEqual({ kind: 'scene', quality: 'high' })
  })

  it('prêt mais document en lecture ou illisible : chargement, puis erreur', () => {
    expect(stageViewOf(match({ state: 'ready' }), 'loading')).toEqual({ kind: 'band', band: { kind: 'loading' } })
    expect(stageViewOf(match({ state: 'ready' }), 'error')).toEqual({ kind: 'band', band: { kind: 'documentError' } })
  })

  it('standard non prêt : le bandeau de son état, même si la haute définition est en file', () => {
    expect(stageViewOf(match({ state: 'queued', position: 2 }, { state: 'queued' }), 'ready')).toEqual({
      kind: 'band', band: { kind: 'queued', waiting: false, position: 2 },
    })
  })
})

describe('highBarOf', () => {
  it('rien de demandé : l’offre', () => {
    expect(highBarOf(q()).kind).toBe('offer')
  })

  it('en file, en construction, prête', () => {
    expect(highBarOf(q({ state: 'queued', position: 1 }))).toEqual({ kind: 'queued', position: 1 })
    expect(highBarOf(q({ state: 'building', step: 'building', progress: 0.3 }))).toEqual({ kind: 'building', preparing: false, progress: 0.3 })
    expect(highBarOf(q({ state: 'ready' })).kind).toBe('active')
  })

  it('échec et manque de place gardent le texte du serveur', () => {
    expect(highBarOf(q({ state: 'failed', retryable: false, message: 'Non.' }))).toEqual({ kind: 'failed', retryable: false, message: 'Non.' })
    expect(highBarOf(q({ state: 'no_space', message: 'Place.' })).kind).toBe('no_space')
  })
})

describe('percentOf', () => {
  it('arrondit et borne', () => {
    expect(percentOf(0.426)).toBe(43)
    expect(percentOf(-1)).toBe(0)
    expect(percentOf(3)).toBe(100)
  })
})
