/**
 * clipStateLogic — CE QUE LES LISTES DE TEMPS FORTS LISENT DE LA FILE DES CLIPS, hors de tout composant : l'état d'un
 * moment (le symbole de sa colonne « État »), ce qui se peut cocher, la ligne d'état de la file et le compteur de la
 * pastille de l'onglet « Galerie ».
 *
 * UN MOMENT = UN CLIP. L'identifiant d'une demande dérive du titre, du match et du moment : un moment n'a jamais deux
 * clips, et une nouvelle demande d'un moment déjà rendu est sans effet. La table `jobsByMoment` retrouve donc le clip
 * d'un moment par son match et son identité.
 *
 * COCHER. Un moment se coche tant qu'il n'a pas de clip, ou que son clip a échoué ou a été annulé (la case permet de
 * relancer). Un clip en attente, en pause, en cours ou prêt n'a pas de case.
 */
import type { ClipJobState, ClipJobView, ClipQueueState } from './types'

/** L'état d'un moment : sans clip, ou l'état de son clip dans la file. */
export type ClipCellState = 'none' | ClipJobState

/** La clé d'un moment dans la sélection et dans la table des clips : le match et l'identité du moment. */
export function momentKey(matchId: string, momentId: string): string {
  return `${matchId}:${momentId}`
}

/** Les clips de la file du titre, par moment. */
export function jobsByMoment(jobs: readonly ClipJobView[] | null | undefined, titleSlug: string): Map<string, ClipJobView> {
  const byMoment = new Map<string, ClipJobView>()
  for (const job of jobs ?? []) {
    if (job.title_slug !== titleSlug) continue
    const key = momentKey(job.match_id, job.moment_id)
    // La file range le clip en cours, puis ceux qui attendent, puis les terminés : le premier vu est le plus actuel.
    if (!byMoment.has(key)) byMoment.set(key, job)
  }
  return byMoment
}

export function cellStateOf(job: ClipJobView | undefined): ClipCellState {
  return job ? job.state : 'none'
}

/** Un moment dont la case se coche : sans clip, ou dont le clip a échoué ou a été annulé. */
export function isSelectable(state: ClipCellState): boolean {
  return state === 'none' || state === 'failed' || state === 'cancelled'
}

/** Le clip occupe la file : en attente, en pause ou en cours. */
export function isInQueue(state: ClipCellState): boolean {
  return state === 'queued' || state === 'paused' || state === 'running'
}

/** Les clips que la file tient (en cours, en attente, en pause) : le nombre de la pastille de « Galerie ». */
export function queueCount(queue: ClipQueueState | undefined): number {
  return (queue?.jobs ?? []).filter((j) => isInQueue(j.state)).length
}

/** Le rendu en cours est-il là : la pastille de « Galerie » pulse. */
export function isRendering(queue: ClipQueueState | undefined): boolean {
  return (queue?.jobs ?? []).some((j) => j.state === 'running')
}

/** La ligne d'état de la file : le rendu en cours et son pourcentage, les clips qui attendent, ce qui retient la file. */
export interface QueueLine {
  /** Pourcentage du rendu en cours (0 à 100), ou `null` quand aucun rendu n'est en cours. */
  runningPercent: number | null
  /** Clips qui attendent leur tour (en attente ou en pause). */
  waiting: number
  /** Le texte du motif de pause, dans la langue de la requête ; vide quand rien ne retient la file. */
  blockMessage: string
}

export function queueLine(queue: ClipQueueState | undefined): QueueLine | null {
  if (!queue) return null
  const jobs = queue.jobs ?? []
  const running = jobs.find((j) => j.state === 'running')
  const waiting = jobs.filter((j) => j.state === 'queued' || j.state === 'paused').length
  const blockMessage = queue.block.reason ? queue.block.message : ''
  if (!running && waiting === 0) return null
  return {
    runningPercent: running ? Math.round(Math.min(1, Math.max(0, running.progress)) * 100) : null,
    waiting,
    blockMessage,
  }
}

/**
 * L'avertissement de place : le message du serveur quand les clips dépassent le seuil réglé, sinon vide. Il se dit même
 * file au repos : le joueur le lit là où il demande ses clips (Médias), pas seulement dans l'administration.
 */
export function diskWarning(queue: ClipQueueState | undefined): string {
  return queue?.over_warn ? (queue.warn_message ?? '') : ''
}

/** Le pourcentage d'avancement d'un clip en cours, entier de 0 à 100. */
export function jobPercent(job: ClipJobView): number {
  return Math.round(Math.min(1, Math.max(0, job.progress)) * 100)
}

/** La durée vidéo cochée, en secondes : la somme des durées proposées. */
export function totalSeconds(durationsS: readonly number[]): number {
  return durationsS.reduce((sum, s) => sum + s, 0)
}
