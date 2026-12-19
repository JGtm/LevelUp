/**
 * clipJobsLogic.ts — la logique pure de la section « Clips » de l'onglet Tâches : les deux listes (la file, les
 * terminés), les compteurs, le badge et le détail de chaque état, et le seuil d'avertissement en gigaoctets.
 * Aucun React : testable seul. L'état d'un clip et ses textes viennent de `features/_shared/clips`.
 */
import { isInQueue, jobPercent } from '@/features/_shared/clips/clipStateLogic'
import type { ClipJobState, ClipJobView, ClipQueueState } from '@/features/_shared/clips/types'
import type { Replay3DJobMatch } from '@/features/_shared/replay3d/desktop'
import { clipSecondsOf } from '@/lib/highlights/clipDuration'
import type { AdminManifestKey } from '@/lib/i18n/generated/admin'
import { formatClock } from '@/lib/replay/replayLogic'

import type { AdminStatus } from '../statusDisplay'

/** Les clips que la file tient (en cours d'abord, puis en attente, puis en pause), dans l'ordre servi. */
export function queuedJobsOf(queue: ClipQueueState): ClipJobView[] {
  return (queue.jobs ?? []).filter((j) => isInQueue(j.state))
}

/** Les clips terminés (prêts, en échec, annulés), le plus récent d'abord comme le serveur les range. */
export function finishedJobsOf(queue: ClipQueueState): ClipJobView[] {
  return (queue.jobs ?? []).filter((j) => !isInQueue(j.state))
}

/** Les quatre compteurs d'en-tête : en file (en attente ou en pause), en cours, prêts, échecs. */
export interface ClipCounts {
  queued: number
  running: number
  ready: number
  failed: number
}

export function clipCountsOf(queue: ClipQueueState): ClipCounts {
  const jobs = queue.jobs ?? []
  const count = (...states: ClipJobState[]) => jobs.filter((j) => states.includes(j.state)).length
  return { queued: count('queued', 'paused'), running: count('running'), ready: count('ready'), failed: count('failed') }
}

/** Le badge d'un état : le statut d'administration et, quand il n'a pas le mot juste, le libellé propre aux clips. */
export interface ClipBadge {
  status: AdminStatus
  labelKey?: AdminManifestKey
}

const BADGES: Record<ClipJobState, ClipBadge> = {
  queued: { status: 'queued' },
  paused: { status: 'warning', labelKey: 'admin.tasks.clips.state_paused' },
  running: { status: 'running' },
  ready: { status: 'succeeded', labelKey: 'admin.tasks.clips.state_ready' },
  failed: { status: 'failed' },
  cancelled: { status: 'cancelled' },
}

export function clipBadgeOf(state: ClipJobState): ClipBadge {
  return BADGES[state] ?? BADGES.queued
}

/** Un clip non terminé s'annule : retiré de la file, ou son rendu abandonné. */
export function isCancellable(job: ClipJobView): boolean {
  return isInQueue(job.state)
}

/** Ce que la colonne « Détail » d'un clip de la file dit : la progression, la position, le motif de la pause. */
export type ClipQueueDetail =
  | { kind: 'progress'; percent: number }
  | { kind: 'position'; position: number }
  | { kind: 'reason'; message: string }

export function queueDetailOf(job: ClipJobView, blockMessage: string): ClipQueueDetail {
  if (job.state === 'running') return { kind: 'progress', percent: jobPercent(job) }
  if (job.state === 'paused') return { kind: 'reason', message: job.message || blockMessage }
  return { kind: 'position', position: job.position }
}

/** Les octets d'un gigaoctet décimal : l'unité de `formatBytes`, donc celle du seuil que la page écrit. */
const BYTES_PER_GB = 1_000_000_000

/** Le seuil en gigaoctets, tel que le champ le montre (arrondi au dixième). */
export function warnGbOf(warnBytes: number): string {
  return String(Math.round((warnBytes / BYTES_PER_GB) * 10) / 10)
}

/** Les octets d'un seuil saisi en gigaoctets ; `null` quand la saisie n'est pas un nombre strictement positif. */
export function warnBytesOf(input: string): number | null {
  const gb = Number(input.replace(',', '.'))
  if (!Number.isFinite(gb) || gb <= 0) return null
  const bytes = Math.round(gb * BYTES_PER_GB)
  return bytes > 0 ? bytes : null
}

/**
 * L'instant du moment sur l'horloge du match, « m:ss », comme les tableaux des temps forts (le coup d'envoi se lit
 * 0:00). `null` quand le chrono du match n'est pas lu : l'axe du film compte aussi l'avant-match, le donner pour
 * l'heure du match serait faux. Le test est sur l'absence, jamais sur la valeur : 0 est le coup d'envoi.
 */
export function momentClockOf(job: ClipJobView): string | null {
  return job.start_match_ms === undefined ? null : formatClock(job.start_match_ms)
}

/**
 * Le match d'un clip sous la forme que la section Rejeu 3D donne au sien, pour que les deux sections le nomment pareil.
 * Le xuid reste vide : celui d'un clip est le joueur de la vue, pas celui du jeton qui sert aux lectures ; le lien du
 * rejeu passe par le joueur qui a demandé le clip (`player_slug`).
 */
export function clipMatchOf(job: ClipJobView): Replay3DJobMatch {
  return {
    title_slug: job.title_slug,
    match_id: job.match_id,
    xuid: '',
    map_name: job.map_name,
    mode_name: job.mode_name,
    played_at: job.played_at,
  }
}

/** La durée du clip de ce moment, en secondes : celle que la page de rendu produit (de 8 à 20 s). */
export function momentSecondsOf(job: ClipJobView): number {
  return clipSecondsOf(job)
}
