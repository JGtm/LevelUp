import { describe, expect, it } from 'vitest'

import { DB_BUSY_RETRY_MS, dbBusyRefetchInterval, isDbBusyError } from './dbBusy'

const BASE_OCCUPEE = { code: 'db_busy', message: 'database is currently busy, please retry', retryable: true, status: 503 }

describe('isDbBusyError', () => {
  it('reconnaît un 503 de code db_busy', () => {
    expect(isDbBusyError(BASE_OCCUPEE)).toBe(true)
  })

  it('ne reconnaît pas un autre 503 (route absente, service non câblé)', () => {
    expect(isDbBusyError({ ...BASE_OCCUPEE, code: 'capability_not_supported' })).toBe(false)
    expect(isDbBusyError({ ...BASE_OCCUPEE, code: 'unknown_error' })).toBe(false)
  })

  it('ne reconnaît pas le code db_busy sous un autre statut', () => {
    expect(isDbBusyError({ ...BASE_OCCUPEE, status: 500 })).toBe(false)
    expect(isDbBusyError({ code: 'db_busy' })).toBe(false)
  })

  it('ne reconnaît pas une erreur réseau, une Error ordinaire ni une absence d\'erreur', () => {
    expect(isDbBusyError(new TypeError('Failed to fetch'))).toBe(false)
    expect(isDbBusyError(new Error('db_busy'))).toBe(false)
    expect(isDbBusyError(null)).toBe(false)
    expect(isDbBusyError(undefined)).toBe(false)
    expect(isDbBusyError('db_busy')).toBe(false)
  })
})

describe('dbBusyRefetchInterval', () => {
  it('5 s tant que la dernière erreur est une base occupée, rien sinon', () => {
    expect(DB_BUSY_RETRY_MS).toBe(5_000)
    expect(dbBusyRefetchInterval(BASE_OCCUPEE)).toBe(5_000)
    expect(dbBusyRefetchInterval({ ...BASE_OCCUPEE, status: 500, code: 'internal' })).toBe(false)
    expect(dbBusyRefetchInterval(null)).toBe(false)
  })
})
