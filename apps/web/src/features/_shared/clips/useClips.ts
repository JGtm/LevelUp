/**
 * useClips — LES CLIPS DES TEMPS FORTS CÔTÉ PAGE : ce que l'instance offre (la capacité `can_render_clips`, le droit de
 * générer), la file lue (GET /desktop/clips), l'état d'un moment, la sélection et « Générer les clips ».
 *
 * LA CAPACITÉ DE DÉPLOIEMENT DÉCIDE, jamais le nom du profil : sans `can_render_clips` (site hébergé), aucune route de file
 * n'existe, la file n'est pas lue et les listes de temps forts n'affichent ni état de clip ni case. Générer demande en plus
 * d'être administrateur : un invité du bureau voit l'état de la file, en lecture seule.
 *
 * LA FILE SE RELIT toutes les 3 s tant qu'un clip est en cours, en attente ou en pause, et au repos seulement à la demande
 * (une invalidation du moteur de rendu, d'une demande). La pastille de « Galerie » et les colonnes d'état partagent UNE lecture.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback, useMemo } from 'react'
import { toast } from 'sonner'

import { api, apiErrorMessage } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import {
  cellStateOf,
  isInQueue,
  isRendering,
  isSelectable,
  jobsByMoment,
  momentKey,
  queueCount,
  totalSeconds,
  type ClipCellState,
} from './clipStateLogic'
import { CLIPS_TEXT, type ClipsText } from './i18n'
import { useClipSelectionStore, type PickedMoment } from './clipSelectionStore'
import type { ClipJobView, ClipQueueState, ClipRequestOutcome } from './types'

/** Période de relecture de la file tant qu'un clip travaille ou attend, en ms. */
export const CLIP_QUEUE_POLL_MS = 3_000

/** Ce que l'instance offre pour les clips. */
export interface ClipsAvailability {
  /** Les clips se rendent ici : application de bureau avec le rejeu 3D (capacité `can_render_clips`). */
  available: boolean
  /** Générer des clips : la capacité, et être administrateur. */
  canGenerate: boolean
  /**
   * Les droits d'administration : le compte administrateur sur une instance à comptes, ou l'unique utilisateur d'une
   * instance sans comptes (le bureau), comme le garde `RequireAdmin` du serveur, transparent sans authentification.
   */
  isAdmin: boolean
}

export function useClipsAvailability(): ClipsAvailability {
  const available = useDeploymentCapability('can_render_clips')
  const canUseAccounts = useDeploymentCapability('can_use_accounts')
  const adminAccount = useAppShellStore((s) => s.isAdmin)
  const isAdmin = !canUseAccounts || adminAccount
  return { available, isAdmin, canGenerate: available && isAdmin }
}

/** Le texte des clips dans la langue de l'interface. */
export function useClipsText(): ClipsText {
  return CLIPS_TEXT[useAppShellStore((s) => s.locale)]
}

/** La file des clips ; `enabled` faux : aucune lecture (instance sans la capacité). */
export function useClipQueue(enabled: boolean) {
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.clipQueue(locale),
    queryFn: () => api.get<ClipQueueState>('/desktop/clips'),
    enabled,
    staleTime: 10_000,
    refetchInterval: (query) => ((query.state.data?.jobs ?? []).some((j) => isInQueue(j.state)) ? CLIP_QUEUE_POLL_MS : false),
  })
}

/** Les clips par moment, et l'état d'un moment. */
export interface ClipStates {
  queue: ClipQueueState | undefined
  jobOf: (matchId: string, momentId: string) => ClipJobView | undefined
  stateOf: (matchId: string, momentId: string) => ClipCellState
}

export function useClipStates(): ClipStates {
  const { available } = useClipsAvailability()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const { data: queue } = useClipQueue(available)
  const byMoment = useMemo(() => jobsByMoment(queue?.jobs, titleSlug ?? ''), [queue, titleSlug])
  const jobOf = useCallback((matchId: string, momentId: string) => byMoment.get(momentKey(matchId, momentId)), [byMoment])
  const stateOf = useCallback((matchId: string, momentId: string) => cellStateOf(jobOf(matchId, momentId)), [jobOf])
  return { queue, jobOf, stateOf }
}

/** La demande de clips d'un joueur : POST /players/{slug}/clips ; la file se relit ensuite. */
function useRequestClips(playerSlug: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (items: { match_id: string; moment_id: string }[]) =>
      api.post<ClipRequestOutcome>(`/players/${playerSlug}/clips`, { items }),
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: queryKeys.clipQueueAll })
    },
  })
}

/** La sélection des moments à mettre en clip, restreinte à ce qui se coche encore (et à un match, pour sa section). */
export interface ClipPicking {
  isPicked: (key: string) => boolean
  toggle: (moment: PickedMoment) => void
  setMany: (moments: readonly PickedMoment[], on: boolean) => void
  /** Les moments cochés qui se génèrent encore, dans l'ordre où ils ont été cochés. */
  picks: PickedMoment[]
  seconds: number
  clear: () => void
  /** Envoie les moments cochés à la file ; la sélection se vide pour ceux qui sont partis. */
  generate: () => void
  generating: boolean
}

export function useClipPicking(playerSlug: string, scopeMatchId?: string): ClipPicking {
  const picked = useClipSelectionStore((s) => s.picked)
  const toggle = useClipSelectionStore((s) => s.toggle)
  const setMany = useClipSelectionStore((s) => s.setMany)
  const remove = useClipSelectionStore((s) => s.remove)
  const clearAll = useClipSelectionStore((s) => s.clear)
  const { stateOf } = useClipStates()
  const t = useClipsText()
  const request = useRequestClips(playerSlug)

  const picks = useMemo(
    () =>
      Object.values(picked).filter(
        (p) => (scopeMatchId === undefined || p.matchId === scopeMatchId) && isSelectable(stateOf(p.matchId, p.momentId)),
      ),
    [picked, scopeMatchId, stateOf],
  )
  const seconds = useMemo(() => totalSeconds(picks.map((p) => p.durationS)), [picks])
  const clear = useCallback(() => {
    if (scopeMatchId === undefined) clearAll()
    else remove(picks.map((p) => p.key))
  }, [scopeMatchId, clearAll, remove, picks])

  const generate = useCallback(() => {
    if (picks.length === 0 || request.isPending) return
    const sent = picks
    request.mutate(
      sent.map((p) => ({ match_id: p.matchId, moment_id: p.momentId })),
      {
        onSuccess: (outcome) => {
          remove(sent.map((p) => p.key))
          const items = outcome.items ?? []
          const created = items.filter((i) => !i.error && i.created).length
          const already = items.filter((i) => !i.error && !i.created).length
          const refused = items.filter((i) => i.error).length
          if (created + already > 0) toast.success(t.requested(created, already))
          if (refused > 0) toast.warning(t.refused(refused))
        },
        onError: (err) => toast.error([t.requestFailed, apiErrorMessage(err)].filter(Boolean).join(' ')),
      },
    )
  }, [picks, request, remove, t])

  return {
    isPicked: (key) => key in picked,
    toggle,
    setMany,
    picks,
    seconds,
    clear,
    generate,
    generating: request.isPending,
  }
}

/** Ce qu'une liste de temps forts lit pour dessiner ses colonnes de clips : la capacité, les états et la sélection. */
export interface ClipSupport {
  /** La colonne d'état se montre : les clips se rendent ici. */
  available: boolean
  /** Les cases se montrent : générer est permis. */
  canGenerate: boolean
  t: ClipsText
  jobOf: ClipStates['jobOf']
  stateOf: ClipStates['stateOf']
  picked: Record<string, PickedMoment>
  toggle: (moment: PickedMoment) => void
  setMany: (moments: readonly PickedMoment[], on: boolean) => void
}

export function useClipSupport(): ClipSupport {
  const { available, canGenerate } = useClipsAvailability()
  const t = useClipsText()
  const { jobOf, stateOf } = useClipStates()
  const picked = useClipSelectionStore((s) => s.picked)
  const toggle = useClipSelectionStore((s) => s.toggle)
  const setMany = useClipSelectionStore((s) => s.setMany)
  return useMemo(
    () => ({ available, canGenerate, t, jobOf, stateOf, picked, toggle, setMany }),
    [available, canGenerate, t, jobOf, stateOf, picked, toggle, setMany],
  )
}

/** La ligne de ce moment est cochée : générer est permis, la case est cochée et le moment se génère encore. */
export function isMomentPicked(support: ClipSupport, matchId: string, momentId: string): boolean {
  return support.canGenerate && momentKey(matchId, momentId) in support.picked && isSelectable(support.stateOf(matchId, momentId))
}

/** La classe de la ligne d'un moment coché : un fond teinté, plus fort que le survol. */
export const PICKED_ROW_CLASS = 'bg-primary/20!'

/** Ce que la pastille de l'onglet « Galerie » compte : les clips en file, et si l'un d'eux se rend en ce moment. */
export function useClipQueueBadge(): { count: number; rendering: boolean } {
  const { available } = useClipsAvailability()
  const { data: queue } = useClipQueue(available)
  return { count: available ? queueCount(queue) : 0, rendering: available && isRendering(queue) }
}
