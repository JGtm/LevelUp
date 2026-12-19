/**
 * TanStack Query du rejeu 3D d'un match (application de bureau, capacité `can_use_game_install`) : l'état de la
 * préparation aux deux qualités (GET .../replay/3d/state), la demande et l'annulation (POST .../replay/3d/prepare
 * et .../replay/3d/cancel, qui rendent l'état à jour), et le document complet que la scène lit
 * (GET .../replay/3d/document, D-35).
 *
 * Types de l'état écrits à la main (le document est celui du paquet de la scène) : ces routes ne sont montées que sous la capacité et n'entrent pas dans le contrat
 * généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts). Les noms suivent ceux de
 * `domain/replay_3d_state.go`.
 *
 * L'état se relit toutes les 3 s tant qu'une qualité est en file ou en construction, jamais sinon. Le texte
 * `message` arrive résolu dans la langue de la requête : il s'affiche tel quel, la langue scope la clé.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import type { ServedReplayDocument } from '@jgtm/infinite-theater-3d-scene'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

/** Les qualités d'une préparation. */
export type Replay3DQuality = 'standard' | 'high'

/** Les états d'un match à une qualité : des codes, que la page habille. */
export type Replay3DBuildState =
  | 'unavailable'
  /** La scène s'ouvre encore au démarrage du serveur. */
  | 'starting'
  | 'absent'
  | 'queued'
  | 'building'
  | 'ready'
  | 'outdated'
  | 'failed'
  | 'no_space'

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
  /** Un nouvel essai peut aboutir (état `failed` seulement). */
  retryable: boolean
  /** Texte à afficher, dans la langue de la requête ; vide quand l'état se passe de texte. */
  message: string
}

/** L'état d'un match aux deux qualités. */
export interface Replay3DMatchState {
  standard: Replay3DQualityState
  high: Replay3DQualityState
  /** La clé de la carte du match dans le dossier 3D, la même pour tous les matchs de la carte ; absente tant que la scène ne tient pas le match. */
  map_key?: string
}

/** Période de relecture de l'état pendant l'attente, en ms. */
export const REPLAY_3D_POLL_MS = 3_000

/** Une qualité attend le serveur : en file, en construction, ou la scène s'ouvre encore au démarrage. */
export function qualityInFlight(q: Replay3DQualityState | undefined): boolean {
  return q?.state === 'queued' || q?.state === 'building' || q?.state === 'starting'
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
 * Le document complet pour la scène, EXACTEMENT comme le serveur le sert (`ServedReplayDocument`, type du paquet de
 * la scène, qui le prépare elle-même) : il ne se charge qu'une fois la scène demandée (`enabled`) et ne se relit pas
 * pendant la vie de la page.
 */
export function useReplay3dDocument(playerSlug: string, matchId: string, enabled: boolean) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplay3dDocument(playerSlug, titleSlug, matchId),
    queryFn: () => api.get<ServedReplayDocument>(replay3dPath(playerSlug, matchId, 'document')),
    enabled: enabled && !!playerSlug && !!matchId,
    // Un document de plusieurs Mio : pas de comparaison profonde entre deux lectures, une seule vit en cache.
    structuralSharing: false,
    staleTime: Infinity,
    // La page du rejeu l'observe tant qu'elle est montée (bascules 2D / 3D comprises) ; démontée, plus personne ne le
    // lit, et la scène qui en a tiré sa préparation (des centaines de Mio) est libérée avec elle : il part aussitôt.
    gcTime: 0,
  })
}
