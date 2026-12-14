/**
 * Hooks React Query — Escouade (roster CRUD + défis), Phase C.
 *
 * Consomment les endpoints squad du backend (cf. lib/prestige.ts). Le roster est
 * clé xuid ; le créateur/acteur est identifié par son player_slug (requested_by).
 */
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  prestigeApi,
  type SquadMemberInput,
  type SquadMode,
  type EvalType,
  type Tier,
  type WindowType,
} from '@/lib/prestige'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

/** Escouades dont `userId` (player_slug) est membre-user, roster embarqué. */
export function useMySquads(userId: string) {
  return useQuery({
    queryKey: queryKeys.squad.mine(userId),
    queryFn: () => prestigeApi.listMySquads(userId),
    retry: false,
    enabled: !!userId,
  })
}

/** Défis d'une escouade. `requestedBy` (player_slug) sert de scope player-scoped
 *  de la route (montée sous /players/{player_slug} côté serveur). */
export function useSquadChallenges(squadId: string, requestedBy: string) {
  const locale = useAppShellStore((s) => s.locale)
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.squad.challenges(squadId, titleSlug, locale),
    queryFn: () => prestigeApi.listSquadChallenges(squadId, requestedBy),
    retry: false,
    enabled: !!squadId && !!requestedBy,
  })
}

/** Crée une escouade (le créateur = `created_by`, membres initiaux par xuid). */
export function useCreateSquad(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; created_by: string; members?: SquadMemberInput[] }) =>
      prestigeApi.createSquad(body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.mine(userId) })
    },
  })
}

/** Renomme une escouade (gardé membre-user côté backend via `requested_by`). */
export function useRenameSquad(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ squadId, name }: { squadId: string; name: string }) =>
      prestigeApi.renameSquad(squadId, { name, requested_by: userId }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.mine(userId) })
    },
  })
}

/** Supprime une escouade (retrait append-only de tous les membres). */
export function useDeleteSquad(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ squadId }: { squadId: string }) =>
      prestigeApi.deleteSquad(squadId, userId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.mine(userId) })
    },
  })
}

/** Orientation de l'escouade : valeur et membres par dimension, dimension à travailler et dimension forte. */
export function useSquadOrientation(squadId: string, requestedBy: string) {
  const locale = useAppShellStore((s) => s.locale)
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.squad.orientation(squadId, requestedBy, titleSlug, locale),
    queryFn: () => prestigeApi.squadOrientation(squadId, requestedBy),
    retry: false,
    enabled: !!squadId && !!requestedBy,
  })
}

/** Abandonne (archive) un défi d'escouade — il sort de la liste active. */
export function useAbandonSquadChallenge(squadId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, requestedBy }: { id: string; requestedBy: string }) =>
      prestigeApi.abandonSquadChallenge(id, requestedBy),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.challengesAll(squadId) })
    },
  })
}

/** Crée un défi d'escouade (depuis un template du pool). */
export function useCreateSquadChallenge(squadId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: {
      template_id: string
      title_slug: string
      mode: SquadMode
      eval_type: EvalType
      window_type: WindowType
      window_value?: string
      target_per_member?: number
      created_by: string
    }) => prestigeApi.createSquadChallenge(squadId, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.challengesAll(squadId) })
    },
  })
}

/** Rejoint un objectif d'escouade ; la liste des objectifs de l'escouade est relue. */
export function useJoinSquadChallenge(squadId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ challengeId, userId, chosenTier, isPrivate }: {
      challengeId: string
      userId: string
      chosenTier?: Tier
      isPrivate?: boolean
    }) =>
      prestigeApi.joinSquadChallenge(challengeId, {
        user_id: userId,
        chosen_tier: chosenTier,
        is_private: isPrivate,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.squad.challengesAll(squadId) })
    },
  })
}
