/**
 * useClipQueueCommands — LES GESTES DE L'ADMINISTRATION SUR LA FILE DES CLIPS : annuler un clip
 * (POST /desktop/clips/cancel) et régler le seuil d'avertissement de la place occupée (POST /desktop/clips/settings).
 * Chacun rend l'état d'ensemble de la file (`ClipQueueState`), que le hook range dans la requête lue : la page
 * n'attend pas la prochaine relecture, et la pastille de « Galerie » suit.
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import type { ClipQueueState } from './types'

/** Un geste sur la file : annuler un clip, ou régler le seuil d'avertissement (en octets). */
export type ClipQueueCommand = { kind: 'cancel'; jobId: string } | { kind: 'warn'; warnBytes: number }

/** La route et le corps de POST d'un geste. */
export function clipCommandRequestOf(cmd: ClipQueueCommand): { path: string; body: unknown } {
  switch (cmd.kind) {
    case 'cancel':
      return { path: '/desktop/clips/cancel', body: { job_id: cmd.jobId } }
    case 'warn':
      return { path: '/desktop/clips/settings', body: { warn_bytes: cmd.warnBytes } }
  }
}

export function useClipQueueCommand() {
  const qc = useQueryClient()
  const locale = useAppShellStore((s) => s.locale)
  return useMutation({
    mutationFn: (cmd: ClipQueueCommand) => {
      const { path, body } = clipCommandRequestOf(cmd)
      return api.post<ClipQueueState>(path, body)
    },
    onSuccess: (state) => {
      qc.setQueryData(queryKeys.clipQueue(locale), state)
      void qc.invalidateQueries({ queryKey: queryKeys.clipQueueAll })
    },
  })
}
