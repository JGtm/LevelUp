/**
 * useHighlightsList — la page courante de la liste des temps forts : le périmètre, la page et le tri
 * demandés, la lecture, et les lignes prêtes pour le tableau.
 *
 * La page revient à la première dès que le périmètre change (filtre, session, composition) ou que le tri
 * change : une page 3 d'un autre périmètre n'existe peut-être pas. Le retour se déduit de la clé du
 * périmètre, sans effet : la page n'est retenue que pour la clé qui l'a posée.
 */
import { useCallback, useMemo, useState } from 'react'
import type { SortingState } from '@tanstack/react-table'

import {
  buildHighlightsRequest,
  highlightRows,
  highlightsScopeKey,
  HIGHLIGHTS_SORTING_DEFAUT,
  type HighlightsScope,
} from './highlightsLogic'
import { useHighlightsScope } from './queries'

export function useHighlightsList(playerSlug: string, scope: HighlightsScope, enabled: boolean) {
  const scopeKey = highlightsScopeKey(scope)
  const [pageDe, setPageDe] = useState({ scopeKey, page: 1 })
  const [sorting, setSortingBrut] = useState<SortingState>(HIGHLIGHTS_SORTING_DEFAUT)
  const page = pageDe.scopeKey === scopeKey ? pageDe.page : 1

  const setPage = useCallback((next: number) => setPageDe({ scopeKey, page: next }), [scopeKey])
  const setSorting = useCallback(
    (next: SortingState) => {
      setSortingBrut(next)
      setPageDe({ scopeKey, page: 1 })
    },
    [scopeKey],
  )

  // Le périmètre est lu à travers sa clé : un objet neuf à chaque rendu ne relance pas la lecture.
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `scopeKey` porte tout ce que `scope` contient
  const request = useMemo(() => buildHighlightsRequest(scope, page, sorting), [scopeKey, page, sorting])
  const query = useHighlightsScope(playerSlug, request, enabled)
  const rows = useMemo(() => highlightRows(query.data?.table.items), [query.data])

  return { query, rows, page, setPage, sorting, setSorting }
}
