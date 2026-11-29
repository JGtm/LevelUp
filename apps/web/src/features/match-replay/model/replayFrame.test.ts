/**
 * Tests — les deux cadres de la page du rejeu.
 *
 * Ce qu'ils protègent :
 *  1. L'ÉTAT DE DÉPART : `standard`, à chaque montage, sans mémoire.
 *  2. TOUTES LES TRANSITIONS, en table (2 cadres x 2 événements, export libre puis en cours) : la bascule
 *     échange les deux cadres, la sortie rend le Standard depuis le Cinéma.
 *  3. LE MÊME OBJET quand l'événement n'a aucun effet.
 *  4. LES LECTURES que le reste de la page branche : navigation de l'application, barre d'une
 *     ligne, rangée de fiches.
 */
import { describe, expect, it } from 'vitest'

import {
  canPlaceCardRow,
  INITIAL_REPLAY_FRAME,
  reduceReplayFrame,
  showsAppNavigation,
  usesCompactBar,
  type ReplayFrame,
  type ReplayFrameEvent,
  type ReplayFrameState,
} from './replayFrame'

const FREE = { exportActive: false }
const EXPORTING = { exportActive: true }

const STANDARD: ReplayFrameState = { frame: 'standard' }
const CINEMA: ReplayFrameState = { frame: 'cinema' }

const TOGGLE: ReplayFrameEvent = { type: 'toggleCinema' }
const EXIT: ReplayFrameEvent = { type: 'exit' }

/** Un cas : l'état de départ, l'événement, et l'état attendu SANS export puis PENDANT un export. */
interface Row {
  name: string
  from: ReplayFrameState
  event: ReplayFrameEvent
  free: ReplayFrameState
  exporting: ReplayFrameState
}

const TABLE: Row[] = [
  { name: 'standard + bascule', from: STANDARD, event: TOGGLE, free: CINEMA, exporting: STANDARD },
  { name: 'cinema + bascule', from: CINEMA, event: TOGGLE, free: STANDARD, exporting: CINEMA },
  // Sortie : jamais bloquée par l'export
  { name: 'standard + sortie', from: STANDARD, event: EXIT, free: STANDARD, exporting: STANDARD },
  { name: 'cinema + sortie', from: CINEMA, event: EXIT, free: STANDARD, exporting: STANDARD },
]

describe('état de départ', () => {
  it('chaque montage naît en standard, sans cadre mémorisé', () => {
    expect(INITIAL_REPLAY_FRAME).toEqual(STANDARD)
  })
})

describe('reduceReplayFrame — table des transitions', () => {
  it.each(TABLE)('$name, export libre', ({ from, event, free }) => {
    expect(reduceReplayFrame(from, event, FREE)).toEqual(free)
  })

  it.each(TABLE)('$name, export en cours', ({ from, event, exporting }) => {
    expect(reduceReplayFrame(from, event, EXPORTING)).toEqual(exporting)
  })

  it('la table couvre les deux cadres et les deux événements', () => {
    expect(new Set(TABLE.map((r) => r.from.frame))).toEqual(new Set<ReplayFrame>(['standard', 'cinema']))
    expect(new Set(TABLE.map((r) => r.event.type))).toEqual(new Set(['toggleCinema', 'exit']))
  })
})

describe('reduceReplayFrame — sans effet, le même objet', () => {
  it('la sortie dans le Standard rend l\'état reçu', () => {
    expect(reduceReplayFrame(STANDARD, EXIT, FREE)).toBe(STANDARD)
  })

  it('une bascule pendant un export rend l\'état reçu', () => {
    for (const state of [STANDARD, CINEMA]) {
      expect(reduceReplayFrame(state, TOGGLE, EXPORTING)).toBe(state)
    }
  })
})

describe('reduceReplayFrame — aller et retour', () => {
  it('Standard, bascule, bascule : retour au Standard', () => {
    const inCinema = reduceReplayFrame(STANDARD, TOGGLE, FREE)
    expect(inCinema).toEqual(CINEMA)
    expect(reduceReplayFrame(inCinema, TOGGLE, FREE)).toEqual(STANDARD)
  })

  it('Standard, bascule, sortie : retour au Standard', () => {
    const inCinema = reduceReplayFrame(STANDARD, TOGGLE, FREE)
    expect(reduceReplayFrame(inCinema, EXIT, FREE)).toEqual(STANDARD)
  })
})

describe('lectures des cadres', () => {
  it('la navigation de l\'application n\'est recouverte qu\'en Cinéma', () => {
    expect(showsAppNavigation('standard')).toBe(true)
    expect(showsAppNavigation('cinema')).toBe(false)
  })

  it('la barre d\'une ligne sert le Cinéma, pas le Standard', () => {
    expect(usesCompactBar('standard')).toBe(false)
    expect(usesCompactBar('cinema')).toBe(true)
  })

  it('la rangée de fiches peut se poser en Cinéma, pas en Standard', () => {
    expect(canPlaceCardRow('standard')).toBe(false)
    expect(canPlaceCardRow('cinema')).toBe(true)
  })
})
