/**
 * TanStack Query — la limite d'historique d'un titre : PATCH /profiles/{joueur}/titles/{titre}/history-limit.
 * Le serveur valide et range la limite dans la fiche du profil suivi ; une fois rangée, l'état de l'historique
 * du joueur (toutes langues) est relu pour que le libellé et l'état suivent.
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type { HistoryLimit, TitleHistoryLimitResult } from '@/lib/api/types'
import { queryKeys } from '@/lib/query/keys'

export function useSetHistoryLimit(playerSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ titleSlug, limit }: { titleSlug: string; limit: HistoryLimit }) =>
      api.patch<TitleHistoryLimitResult>(
        `/profiles/${encodeURIComponent(playerSlug)}/titles/${encodeURIComponent(titleSlug)}/history-limit`,
        limit,
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: queryKeys.historySyncStatusOfPlayer(playerSlug) })
    },
  })
}
