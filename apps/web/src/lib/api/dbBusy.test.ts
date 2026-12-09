import { describe, expect, it, vi } from 'vitest'

import { NetworkFailure } from './client'
import {
  DB_BUSY_RETRY_MS,
  SERVER_ERROR_RETRY_MS,
  classifyApiError,
  dbBusyRefetchInterval,
  isDbBusyError,
  isTransientError,
  withDbBusyRefetch,
} from './dbBusy'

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

describe('classifyApiError — une famille par erreur', () => {
  const api = (status: number, code = 'x') => ({ status, code, message: 'm', retryable: false })

  it('base occupée : 503 et un code de base occupée', () => {
    expect(classifyApiError(BASE_OCCUPEE)).toBe('db_busy')
    expect(classifyApiError({ ...BASE_OCCUPEE, code: 'home_page_db_recovering' })).toBe('db_busy')
  })

  it('passagère : réseau coupé (échec de fetch marqué par le client)', () => {
    expect(classifyApiError(new NetworkFailure('Failed to fetch'))).toBe('transient')
  })

  it('permanente : une TypeError de programmation, même au texte proche', () => {
    expect(classifyApiError(new TypeError("Cannot read properties of undefined (reading 'x')"))).toBe('permanent')
    expect(classifyApiError(new TypeError('Failed to fetch'))).toBe('permanent')
    expect(dbBusyRefetchInterval(new TypeError('x is not a function'), true)).toBe(false)
  })

  it('passagère : délai dépassé', () => {
    expect(classifyApiError(new DOMException('signal timed out', 'TimeoutError'))).toBe('transient')
  })

  it.each([500, 502, 503, 504])('passagère : erreur serveur %i (un 503 sans code de base occupée aussi)', (status) => {
    expect(classifyApiError(api(status))).toBe('transient')
  })

  it.each([400, 401, 403, 404, 408, 409, 422, 429])('permanente : %i remplace la page', (status) => {
    expect(classifyApiError(api(status))).toBe('permanent')
  })

  it('permanente : annulation, erreur de programmation, valeur étrangère', () => {
    expect(classifyApiError(new DOMException('aborted', 'AbortError'))).toBe('permanent')
    expect(classifyApiError(new SyntaxError('Unexpected token'))).toBe('permanent')
    expect(classifyApiError(new Error('boom'))).toBe('permanent')
    expect(classifyApiError(null)).toBe('permanent')
    expect(classifyApiError(undefined)).toBe('permanent')
    expect(classifyApiError('db_busy')).toBe('permanent')
  })

  it('isTransientError : base occupée et passagère oui, permanente non', () => {
    expect(isTransientError(BASE_OCCUPEE)).toBe(true)
    expect(isTransientError(api(500))).toBe(true)
    expect(isTransientError(api(404))).toBe(false)
  })
})

describe('nouvel essai automatique des erreurs passagères', () => {
  it("une erreur passagère d'une page déjà chargée est relancée : 5 s (réseau), 30 s (erreur serveur)", () => {
    expect(dbBusyRefetchInterval({ status: 500, code: 'internal' }, true)).toBe(SERVER_ERROR_RETRY_MS)
    expect(SERVER_ERROR_RETRY_MS).toBe(30_000)
    expect(dbBusyRefetchInterval(new NetworkFailure('Failed to fetch'), true)).toBe(5_000)
  })

  it('sans donnée, seule la base occupée est relancée ; l\'écran d\'erreur garde son bouton', () => {
    expect(dbBusyRefetchInterval({ status: 500, code: 'internal' }, false)).toBe(false)
    expect(dbBusyRefetchInterval(BASE_OCCUPEE, false)).toBe(5_000)
  })

  it('une erreur permanente n\'est jamais relancée', () => {
    expect(dbBusyRefetchInterval({ status: 404, code: 'not_found' }, true)).toBe(false)
    expect(dbBusyRefetchInterval({ status: 403, code: 'forbidden' }, true)).toBe(false)
  })

  it('withDbBusyRefetch : 5xx avec données = 30 s, sans donnée = rythme propre', () => {
    const propre = withDbBusyRefetch<unknown>(() => 60_000)
    expect(propre({ state: { error: { status: 500, code: 'x' }, data: { a: 1 } } } as never)).toBe(30_000)
    expect(propre({ state: { error: { status: 500, code: 'x' }, data: undefined } } as never)).toBe(60_000)
  })
})

describe('statuts de passerelle : page gardée, aucun sondage', () => {
  const api = (status: number) => ({ status, code: 'x', message: 'm', retryable: true })

  it.each([502, 504])('%i reste passagère (bandeau) mais n\'est pas relancée seule', (status) => {
    expect(classifyApiError(api(status))).toBe('transient')
    expect(dbBusyRefetchInterval(api(status), true)).toBe(false)
  })

  it('500 avec données : 30 s ; la base occupée reste relancée toutes les 5 s', () => {
    expect(dbBusyRefetchInterval(api(500), true)).toBe(30_000)
    expect(dbBusyRefetchInterval(api(503), true)).toBe(30_000)
    expect(dbBusyRefetchInterval(BASE_OCCUPEE, true)).toBe(5_000)
  })
})
