import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { api, setApiTitleSlug } from '@/lib/api/client'
import { refreshAfterScoreRecompute } from './scoreRecompute'

const invalidations = (client: QueryClient) => vi.spyOn(client, 'invalidateQueries').mockResolvedValue(undefined)

beforeEach(() => {
  setApiTitleSlug('halo_infinite')
  vi.useFakeTimers()
})

afterEach(() => {
  setApiTitleSlug(null)
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('refreshAfterScoreRecompute', () => {
  it('relit les pages une fois, quand le recalcul est fini', async () => {
    const client = new QueryClient()
    const invalidate = invalidations(client)
    const get = vi
      .spyOn(api, 'get')
      .mockResolvedValueOnce({ running: true })
      .mockResolvedValueOnce({ running: true })
      .mockResolvedValueOnce({ running: false })

    const done = refreshAfterScoreRecompute(client, 'JGtm')
    await vi.advanceTimersByTimeAsync(4_000)
    expect(get).toHaveBeenCalledTimes(2)
    expect(invalidate).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(2_000)
    await done
    expect(get).toHaveBeenLastCalledWith('/players/JGtm/score-recompute')
    expect(invalidate).toHaveBeenCalledOnce()
  })

  it('un seul suivi par joueur', async () => {
    const client = new QueryClient()
    const invalidate = invalidations(client)
    const get = vi.spyOn(api, 'get').mockResolvedValue({ running: false })

    const suivis = [refreshAfterScoreRecompute(client, 'JGtm'), refreshAfterScoreRecompute(client, 'JGtm')]
    await vi.advanceTimersByTimeAsync(2_000)
    await Promise.all(suivis)
    expect(get).toHaveBeenCalledOnce()
    expect(invalidate).toHaveBeenCalledOnce()
  })

  it('changer de titre suspend le suivi, sans le terminer ni bloquer celui de l autre titre', async () => {
    const client = new QueryClient()
    const invalidate = invalidations(client)
    const get = vi.spyOn(api, 'get').mockResolvedValue({ running: false })

    const premier = refreshAfterScoreRecompute(client, 'JGtm')
    setApiTitleSlug('halo_5')
    await vi.advanceTimersByTimeAsync(6_000)
    expect(get).not.toHaveBeenCalled()

    const second = refreshAfterScoreRecompute(client, 'JGtm')
    await vi.advanceTimersByTimeAsync(2_000)
    await second
    expect(invalidate).toHaveBeenCalledOnce()

    setApiTitleSlug('halo_infinite')
    await vi.advanceTimersByTimeAsync(2_000)
    await premier
    expect(invalidate).toHaveBeenCalledTimes(2)
  })

  it('une lecture en échec ne termine pas le suivi ; cinq de suite l arrêtent, pages relues', async () => {
    const client = new QueryClient()
    const invalidate = invalidations(client)
    const get = vi
      .spyOn(api, 'get')
      .mockRejectedValueOnce({ status: 503 })
      .mockResolvedValueOnce({ running: true })
      .mockRejectedValue(new TypeError('Failed to fetch'))

    const done = refreshAfterScoreRecompute(client, 'JGtm')
    await vi.advanceTimersByTimeAsync(12_000)
    expect(invalidate).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(2_000)
    await done
    expect(get).toHaveBeenCalledTimes(7)
    expect(invalidate).toHaveBeenCalledOnce()
  })
})
