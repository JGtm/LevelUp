/**
 * TanStack Query de la préparation 3D du POSTE (application de bureau, capacité `can_use_game_install`) :
 * l'état d'ensemble (GET /desktop/replay-3d/state : place occupée, plafond, espace libre, cartes construites, et le
 * détail des tâches : préparation en cours, file, échecs récents, derniers prêts) et « Libérer l'espace »
 * (POST /desktop/replay-3d/purge), lus par l'onglet Jeux des réglages, par le bandeau « place insuffisante » de la page
 * de rejeu et par l'onglet « Tâches » de l'administration (commandes : `jobs.ts`).
 *
 * Types écrits à la main : ces routes ne sont montées que sous la capacité et n'entrent pas dans le contrat
 * généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts). Les noms suivent ceux de
 * `domain/replay_3d_state.go`. Les textes (`message`) arrivent résolus dans la langue de la requête.
 *
 * L'état se relit toutes les 3 s tant que la file travaille ; au repos, jamais, sauf pour un lecteur qui demande une
 * relecture lente (l'onglet « Tâches », où une préparation automatique peut démarrer pendant qu'il est ouvert).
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

/** Qualité d'une préparation. */
export type Replay3DJobQuality = 'standard' | 'high'

/** Le match d'un travail de préparation, avec ce que le registre en dit (carte et mode vides tant qu'il n'a pas été lu). */
export interface Replay3DJobMatch {
  title_slug: string
  match_id: string
  /** Joueur dont le jeton sert aux lectures de l'API Halo ; vide pour un match noté avant son suivi. */
  xuid: string
  map_name: string
  mode_name: string
  /** Fin du match, ISO 8601, quand le registre la donne. */
  played_at?: string
}

/** La préparation que la boucle traite en ce moment. */
export interface Replay3DJobActive {
  match: Replay3DJobMatch
  quality: Replay3DJobQuality
  step: 'registering' | 'building'
  /** Avancement de la construction, de 0 à 1 (étape `building` seulement). */
  progress: number
  /** Début de la préparation, ISO 8601. */
  started_at: string
  /** Texte de l'étape, dans la langue de la requête. */
  message: string
}

/** Une demande qui attend dans la file. */
export interface Replay3DJobQueued {
  /** Rang dans la file (1 = la suivante). */
  position: number
  match: Replay3DJobMatch
  quality: Replay3DJobQuality
  /** Demande du joueur ; faux : préparation automatique. */
  requested: boolean
  /** Ce que la demande attend : la fin de la partie, ou l'arrivée du film à l'archive. */
  waiting_for?: 'game' | 'film'
  /** Heure de la prochaine tentative (ISO 8601), quand la demande attend le film. */
  next_attempt_at?: string
}

/** Une préparation qui a échoué ou que le manque de place a refusée. */
export interface Replay3DJobFailed {
  match: Replay3DJobMatch
  quality: Replay3DJobQuality
  /** Cause en clair, dans la langue de la requête. */
  message: string
  /** Un nouvel essai peut aboutir et le joueur du match est connu. */
  retryable: boolean
  failed_at: string
}

/** Un rejeu 3D préparé. */
export interface Replay3DJobDone {
  match: Replay3DJobMatch
  quality: Replay3DJobQuality
  finished_at: string
  /** Durée de la préparation en millisecondes ; zéro quand elle n'a pas été mesurée. */
  duration_ms: number
}

/** L'état d'ensemble de la préparation 3D du poste. */
export interface Replay3DDesktopState {
  libraries: Replay3DLibrariesState
  /** Demandes en file, demande en cours comprise. */
  queue_length: number
  maps: Replay3DMapEntry[]
  /** Place des cartes et des calques de leurs matchs, en octets. */
  maps_bytes: number
  /** Place du dépôt de textures que les calques des cartes partagent, en octets ; elle compte dans le plafond. */
  textures_bytes: number
  /** Place des cartes et du dépôt de textures au-dessus du plafond, en octets ; zéro quand le plafond est tenu. */
  over_cap_bytes: number
  /** Place des bibliothèques communes, jamais supprimées, en octets. */
  libraries_bytes: number
  cap_bytes: number
  /** Espace libre du disque qui porte le dossier des fichiers 3D, en octets. */
  free_bytes: number
  /** Préparation en cours ; absente quand la boucle est au repos. */
  active?: Replay3DJobActive
  /** File ordonnée des demandes qui attendent, la suivante d'abord. */
  queue: Replay3DJobQueued[]
  /** Échecs récents, le plus récent d'abord (liste bornée). */
  failures: Replay3DJobFailed[]
  /** Échecs que l'index tient, au-delà de la liste bornée. */
  failures_total: number
  /** Rejeux 3D prêts que l'index tient, au-delà de la liste bornée. */
  ready_total: number
  /** Derniers rejeux 3D préparés, le plus récent d'abord. */
  recent: Replay3DJobDone[]
  /**
   * Présent quand ce serveur travaille sur son dossier par défaut des fichiers 3D parce qu'un autre serveur a rangé,
   * dans le dossier choisi, des fichiers d'une version plus récente : le texte, dans la langue de la requête.
   */
  format_notice?: string
}

/** Le corps de POST /desktop/replay-3d/purge ; sans clé, la purge retire les plus anciennes cartes jusqu'à retrouver la place. */
export interface Replay3DPurgeRequest {
  map_key?: string
  match_id?: string
}

/** La réponse de la purge : le texte à afficher. */
export interface Replay3DPurgeResult {
  message: string
  /** Faux quand la libération n'a pas rendu la place d'une construction (le disque est plein pour une autre raison). */
  satisfied: boolean
}

/** Période de relecture de l'état pendant que la file travaille, en ms. */
export const REPLAY_3D_DESKTOP_POLL_MS = 3_000

/** Période de relecture de l'état quand la file est au repos et que le lecteur demande une relecture lente, en ms. */
export const REPLAY_3D_DESKTOP_IDLE_POLL_MS = 15_000

/** La file travaille : une demande est en file ou en cours, ou les bibliothèques se construisent. */
export function desktopWorking(state: Replay3DDesktopState | undefined): boolean {
  return !!state && (state.queue_length > 0 || state.libraries.state === 'building')
}

/** Période de relecture de l'état : rapide tant que la file travaille, `idlePollMs` au repos (aucune relecture sans lui). */
export function desktopPollInterval(state: Replay3DDesktopState | undefined, idlePollMs?: number): number | false {
  if (desktopWorking(state)) return REPLAY_3D_DESKTOP_POLL_MS
  return idlePollMs ?? false
}

/**
 * L'état d'ensemble ; `enabled` : la capacité de déploiement est vraie et le réglage actif ; `idlePollMs` : relire
 * aussi à ce rythme quand la file est au repos.
 */
export function useReplay3DDesktopState(enabled: boolean, idlePollMs?: number) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.replay3dDesktop(locale),
    queryFn: () => api.get<Replay3DDesktopState>('/desktop/replay-3d/state'),
    enabled,
    refetchInterval: (query) => desktopPollInterval(query.state.data, idlePollMs),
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
