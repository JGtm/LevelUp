/**
 * Mutations d'arc : l'abandon d'un arc appelle la route de suppression (objectifs en cascade) et relit les
 * arcs, les objectifs et la progression d'Ascension, que le bloc « Arc en cours » lit.
 */
import { describe, expect, it, vi, beforeEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { queryKeys } from '@/lib/query/keys'

const deleteArc = vi.fn()
vi.mock('@/lib/prestige', () => ({ prestigeApi: { deleteArc: (...a: unknown[]) => deleteArc(...a) } }))
vi.mock('@/stores/appShellStore', () => ({ useAppShellStore: (sel: (s: { locale: string }) => unknown) => sel({ locale: 'fr' }) }))

import { useDeleteArc } from './useArcs'

beforeEach(() => deleteArc.mockReset())

describe('useDeleteArc', () => {
  it('supprime l arc puis invalide arcs, objectifs et progression', async () => {
    deleteArc.mockResolvedValue(undefined)
    const qc = new QueryClient()
    const spy = vi.spyOn(qc, 'invalidateQueries')
    const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={qc}>{children}</QueryClientProvider>
    const { result } = renderHook(() => useDeleteArc('jgtm', 'halo_infinite'), { wrapper })
    result.current.mutate({ id: 'arc-1', cascade: true })
    await waitFor(() => expect(spy).toHaveBeenCalledTimes(3))
    expect(deleteArc).toHaveBeenCalledWith('arc-1', 'jgtm', true)
    const keys = spy.mock.calls.map((c) => c[0]?.queryKey)
    expect(keys).toContainEqual(queryKeys.arc.listAll('jgtm', 'halo_infinite'))
    expect(keys).toContainEqual(queryKeys.challenge.listAll('jgtm', 'halo_infinite'))
    expect(keys).toContainEqual(queryKeys.ascensionProgressAll('jgtm', 'halo_infinite'))
  })
})
