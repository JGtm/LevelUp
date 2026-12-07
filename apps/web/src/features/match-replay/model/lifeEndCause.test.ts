/**
 * lifeEndCause.test.ts — la cause de fin de vie publiée par le décodeur décide si une vie finit par une mort ;
 * l'ancien calcul (lâcher de commande, compte à rebours, santé à zéro) ne sert qu'en repli, pour un document qui ne
 * la porte pas et pour une cause `unknown`. Identifiants fictifs : aucun xuid réel.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayDocument } from '@/lib/api/types'

import { testReplayDoc, type TestReplayDocOverrides } from '../test/testDoc'
import { departuresOf } from './departureLogic'
import { lifeEndsOf } from './feedLifeEnds'
import { countdownStartsByXuid, deadLivesOf, lifeEndProof } from './lifeEndProof'
import { publishedEndCause, usesFallbackLifeEnd } from './lifeEndCause'

type Track = NonNullable<ReplayDocument['tracks']>[number]

const STEP = 100
const FIN = 200

function track(over: Partial<Track> = {}): Track {
  return {
    slot: 1, team: 0, xuid: 'X1', startFrame: 0, endFrame: FIN,
    points: [{ t: 0, x: 0, y: 0 }, { t: FIN, x: 1, y: 1 }],
    ...over,
  }
}

const countdown = (from: number) => ({ filmIndex: 0, from, to: from + 80, seconds: 8, startRead: true, endRead: true })

/** Un document court : X1 (index 0) et un témoin X2 qui vit jusqu'au bout. */
function doc(over: TestReplayDocOverrides & { life?: Partial<Track>; presenceEnd?: number | null } = {}) {
  const { life = {}, presenceEnd = 400, ...rest } = over
  return testReplayDoc({
    frameCount: 1_000,
    frameIntervalMs: STEP,
    originMs: 0,
    roster: [{ xuid: 'X1', filmIndex: 0, name: 'Un', team: 0, presence: presenceEnd === null ? [] : [{ from: 0, to: presenceEnd }] }],
    tracks: [
      track(life),
      track({ xuid: 'X2', slot: 5, endFrame: 500, points: [{ t: 0, x: 0, y: 0 }, { t: 500, x: 1, y: 1 }] }),
    ],
    ...rest,
  })
}

/** Les signaux de l'ancien calcul, tous présents : lâcher dans la tolérance, compte à rebours, santé à zéro. */
const SIGNAUX_DE_MORT: TestReplayDocOverrides & { life: Partial<Track> } = {
  life: { endReason: 'released', releaseFrame: FIN },
  respawnCountdowns: [countdown(FIN + 1)],
  deadReads: { X1: [FIN - 1] },
}

function proof(d: ReturnType<typeof doc>) {
  return lifeEndProof(d.tracks[0], d, countdownStartsByXuid(d).starts, deadLivesOf(d))
}

describe('publishedEndCause — la cause que le document publie', () => {
  it('rend chacune des cinq causes décidées', () => {
    for (const cause of ['killed', 'died', 'filmEnd', 'left', 'roundEnd']) {
      expect(publishedEndCause(track({ endCause: cause }))).toBe(cause)
    }
  })

  it('rend null pour unknown, pour une cause absente et pour une valeur que le client ne connaît pas', () => {
    expect(publishedEndCause(track({ endCause: 'unknown' }))).toBeNull()
    expect(publishedEndCause(track())).toBeNull()
    expect(publishedEndCause(track({ endCause: 'une-cause-future' }))).toBeNull()
  })

  it('usesFallbackLifeEnd dit quelles vies relèvent du repli', () => {
    expect(usesFallbackLifeEnd(track({ endCause: 'killed' }))).toBe(false)
    expect(usesFallbackLifeEnd(track({ endCause: 'roundEnd' }))).toBe(false)
    expect(usesFallbackLifeEnd(track({ endCause: 'unknown' }))).toBe(true)
    expect(usesFallbackLifeEnd(track())).toBe(true)
  })
})

describe('lifeEndProof — la cause publiée décide', () => {
  it('killed et died sont des morts, sans aucun des signaux de l’ancien calcul', () => {
    for (const endCause of ['killed', 'died']) {
      expect(proof(doc({ life: { endCause } })), endCause).toBe('cause')
    }
  })

  it('filmEnd, left et roundEnd ne sont pas des morts, même quand tous les signaux de l’ancien calcul sont là', () => {
    for (const endCause of ['filmEnd', 'left', 'roundEnd']) {
      const d = doc({ ...SIGNAUX_DE_MORT, life: { ...SIGNAUX_DE_MORT.life, endCause } })
      expect(proof(d), endCause).toBeNull()
    }
  })

  it('sans signal, filmEnd, left et roundEnd restent sans preuve de mort', () => {
    for (const endCause of ['filmEnd', 'left', 'roundEnd']) {
      expect(proof(doc({ life: { endCause } })), endCause).toBeNull()
    }
  })

  it('unknown prend le comportement du repli : les signaux prouvent, leur absence ne prouve rien', () => {
    expect(proof(doc({ ...SIGNAUX_DE_MORT, life: { ...SIGNAUX_DE_MORT.life, endCause: 'unknown' } }))).toBe('release')
    expect(proof(doc({ life: { endCause: 'unknown' } }))).toBeNull()
  })

  it('un document sans cause publiée garde l’ancien calcul', () => {
    expect(proof(doc(SIGNAUX_DE_MORT))).toBe('release')
    expect(proof(doc({ life: {} }))).toBeNull()
  })
})

describe('fins de vie du fil — la cause publiée décide', () => {
  it('une fin de manche que l’ancien calcul disait « mort » n’est plus prouvée, et une mort sans signal l’est', () => {
    const finDeManche = lifeEndsOf(doc({ ...SIGNAUX_DE_MORT, life: { ...SIGNAUX_DE_MORT.life, endCause: 'roundEnd' } }))
    expect(finDeManche.find((e) => e.xuid === 'X1')?.proven).toBe(false)
    const mort = lifeEndsOf(doc({ life: { endCause: 'died' } }))
    expect(mort.find((e) => e.xuid === 'X1')?.proven).toBe(true)
  })
})

describe('départs — la cause publiée tranche entre mort et départ', () => {
  const departed = (d: ReturnType<typeof doc>) => departuresOf(d).get('X1')?.deletedBody === true

  it('corps supprimé, dernière vie, présence fermée tôt : un départ quand la cause n’est pas une mort', () => {
    for (const endCause of ['left', 'roundEnd']) {
      expect(departed(doc({ life: { endReason: 'deleted', endCause } })), endCause).toBe(true)
    }
  })

  it('la même fin de vie est une mort quand la cause publiée dit killed ou died : pas un départ', () => {
    for (const endCause of ['killed', 'died']) {
      expect(departed(doc({ life: { endReason: 'deleted', endCause } })), endCause).toBe(false)
    }
  })

  it('un compte à rebours ne fait plus une mort quand la cause publiée dit left : le joueur est parti', () => {
    const d = doc({ life: { endReason: 'deleted', endCause: 'left' }, respawnCountdowns: [countdown(FIN + 1)] })
    expect(departed(d)).toBe(true)
  })

  it('une cause unknown garde la règle d’avant : le compte à rebours prouve la mort', () => {
    const d = doc({ life: { endReason: 'deleted', endCause: 'unknown' }, respawnCountdowns: [countdown(FIN + 1)] })
    expect(departed(d)).toBe(false)
  })

  it('un joueur dont la présence se ferme ne reste jamais « présent » : le départ ne dépend pas de la cause', () => {
    const d = doc({ life: { endReason: 'deleted', endCause: 'roundEnd' } })
    expect(departuresOf(d).get('X1')?.fromFrame).toBe(FIN)
  })
})

