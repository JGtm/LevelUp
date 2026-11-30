/**
 * TanStack Query de la préparation 3D du POSTE (application de bureau, capacité `can_use_game_install`) :
 * l'état d'ensemble (GET /desktop/replay-3d/state : file, place occupée, plafond, espace libre, cartes
 * construites) et « Libérer l'espace » (POST /desktop/replay-3d/purge), lus par l'onglet Jeux des réglages et par
 * le bandeau « place insuffisante » de la page de rejeu.
 *
 * Types écrits à la main : ces routes ne sont montées que sous la capacité et n'entrent pas dans le contrat
 * généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts). Les noms suivent ceux de
 * `domain/replay_3d_state.go`. Les textes (`message`) arrivent résolus dans la langue de la requête.
 *
 * L'état se relit toutes les 3 s tant que la file travaille, jamais sinon.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

/** Une carte construite que « Libérer l'espace » peut retirer. */
export interface Replay3DMapEntry {
  map_key: string
}

/** L'état des bibliothèques communes (armes, armures, bras, peintures). */
export interface Replay3DLibrariesState {
  state: 'unavailable' | 'absent' | 'queued' | 'building' | 'ready' | 'outdated' | 'failed' | 'no_space'
  message: string
}

/** L'état d'ensemble de la préparation 3D du poste. */
export interface Replay3DDesktopState {
  libraries: Replay3DLibrariesState
  /** Demandes en file, demande en cours comprise. */
  queue_length: number
  maps: Replay3DMapEntry[]
  /** Place des cartes et des calques de leurs matchs, en octets. */
  maps_bytes: number
  /** Place des cartes au-dessus du plafond, en octets ; zéro quand le plafond est tenu. */
  over_cap_bytes: number
  /** Place des bibliothèques communes, jamais supprimées, en octets. */
  libraries_bytes: number
  cap_bytes: number
  /** Espace libre du disque qui porte le dossier des fichiers 3D, en octets. */
  free_bytes: number
}

/** Le corps de POST /desktop/replay-3d/purge ; sans clé, la purge retire les plus anciennes cartes jusqu'à retrouver la place. */
export interface Replay3DPurgeRequest {
  map_key?: string
  match_id?: string
}

/** La réponse de la purge : le texte à afficher. */
export interface Replay3DPurgeResult {
  message: string
}

/** Période de relecture de l'état pendant que la file travaille, en ms. */
export const REPLAY_3D_DESKTOP_POLL_MS = 3_000

/** La file travaille : une demande est en file ou en cours, ou les bibliothèques se construisent. */
export function desktopWorking(state: Replay3DDesktopState | undefined): boolean {
  return !!state && (state.queue_length > 0 || state.libraries.state === 'building')
}

/** L'état d'ensemble ; `enabled` : la capacité de déploiement est vraie et le réglage actif. */
export function useReplay3DDesktopState(enabled: boolean) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.replay3dDesktop(locale),
    queryFn: () => api.get<Replay3DDesktopState>('/desktop/replay-3d/state'),
    enabled,
    refetchInterval: (query) => (desktopWorking(query.state.data) ? REPLAY_3D_DESKTOP_POLL_MS : false),
    staleTime: 10_000,
  })
}

/** « Libérer l'espace » : relit l'état d'ensemble une fois la purge faite. */
export function useReplay3DPurge() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (req: Replay3DPurgeRequest = {}) => api.post<Replay3DPurgeResult>('/desktop/replay-3d/purge', req),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: queryKeys.replay3dDesktopAll })
    },
  })
}
