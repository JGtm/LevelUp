/** Tests squadPageStatus : la décision rien / occupé / panne et la période du nouvel essai. */
import { describe, expect, it } from 'vitest'
import { DB_BUSY_RETRY_MS } from '@/lib/api/dbBusy'
import { squadPageStatus, squadRetryInterval } from './squadPageStatus.logic'

describe('squadPageStatus', () => {
  it('rien : aucune dégradation, ou seulement des coéquipiers sans note', () => {
    expect(squadPageStatus(undefined)).toBe('none')
    expect(squadPageStatus([])).toBe('none')
    expect(squadPageStatus([{ code: 'teammate_not_tracked', detail: 'A' }, { code: 'teammate_not_synced', detail: 'B' }])).toBe('none')
  })

  it('occupé : db_busy présent', () => {
    expect(squadPageStatus([{ code: 'db_busy' }])).toBe('busy')
  })

  it('panne : un autre code que db_busy et que les coéquipiers sans note', () => {
    expect(squadPageStatus([{ code: 'map_stats' }])).toBe('failure')
  })

  it('occupé prime sur panne', () => {
    expect(squadPageStatus([{ code: 'map_stats' }, { code: 'db_busy' }])).toBe('busy')
  })
})

describe('squadRetryInterval', () => {
  it('5 s tant que db_busy est présent', () => {
    expect(squadRetryInterval([{ code: 'db_busy' }])).toBe(DB_BUSY_RETRY_MS)
    expect(DB_BUSY_RETRY_MS).toBe(5_000)
  })

  it('aucun nouvel essai sinon : réponse complète, panne, absence de donnée', () => {
    expect(squadRetryInterval(undefined)).toBe(false)
    expect(squadRetryInterval([])).toBe(false)
    expect(squadRetryInterval([{ code: 'map_stats' }])).toBe(false)
  })
})
