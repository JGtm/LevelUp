/**
 * Politique de rejeu des requêtes (plan perf 2026-09-23, D3.3) : une passerelle coupée
 * (502) ou en délai dépassé (504) n'est jamais rejouée — le 2026-09-23, chaque rejeu d'une
 * page Escouade tronquée relançait le même calcul lourd côté serveur. Les erreurs serveur
 * (500) et les 503 ordinaires gardent leurs deux nouvelles tentatives ; la base occupée
 * (503 `db_busy`) n'est pas rejouée aussitôt : le sondage de 5 s la relance.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { QueryObserver } from '@tanstack/react-query'
import { queryClient } from './queryClient'
import { NetworkFailure } from '@/lib/api/client'

type RetryDecision = (failureCount: number, error: unknown) => boolean

function retryPolicy(): RetryDecision {
  const retry = queryClient.getDefaultOptions().queries?.retry
  expect(typeof retry).toBe('function')
  return retry as RetryDecision
}

describe('queryClient — rejeu des requêtes', () => {
  it('ne rejoue ni un 502 ni un 504 (passerelle)', () => {
    const retry = retryPolicy()
    expect(retry(0, { status: 502, code: 'unknown_error', retryable: true })).toBe(false)
    expect(retry(0, { status: 504, code: 'unknown_error', retryable: true })).toBe(false)
  })

  it('rejoue deux fois un 500 et un 503 ordinaire, pas une troisième', () => {
    const retry = retryPolicy()
    for (const error of [
      { status: 500, retryable: true },
      { status: 503, retryable: true },
      { status: 503, code: 'capability_not_supported', retryable: false },
    ]) {
      expect(retry(0, error)).toBe(true)
      expect(retry(1, error)).toBe(true)
      expect(retry(2, error)).toBe(false)
    }
  })

  it('ne rejoue pas aussitôt une base occupée (503 db_busy) : le sondage de 5 s relance', () => {
    const retry = retryPolicy()
    const baseOccupee = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }
    expect(retry(0, baseOccupee)).toBe(false)
    expect(retry(1, baseOccupee)).toBe(false)
  })

  it('ne rejoue jamais une erreur client (4xx)', () => {
    const retry = retryPolicy()
    for (const status of [400, 401, 403, 404, 409, 422]) {
      expect(retry(0, { status, retryable: false })).toBe(false)
    }
  })

  it('ne rejoue pas une erreur de programmation (TypeError nue)', () => {
    const retry = retryPolicy()
    expect(retry(0, new TypeError("Cannot read properties of undefined (reading 'x')"))).toBe(false)
  })

  it('rejoue une erreur réseau sans statut (deux fois)', () => {
    const retry = retryPolicy()
    const network = new NetworkFailure('Failed to fetch')
    expect(retry(0, network)).toBe(true)
    expect(retry(1, network)).toBe(true)
    expect(retry(2, network)).toBe(false)
  })
})

describe('queryClient — nouvel essai quand la base est occupée (db_busy)', () => {
  const BASE_OCCUPEE = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }

  type IntervalDecision = (query: { state: { error: unknown } }) => number | false | undefined

  function intervalPolicy(): IntervalDecision {
    const interval = queryClient.getDefaultOptions().queries?.refetchInterval
    expect(typeof interval).toBe('function')
    return interval as unknown as IntervalDecision
  }

  afterEach(() => {
    vi.useRealTimers()
    queryClient.clear()
  })

  it('5 s sur erreur db_busy, aucun rechargement sur toute autre erreur ou sans erreur', () => {
    const interval = intervalPolicy()
    expect(interval({ state: { error: BASE_OCCUPEE } })).toBe(5_000)
    expect(interval({ state: { error: { ...BASE_OCCUPEE, code: 'capability_not_supported' } } })).toBe(false)
    expect(interval({ state: { error: { status: 500, code: 'internal_error' } } })).toBe(false)
    expect(interval({ state: { error: new NetworkFailure('Failed to fetch') } })).toBe(false)
    expect(interval({ state: { error: null } })).toBe(false)
  })

  it('une requête en db_busy se relance toutes les 5 s, puis cesse de sonder une fois rétablie', async () => {
    vi.useFakeTimers()
    let busy = true
    const queryFn = vi.fn(async () => {
      if (busy) throw BASE_OCCUPEE
      return 'ok'
    })
    const observer = new QueryObserver(queryClient, { queryKey: ['db-busy-poll'], queryFn, retry: false })
    const unsubscribe = observer.subscribe(() => {})
    try {
      await vi.advanceTimersByTimeAsync(0)
      expect(queryFn).toHaveBeenCalledTimes(1)
      expect(observer.getCurrentResult().isError).toBe(true)

      await vi.advanceTimersByTimeAsync(4_999)
      expect(queryFn).toHaveBeenCalledTimes(1)
      await vi.advanceTimersByTimeAsync(1)
      expect(queryFn).toHaveBeenCalledTimes(2)
      await vi.advanceTimersByTimeAsync(5_000)
      expect(queryFn).toHaveBeenCalledTimes(3)

      busy = false
      await vi.advanceTimersByTimeAsync(5_000)
      expect(queryFn).toHaveBeenCalledTimes(4)
      expect(observer.getCurrentResult().data).toBe('ok')

      // Rétablie : plus de sondage.
      await vi.advanceTimersByTimeAsync(60_000)
      expect(queryFn).toHaveBeenCalledTimes(4)
    } finally {
      unsubscribe()
    }
  })

  it('une autre erreur (500) ne déclenche aucun sondage', async () => {
    vi.useFakeTimers()
    const queryFn = vi.fn(async () => {
      throw { status: 500, code: 'internal_error', message: 'boom', retryable: true }
    })
    const observer = new QueryObserver(queryClient, { queryKey: ['db-busy-500'], queryFn, retry: false })
    const unsubscribe = observer.subscribe(() => {})
    try {
      await vi.advanceTimersByTimeAsync(60_000)
      expect(queryFn).toHaveBeenCalledTimes(1)
    } finally {
      unsubscribe()
    }
  })
})

describe('queryClient — rechargement d\'une page déjà chargée qui échoue sur une erreur 500', () => {
  const ERREUR_500 = { status: 500, code: 'internal_error', message: 'boom', retryable: true }

  afterEach(() => {
    vi.useRealTimers()
    queryClient.clear()
  })

  /** Une requête qui réussit au premier appel puis échoue en 500, avec le rejeu et le sondage du client. */
  function chargeePuisEnEchec(key: string) {
    let appels = 0
    const queryFn = vi.fn(async () => {
      appels += 1
      if (appels === 1) return 'v1'
      throw ERREUR_500
    })
    const observer = new QueryObserver(queryClient, { queryKey: [key], queryFn })
    return { queryFn, observer }
  }

  it('un seul appel par essai (aucun rejeu) et un essai toutes les 30 s, pas toutes les 5 s', async () => {
    vi.useFakeTimers()
    const { queryFn, observer } = chargeePuisEnEchec('page-chargee-500')
    const unsubscribe = observer.subscribe(() => {})
    try {
      await vi.advanceTimersByTimeAsync(0)
      expect(queryFn).toHaveBeenCalledTimes(1)
      await observer.refetch()
      expect(queryFn).toHaveBeenCalledTimes(2)
      // Ni rejeu à 1 s et 3 s, ni sondage à 5 s.
      await vi.advanceTimersByTimeAsync(29_000)
      expect(queryFn).toHaveBeenCalledTimes(2)
      await vi.advanceTimersByTimeAsync(1_000)
      expect(queryFn).toHaveBeenCalledTimes(3)
      await vi.advanceTimersByTimeAsync(30_000)
      expect(queryFn).toHaveBeenCalledTimes(4)
      expect(observer.getCurrentResult().data).toBe('v1')
    } finally {
      unsubscribe()
    }
  })

  it('le chargement initial d\'une requête sans donnée garde ses deux rejeux', async () => {
    vi.useFakeTimers()
    const queryFn = vi.fn(async () => {
      throw ERREUR_500
    })
    const observer = new QueryObserver(queryClient, { queryKey: ['premier-chargement-500'], queryFn })
    const unsubscribe = observer.subscribe(() => {})
    try {
      await vi.advanceTimersByTimeAsync(10_000)
      expect(queryFn).toHaveBeenCalledTimes(3)
      expect(observer.getCurrentResult().isError).toBe(true)
    } finally {
      unsubscribe()
    }
  })

  it('la base occupée reste relancée toutes les 5 s', () => {
    const interval = queryClient.getDefaultOptions().queries?.refetchInterval as unknown as (q: {
      state: { error: unknown; data: unknown }
    }) => number | false
    const busy = { status: 503, code: 'db_busy', message: 'busy', retryable: true }
    expect(interval({ state: { error: busy, data: 'v1' } })).toBe(5_000)
    expect(interval({ state: { error: ERREUR_500, data: 'v1' } })).toBe(30_000)
  })
})
