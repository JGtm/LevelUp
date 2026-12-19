/**
 * useMatchEndMs — la fin du match lue sur le film : le bord commun des cinq graphiques de l'onglet Chronologie.
 */
import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { ReplayDocument } from '@/lib/api/types'

const artefact = vi.hoisted(() => ({ current: undefined as unknown }))
vi.mock('@/lib/replay/queries', () => ({
  useMatchReplay: () => ({ data: artefact.current }),
}))

const { normalizeReplayDocument } = await import('@/lib/replay/replayNormalize')
const { useMatchEndMs } = await import('./useMatchEndMs')

function poser(over: Partial<ReplayDocument> | null) {
  artefact.current = over
    ? normalizeReplayDocument({ frameCount: 4985, frameIntervalMs: 100, originMs: 12_000, ...over } as unknown as ReplayDocument)
    : undefined
}

describe('useMatchEndMs', () => {
  it('rend l’instant de la dernière image, compté depuis le coup d’envoi', () => {
    poser({})
    const { result } = renderHook(() => useMatchEndMs('joueur', 'm1', true, 30_000))
    // image 4984 × 100 ms = 498 400 ms de film ; le film commence 18 s avant le coup d'envoi.
    expect(result.current).toBe(498_400 + 12_000 - 30_000)
  })

  it('ne rend rien sans film', () => {
    poser(null)
    const { result } = renderHook(() => useMatchEndMs('joueur', 'm1', false, 30_000))
    expect(result.current).toBeUndefined()
  })

  it('ne rend rien quand l’origine du film n’est pas publiée (garde d’horloge)', () => {
    poser({ originMs: undefined } as never)
    const { result } = renderHook(() => useMatchEndMs('joueur', 'm1', true, 30_000))
    expect(result.current).toBeUndefined()
  })
})
