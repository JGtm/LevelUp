/**
 * filmActions.test.ts — les gestes et rechargements, donnés à la vie que leur auteur a à l'image du message.
 */
import { describe, expect, it } from 'vitest'

import { filmActionsOf } from './filmActions'

const roster = [
  { xuid: 'x-a', filmIndex: 0, name: 'A' },
  { xuid: '', bot: true, name: 'Bot', filmIndex: 1 },
]
const tracks = [
  { slot: 10, xuid: 'x-a', startFrame: 0 },
  { slot: 11, xuid: 'x-a', startFrame: 100 },
  { slot: 20, bot: 'Bot', startFrame: 0 },
]

describe('filmActionsOf', () => {
  it('un geste prend la vie la plus récente commencée avant son image', () => {
    const out = filmActionsOf({ roster, tracks, gestures: [{ kind: 'melee', ms: 5, place: 0, t: 50 }, { kind: 'throwStart', ms: 9, place: 0, t: 150 }] })
    expect(out).toEqual([
      { t: 50, ms: 5, slot: 10, kind: 'melee' },
      { t: 150, ms: 9, slot: 11, kind: 'throwStart' },
    ])
  })

  it('un bot est retrouvé par son nom ; un auteur sans vie à cette image est écarté', () => {
    const out = filmActionsOf({ roster, tracks, gestures: [{ kind: 'melee', ms: 1, place: 1, t: 10 }, { kind: 'melee', ms: 2, place: 7, t: 10 }] })
    expect(out).toEqual([{ t: 10, ms: 1, slot: 20, kind: 'melee' }])
  })

  it('les gestes d’abord, puis les rechargements ; un rechargement écrit N fois ressort N+1 fois', () => {
    const out = filmActionsOf({
      roster, tracks,
      gestures: [{ kind: 'melee', ms: 1, place: 0, t: 10 }],
      reloads: [{ ms: 2, place: 0, t: 20, copies: 2 }],
    })
    expect(out.map((a) => a.kind)).toEqual(['melee', 'reload', 'reload', 'reload'])
  })

  it('sans rien : liste vide', () => {
    expect(filmActionsOf({})).toEqual([])
  })
})
