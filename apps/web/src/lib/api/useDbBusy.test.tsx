/**
 * useDbBusy — « base occupée » tenu entre les nouvelles tentatives, sur le vrai `QueryClient`
 * (options par défaut de `app/queryClient.ts`) et des minuteurs simulés.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import { QueryClientProvider, useQuery } from '@tanstack/react-query'

import { queryClient } from '@/app/queryClient'
import { dbBusyView, nextDbBusy, useDbBusy, useDbBusyView, type DbBusyProbe } from './useDbBusy'
import { NetworkFailure } from './client'

const BASE_OCCUPEE = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }
const ERREUR_500 = { status: 500, code: 'internal_error', message: 'boom', retryable: true }

describe('nextDbBusy', () => {
  const pending: DbBusyProbe = { status: 'pending', error: null, failureReason: null, errorUpdatedAt: 0 }

  it('vrai sur la dernière erreur db_busy, faux sur une autre erreur ou un succès', () => {
    expect(nextDbBusy(false, { ...pending, status: 'error', error: BASE_OCCUPEE, errorUpdatedAt: 1 })).toBe(true)
    expect(nextDbBusy(true, { ...pending, status: 'error', error: ERREUR_500, errorUpdatedAt: 1 })).toBe(false)
    expect(nextDbBusy(true, { ...pending, status: 'success' })).toBe(false)
  })

  it('en cours : tenu tant que la requête a déjà échoué, levé par un échec d\'une autre nature', () => {
    expect(nextDbBusy(true, { ...pending, errorUpdatedAt: 1 })).toBe(true)
    expect(nextDbBusy(true, { ...pending, errorUpdatedAt: 1, failureReason: ERREUR_500 })).toBe(false)
    expect(nextDbBusy(false, { ...pending, failureReason: BASE_OCCUPEE })).toBe(true)
  })

  it('une requête neuve (aucune erreur enregistrée) n\'hérite pas de l\'état de la précédente', () => {
    expect(nextDbBusy(true, pending)).toBe(false)
  })
})

describe('dbBusyView', () => {
  it('base occupée sans donnée : la page entière cède la place au message', () => {
    expect(dbBusyView(true, false)).toBe('blocking')
  })
  it('base occupée avec données déjà chargées : la page reste, avec un bandeau', () => {
    expect(dbBusyView(true, true)).toBe('banner')
  })
  it('sans base occupée : rien', () => {
    expect(dbBusyView(false, true)).toBe('none')
    expect(dbBusyView(false, false)).toBe('none')
  })
})

describe('useDbBusy — requête réelle', () => {
  const queryFn = vi.fn()

  function Sonde({ cle }: { cle: string }) {
    const q = useQuery({ queryKey: ['useDbBusy', cle], queryFn: () => queryFn(cle) })
    const busy = useDbBusy(q)
    return <span data-testid="etat">{busy ? 'busy' : q.isPending ? 'chargement' : q.isError ? 'erreur' : 'ok'}</span>
  }

  const monter = (cle: string) => (
    <QueryClientProvider client={queryClient}>
      <Sonde cle={cle} />
    </QueryClientProvider>
  )
  const etat = () => screen.getByTestId('etat').textContent
  const avancer = (ms: number) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })

  beforeEach(() => {
    vi.useFakeTimers()
    queryFn.mockReset()
    queryClient.clear()
  })
  afterEach(() => {
    vi.useRealTimers()
    queryClient.clear()
  })

  it('reste « busy » pendant les essais (rien d\'autre qu\'un succès ne le lève), puis « ok »', async () => {
    let appels = 0
    queryFn.mockImplementation(async () => {
      appels += 1
      await new Promise((resolve) => setTimeout(resolve, 3_000))
      if (appels <= 2) throw BASE_OCCUPEE
      return 'données'
    })
    render(monter('a'))
    expect(etat()).toBe('chargement')
    await avancer(3_100)
    for (let t = 0; t < 8_000; t += 250) {
      expect(etat()).toBe('busy')
      await avancer(250)
    }
    expect(appels).toBe(2)
    await avancer(20_000)
    expect(etat()).toBe('ok')
  })

  it('une erreur d\'une autre nature lève l\'état : la page montre son erreur', async () => {
    let appels = 0
    queryFn.mockImplementation(async () => {
      appels += 1
      if (appels === 1) throw BASE_OCCUPEE
      throw ERREUR_500
    })
    render(monter('b'))
    await avancer(100)
    expect(etat()).toBe('busy')
    // Sondage à 5 s, puis les deux rejeux du 500 (1 s, 2 s) : l'état passe à l'erreur définitive.
    await avancer(5_000 + 1_000 + 2_000 + 100)
    expect(etat()).toBe('erreur')
  })

  it('une autre requête (autre joueur, autre match) ne reprend pas l\'état de la précédente', async () => {
    queryFn.mockImplementation(async (cle: string) => {
      if (cle === 'a') throw BASE_OCCUPEE
      await new Promise((resolve) => setTimeout(resolve, 3_000))
      return 'données'
    })
    const { rerender } = render(monter('a'))
    await avancer(100)
    expect(etat()).toBe('busy')
    rerender(monter('b'))
    expect(etat()).toBe('chargement')
    await avancer(3_100)
    expect(etat()).toBe('ok')
  })
})

describe('useDbBusyView — page déjà chargée', () => {
  function Sonde() {
    const q = useQuery({ queryKey: ['useDbBusyView'], queryFn: () => queryFn(), staleTime: 0 })
    const vue = useDbBusyView(q)
    return <span data-testid="vue">{`${vue}|${String(q.data ?? '')}`}</span>
  }
  const queryFn = vi.fn()
  const avancer = (ms: number) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })

  beforeEach(() => {
    vi.useFakeTimers()
    queryFn.mockReset()
    queryClient.clear()
  })
  afterEach(() => {
    vi.useRealTimers()
    queryClient.clear()
  })

  it('un rechargement qui tombe sur une base occupée garde les données et passe en bandeau, puis revient', async () => {
    let appels = 0
    queryFn.mockImplementation(async () => {
      appels += 1
      if (appels === 2 || appels === 3) throw BASE_OCCUPEE
      return `v${appels}`
    })
    render(
      <QueryClientProvider client={queryClient}>
        <Sonde />
      </QueryClientProvider>,
    )
    await avancer(100)
    expect(screen.getByTestId('vue').textContent).toBe('none|v1')
    await act(async () => { await queryClient.invalidateQueries({ queryKey: ['useDbBusyView'] }) })
    await avancer(100)
    expect(screen.getByTestId('vue').textContent).toBe('banner|v1')
    // Deuxième échec au sondage de 5 s : le bandeau tient, les données aussi.
    await avancer(5_100)
    expect(screen.getByTestId('vue').textContent).toBe('banner|v1')
    // Succès au sondage suivant : le bandeau disparaît, les données sont fraîches.
    await avancer(5_100)
    expect(screen.getByTestId('vue').textContent).toBe('none|v4')
  })
})

describe('useDbBusyView — erreurs passagères autres que la base occupée', () => {
  const queryFn = vi.fn()
  function Sonde() {
    const q = useQuery({ queryKey: ['useDbBusyViewPassagere'], queryFn: () => queryFn(), staleTime: 0 })
    const vue = useDbBusyView(q)
    return <span data-testid="vue">{`${vue}|${String(q.data ?? '')}`}</span>
  }
  const avancer = (ms: number) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })
  const vue = () => screen.getByTestId('vue').textContent

  beforeEach(() => {
    vi.useFakeTimers()
    queryFn.mockReset()
    queryClient.clear()
  })
  afterEach(() => {
    vi.useRealTimers()
    queryClient.clear()
  })

  async function chargerPuisEchouer(erreur: unknown) {
    let appels = 0
    queryFn.mockImplementation(async () => {
      appels += 1
      if (appels === 1) return 'v1'
      if (appels === 2) throw erreur // rechargement raté : aucun rejeu, la page est déjà chargée
      return 'v3'
    })
    render(
      <QueryClientProvider client={queryClient}>
        <Sonde />
      </QueryClientProvider>,
    )
    await avancer(100)
    expect(vue()).toBe('none|v1')
    void queryClient.invalidateQueries({ queryKey: ['useDbBusyViewPassagere'] })
    await avancer(100)
  }

  it.each([
    ['erreur serveur 500 (30 s)', ERREUR_500, 30_000],
    ['réseau coupé (5 s)', new NetworkFailure('Failed to fetch'), 5_000],
    ['délai dépassé (5 s)', new DOMException('signal timed out', 'TimeoutError'), 5_000],
  ])('%s : les données restent, bandeau, puis un seul nouvel essai automatique qui rétablit la page', async (_nom, erreur, delai) => {
    await chargerPuisEchouer(erreur)
    expect(vue()).toBe('banner|v1')
    expect(queryFn).toHaveBeenCalledTimes(2)
    // Rien avant l'échéance : ni rejeu à 1 s et 3 s, ni sondage plus court.
    await avancer(delai - 1_000)
    expect(vue()).toBe('banner|v1')
    expect(queryFn).toHaveBeenCalledTimes(2)
    // Nouvel essai automatique : succès, le bandeau disparaît.
    await avancer(1_100)
    expect(vue()).toBe('none|v3')
    expect(queryFn).toHaveBeenCalledTimes(3)
  })

  it('404 : la page est remplacée (aucun bandeau, aucun nouvel essai)', async () => {
    await chargerPuisEchouer({ status: 404, code: 'match_not_found', message: 'absent', retryable: false })
    expect(vue()).toBe('none|v1')
    const appels = queryFn.mock.calls.length
    await avancer(20_000)
    expect(queryFn.mock.calls.length).toBe(appels)
  })
})
