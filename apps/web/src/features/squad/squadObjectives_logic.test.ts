/**
 * Logique du bloc « Objectifs d'escouade » : qui peut rejoindre un objectif en cours.
 */
import { describe, expect, it } from 'vitest'
import { canJoin, enrolledMembers, isEnrolled, isSucceeded, reachedCount, runningChallenges, succeededChallenges } from './squadObjectives_logic'

const participant = (user_id: string) => ({ user_id }) as never

describe('canJoin', () => {
  it('un membre qui ne participe pas encore peut rejoindre', () => {
    expect(canJoin({ expired: false, participants: [participant('bob')] }, 'alice')).toBe(true)
    expect(canJoin({ expired: false, participants: [] }, 'alice')).toBe(true)
  })

  it('un participant ne rejoint pas une seconde fois, ni un objectif expiré', () => {
    expect(canJoin({ expired: false, participants: [participant('alice')] }, 'alice')).toBe(false)
    expect(canJoin({ expired: true, participants: [] }, 'alice')).toBe(false)
  })
})

describe('membres inscrits', () => {
  const m = (gamertag: string, reached: boolean, enrolled?: boolean) => ({ gamertag, value: 0, target: 10, reached, enrolled })

  it('un membre est inscrit sauf indication contraire du serveur', () => {
    expect(isEnrolled({ enrolled: true })).toBe(true)
    expect(isEnrolled({})).toBe(true)
    expect(isEnrolled({ enrolled: false })).toBe(false)
  })

  it('le compte « N sur M » ignore les non-inscrits', () => {
    const members = enrolledMembers([m('a', true, true), m('b', false, true), m('c', true, false)])
    expect(members).toHaveLength(2)
    expect(reachedCount(members)).toBe(1)
  })
})

describe('objectifs réussis et en cours', () => {
  const m = (gamertag: string, reached: boolean, enrolled?: boolean) => ({ gamertag, value: 0, target: 10, reached, enrolled })
  const c = (id: string, members: ReturnType<typeof m>[], expired = false) => ({ id, expired, members }) as never

  it('un objectif dont tous les inscrits ont atteint la cible est réussi, pas en cours', () => {
    const done = c('a', [m('x', true), m('y', true, true), m('z', false, false)])
    expect(isSucceeded(done)).toBe(true)
    expect(runningChallenges([done])).toHaveLength(0)
    expect(succeededChallenges([done])).toHaveLength(1)
  })

  it('un inscrit sous la cible garde l objectif en cours ; sans inscrit il n est pas réussi', () => {
    const running = c('b', [m('x', true), m('y', false)])
    expect(isSucceeded(running)).toBe(false)
    expect(runningChallenges([running])).toHaveLength(1)
    expect(isSucceeded(c('d', [m('x', true, false)]))).toBe(false)
    expect(isSucceeded(c('e', []))).toBe(false)
  })

  it('un objectif expiré non réussi n est ni en cours ni réussi', () => {
    const expired = c('f', [m('x', false)], true)
    expect(runningChallenges([expired])).toHaveLength(0)
    expect(succeededChallenges([expired])).toHaveLength(0)
  })
})
