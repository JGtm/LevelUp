/**
 * TanStack Query du rejeu 3D d'un match (application de bureau, capacité `can_use_game_install`) : l'état de la
 * préparation aux deux qualités (GET .../replay/3d/state), la demande et l'annulation (POST .../replay/3d/prepare
 * et .../replay/3d/cancel, qui rendent l'état à jour), et le document complet que la scène lit
 * (GET .../replay/3d/document, D-35).
 *
 * Types écrits à la main : ces routes ne sont montées que sous la capacité et n'entrent pas dans le contrat
 * généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts). Les noms suivent ceux de
 * `domain/replay_3d_state.go`.
 *
 * L'état se relit toutes les 3 s tant qu'une qualité est en file ou en construction, jamais sinon. Le texte
 * `message` arrive résolu dans la langue de la requête : il s'affiche tel quel, la langue scope la clé.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import { sceneDocumentOf, type FullReplayJson } from './sceneDocument'

/** Les qualités d'une préparation. */
export type Replay3DQuality = 'standard' | 'high'

/** Les états d'un match à une qualité : des codes, que la page habille. */
export type Replay3DBuildState =
  | 'unavailable'
  | 'absent'
  | 'queued'
  | 'building'
  | 'ready'
  | 'outdated'
  | 'failed'
  | 'no_space'

/** Raison d'un échec (état `failed` seulement). */
export type Replay3DFailureReason = 'map_unknown' | 'game_files_missing' | 'build_failed' | 'film_missing'

/** L'état d'un match pour une qualité. */
export interface Replay3DQualityState {
  state: Replay3DBuildState
  /** Rang dans la file de LevelUp (1 = le suivant) ; 0 hors file. */
  position: number
  /** Étape en cours (état `building` seulement). */
  step?: 'registering' | 'building'
  /** Avancement de la construction, de 0 à 1 (étape `building` seulement). */
  progress: number
  /** La file automatique attend la fin de la partie en cours. */
  waiting_for_game: boolean
  reason?: Replay3DFailureReason
  /** Un nouvel essai peut aboutir (état `failed` seulement). */
  retryable: boolean
  /** Place qui manque sur le disque, en octets (état `no_space` seulement). */
  missing_bytes: number
  /** Texte à afficher, dans la langue de la requête ; vide quand l'état se passe de texte. */
  message: string
}

/** L'état d'un match aux deux qualités. */
export interface Replay3DMatchState {
  standard: Replay3DQualityState
  high: Replay3DQualityState
}

/** Période de relecture de l'état pendant l'attente, en ms. */
export const REPLAY_3D_POLL_MS = 3_000

/** Une qualité attend le serveur : en file ou en construction. */
export function qualityInFlight(q: Replay3DQualityState | undefined): boolean {
  return q?.state === 'queued' || q?.state === 'building'
}

/** Le match attend le serveur à l'une de ses deux qualités. */
export function matchInFlight(state: Replay3DMatchState | undefined): boolean {
  return !!state && (qualityInFlight(state.standard) || qualityInFlight(state.high))
}

function replay3dPath(playerSlug: string, matchId: string, leaf: 'state' | 'prepare' | 'cancel' | 'document'): string {
  return `/players/${playerSlug}/matches/${matchId}/replay/3d/${leaf}`
}

/** L'état de la préparation 3D d'un match. `enabled` : la 3D est offerte (capacités, réglage actif, scène compilée). */
export function useReplay3dState(playerSlug: string, matchId: string, enabled: boolean) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.matchReplay3dState(playerSlug, titleSlug, matchId, locale),
    queryFn: () => api.get<Replay3DMatchState>(replay3dPath(playerSlug, matchId, 'state')),
    enabled: enabled && !!playerSlug && !!matchId,
    refetchInterval: (query) => (matchInFlight(query.state.data) ? REPLAY_3D_POLL_MS : false),
    staleTime: 0,
  })
}

/** Demande (`prepare`) ou annule (`cancel`) la préparation d'une qualité ; l'état rendu remplace celui du cache. */
export function useReplay3dCommand(playerSlug: string, matchId: string, command: 'prepare' | 'cancel') {
  const qc = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  return useMutation({
    mutationFn: (quality: Replay3DQuality) =>
      api.post<Replay3DMatchState>(replay3dPath(playerSlug, matchId, command), { quality }),
    onSuccess: (state) => {
      qc.setQueryData(queryKeys.matchReplay3dState(playerSlug, titleSlug, matchId, locale), state)
    },
  })
}

/**
 * Le document complet pour la scène : il ne se charge qu'une fois la scène demandée (`enabled`), se fabrique une
 * fois (`select`) et ne se relit pas pendant la vie de la page.
 */
export function useReplay3dDocument(playerSlug: string, matchId: string, enabled: boolean) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplay3dDocument(playerSlug, titleSlug, matchId),
    queryFn: () => api.get<FullReplayJson>(replay3dPath(playerSlug, matchId, 'document')),
    select: sceneDocumentOf,
    enabled: enabled && !!playerSlug && !!matchId,
    // Un document de plusieurs Mio : pas de comparaison profonde entre deux lectures, une seule vit en cache.
    structuralSharing: false,
    staleTime: Infinity,
    gcTime: 60_000,
  })
}
