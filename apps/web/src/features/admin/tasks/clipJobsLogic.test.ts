import { describe, expect, it } from 'vitest'

import { job, queue } from '@/features/_shared/clips/clips.testutil'

import {
  clipBadgeOf,
  clipCountsOf,
  finishedJobsOf,
  isCancellable,
  momentSecondsOf,
  queueDetailOf,
  queuedJobsOf,
  momentClockOf,
  warnBytesOf,
  warnGbOf,
} from './clipJobsLogic'

const JOBS = [
  job({ id: 'r', state: 'running', progress: 0.256 }),
  job({ id: 'q', state: 'queued', position: 2 }),
  job({ id: 'p', state: 'paused', position: 3, message: 'Partie en cours.' }),
  job({ id: 'd', state: 'ready' }),
  job({ id: 'f', state: 'failed' }),
  job({ id: 'c', state: 'cancelled' }),
]

describe('clipJobsLogic', () => {
  it('sépare la file et les terminés, dans l’ordre servi', () => {
    const q = queue(JOBS)
    expect(queuedJobsOf(q).map((j) => j.id)).toEqual(['r', 'q', 'p'])
    expect(finishedJobsOf(q).map((j) => j.id)).toEqual(['d', 'f', 'c'])
  })

  it('compte en file (attente et pause), en cours, prêts et échecs ; une file nulle compte zéro', () => {
    expect(clipCountsOf(queue(JOBS))).toEqual({ queued: 2, running: 1, ready: 1, failed: 1 })
    expect(clipCountsOf({ ...queue([]), jobs: null })).toEqual({ queued: 0, running: 0, ready: 0, failed: 0 })
    expect(queuedJobsOf({ ...queue([]), jobs: null })).toEqual([])
  })

  it('donne un badge par état, avec un libellé propre à la pause et au prêt', () => {
    expect(clipBadgeOf('paused')).toEqual({ status: 'warning', labelKey: 'admin.tasks.clips.state_paused' })
    expect(clipBadgeOf('ready')).toEqual({ status: 'succeeded', labelKey: 'admin.tasks.clips.state_ready' })
    expect(clipBadgeOf('failed')).toEqual({ status: 'failed' })
    expect(clipBadgeOf('running')).toEqual({ status: 'running' })
  })

  it('un clip non terminé s’annule, un terminé jamais', () => {
    expect(JOBS.filter(isCancellable).map((j) => j.id)).toEqual(['r', 'q', 'p'])
  })

  it('le détail d’un clip de la file : progression, position, motif (celui du clip, sinon celui de la file)', () => {
    expect(queueDetailOf(JOBS[0], '')).toEqual({ kind: 'progress', percent: 26 })
    expect(queueDetailOf(JOBS[1], '')).toEqual({ kind: 'position', position: 2 })
    expect(queueDetailOf(JOBS[2], 'File retenue.')).toEqual({ kind: 'reason', message: 'Partie en cours.' })
    expect(queueDetailOf(job({ state: 'paused', message: '' }), 'File retenue.')).toEqual({ kind: 'reason', message: 'File retenue.' })
  })

  it('le seuil passe des octets aux gigaoctets décimaux, et revient', () => {
    expect(warnGbOf(10_000_000_000)).toBe('10')
    expect(warnGbOf(2_500_000_000)).toBe('2.5')
    expect(warnBytesOf('2.5')).toBe(2_500_000_000)
    expect(warnBytesOf('2,5')).toBe(2_500_000_000)
    expect(warnBytesOf('0')).toBeNull()
    expect(warnBytesOf('-1')).toBeNull()
    expect(warnBytesOf('')).toBeNull()
    expect(warnBytesOf('abc')).toBeNull()
  })

  it('écrit l’instant du moment sur l’horloge du match, comme les tableaux des temps forts', () => {
    // L'axe du film (6:21) compte l'avant-match : seul le chrono du match (5:59) se montre.
    expect(momentClockOf(job({ start_replay_ms: 381_000, start_match_ms: 359_000 }))).toBe('5:59')
    expect(momentClockOf(job({ start_match_ms: 65_000 }))).toBe('1:05')
  })

  it('lit le coup d’envoi comme 0:00, et rend null quand le chrono du match n’est pas lu', () => {
    expect(momentClockOf(job({ start_match_ms: 0 }))).toBe('0:00')
    expect(momentClockOf(job({ start_replay_ms: 381_000, start_match_ms: undefined }))).toBeNull()
  })

  it('donne la durée du moment', () => {
    expect(momentSecondsOf(job({ start_replay_ms: 1000, end_replay_ms: 9000 }))).toBe(8)
  })

  it('affiche la durée du clip que le rendu produira : 8 s au moins, 20 s au plus', () => {
    expect(momentSecondsOf(job({ start_replay_ms: 100_000, end_replay_ms: 105_000 }))).toBe(8)
    expect(momentSecondsOf(job({ start_replay_ms: 100_000, end_replay_ms: 130_000 }))).toBe(20)
  })
})
