/**
 * Les commandes de la page « Tâches » sur la préparation 3D du poste (POST /desktop/replay-3d/jobs/...) : passer une
 * demande devant, la retirer ou l'annuler, réessayer un échec ou tous, effacer la liste des échecs. Chacune rend l'état
 * d'ensemble mis à jour (`Replay3DDesktopState`), que le hook range dans la requête de l'état d'ensemble : la page
 * n'attend pas le prochain relevé.
 *
 * Types écrits à la main, comme ceux de `desktop.ts` : routes sous capacité, hors du contrat généré.
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import type { Replay3DDesktopState, Replay3DJobMatch, Replay3DJobQuality } from './desktop'

/** Une demande désignée par son match et sa qualité, comme le serveur l'attend. */
export interface Replay3DJobRef {
  title_slug: string
  match_id: string
  quality: Replay3DJobQuality
}

/** Une commande de la page : `retry` sans `job` relance tous les échecs réessayables. */
export type Replay3DJobCommand =
  | { kind: 'promote' | 'cancel'; job: Replay3DJobRef }
  | { kind: 'retry'; job?: Replay3DJobRef }
  | { kind: 'clear' }

/** La désignation d'une ligne de la page : son match et sa qualité. */
export function jobRefOf(match: Replay3DJobMatch, quality: Replay3DJobQuality): Replay3DJobRef {
  return { title_slug: match.title_slug, match_id: match.match_id, quality }
}

/** La route et le corps de POST d'une commande. */
export function jobRequestOf(cmd: Replay3DJobCommand): { path: string; body: unknown } {
  switch (cmd.kind) {
    case 'promote':
      return { path: '/desktop/replay-3d/jobs/promote', body: cmd.job }
    case 'cancel':
      return { path: '/desktop/replay-3d/jobs/cancel', body: cmd.job }
    case 'retry':
      return { path: '/desktop/replay-3d/jobs/retry', body: cmd.job ? { job: cmd.job } : {} }
    case 'clear':
      return { path: '/desktop/replay-3d/jobs/clear-failures', body: undefined }
  }
}

/** Les commandes des tâches : la réponse du serveur remplace l'état d'ensemble lu, puis il se relit. */
export function useReplay3DJobCommand() {
  const qc = useQueryClient()
  const locale = useAppShellStore((s) => s.locale)
  return useMutation({
    mutationFn: (cmd: Replay3DJobCommand) => {
      const { path, body } = jobRequestOf(cmd)
      return api.post<Replay3DDesktopState>(path, body)
    },
    onSuccess: (state) => {
      qc.setQueryData(queryKeys.replay3dDesktop(locale), state)
      void qc.invalidateQueries({ queryKey: queryKeys.replay3dDesktopAll })
    },
  })
}
