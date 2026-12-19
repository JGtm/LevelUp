/**
 * Contrat de la requête des temps forts : le corps que `useHighlightsList` envoie est EXACTEMENT celui que la
 * route Go accepte. Les deux côtés lisent le même exemple, `highlights_scope_request.json` : le test Go
 * (`TestHighlightsScope_CorpsReelDuWeb`) l'envoie à la route et attend 200 ; celui-ci vérifie que le web
 * produit cet exemple, octet pour octet. Si l'un des deux bouge sans l'autre, un test rougit.
 */
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { QueryClientProvider } from '@tanstack/react-query'
import { renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'

const post = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, post: (...args: unknown[]) => post(...args) } }
})

import { createTestQueryClient } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { useHighlightsList } from './useHighlightsList'

const EXEMPLE = resolve(__dirname, '../../../../../go-api/internal/api/handlers/testdata/highlights_scope_request.json')

describe('useHighlightsList : corps de la requête', () => {
  beforeEach(() => {
    post.mockReset()
    post.mockResolvedValue({ summary: {}, table: { items: [], pagination: {} }, available_sort_fields: [] })
    useAppShellStore.setState({ currentTitleSlug: 'halo_infinite', locale: 'fr' })
  })

  it('envoie le corps que la route accepte (exemple partagé avec le test Go)', async () => {
    const exemple = JSON.parse(readFileSync(EXEMPLE, 'utf8')) as {
      filters: Parameters<typeof useHighlightsList>[1]['filters']
      teammate_xuids: string[]
    }
    const client = createTestQueryClient()
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    renderHook(
      () =>
        useHighlightsList(
          'JGtm',
          // Les coéquipiers dans le désordre : le corps les range.
          { filters: exemple.filters, soloSessions: [], teammateXuids: [...exemple.teammate_xuids].reverse() },
          true,
        ),
      { wrapper },
    )
    await waitFor(() => expect(post).toHaveBeenCalledTimes(1))
    const [chemin, corps] = post.mock.calls[0] as [string, unknown]
    expect(chemin).toBe('/players/JGtm/pages/highlights/query')
    expect(corps).toEqual(JSON.parse(readFileSync(EXEMPLE, 'utf8')))
  })
})
