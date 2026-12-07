import { describe, expect, it, vi } from 'vitest'

import { DB_BUSY_RETRY_MS, dbBusyRefetchInterval, isDbBusyError, withDbBusyRefetch } from './dbBusy'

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

describe("codes de base occupée de l'accueil", () => {
  it.each(['home_page_db_busy', 'home_page_db_recovering'])('reconnaît le 503 %s', (code) => {
    expect(isDbBusyError({ ...BASE_OCCUPEE, code })).toBe(true)
    expect(dbBusyRefetchInterval({ ...BASE_OCCUPEE, code })).toBe(5_000)
  })

  it('ne reconnaît pas ces codes sous un autre statut', () => {
    expect(isDbBusyError({ ...BASE_OCCUPEE, code: 'home_page_db_busy', status: 500 })).toBe(false)
  })
})

describe('withDbBusyRefetch', () => {
  const query = (error: unknown, data?: unknown) => ({ state: { error, data } })

  it('base occupée : 5 s, quel que soit le rythme propre de la requête', () => {
    const interval = withDbBusyRefetch<unknown>(() => 60_000)
    expect(interval(query(BASE_OCCUPEE, { a: 1 }) as never)).toBe(5_000)
  })

  it('sans base occupée : le rythme propre de la requête, ou aucun', () => {
    const propre = withDbBusyRefetch<unknown>(() => 60_000)
    expect(propre(query(null, { a: 1 }) as never)).toBe(60_000)
    expect(propre(query({ status: 500, code: 'internal' }) as never)).toBe(60_000)
    const aucun = withDbBusyRefetch<unknown>(() => false)
    expect(aucun(query(null) as never)).toBe(false)
  })

  it('transmet les données de la requête au rythme propre', () => {
    const propre = vi.fn(() => 30_000)
    withDbBusyRefetch<{ n: number }>(propre)(query(null, { n: 2 }) as never)
    expect(propre).toHaveBeenCalledWith({ n: 2 })
  })
})
