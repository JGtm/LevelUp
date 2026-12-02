/**
 * clipRenderMachine — LA MACHINE D'ÉTATS DU MOTEUR DE RENDU DES CLIPS, pure : un état, un événement, l'état suivant et les
 * gestes à faire. Aucune horloge, aucun réseau, aucune page : le moteur (`useClipRenderEngine`) lit l'heure, appelle le
 * serveur, ouvre la surface de rendu et rend à la machine ce qui est arrivé.
 *
 * LES PHASES
 *   idle       rien à rendre : le moteur redemande une tâche à l'heure dite (`pollDueAt`) ;
 *   asking     une demande de tâche est partie (POST /desktop/clips/render/next) ;
 *   rendering  la surface de rendu est ouverte sur une tâche : la machine la lit à chaque pas, relaie l'avancement toutes
 *              les 2 s (aussi pendant le chargement : c'est le signe de vie que le serveur attend) ;
 *   uploading  le MP4 est prêt, il part vers le serveur (PUT ...video) ;
 *   failing    l'échec part vers le serveur (POST ...fail).
 *
 * LES RÈGLES. Un seul rendu à la fois : la machine ne demande rien hors de `idle`. Jamais en parallèle d'un export : une
 * demande de tâche attend la fin de l'export (`exportActive`). La prise perdue (annulation, partie lancée : `abort`, ou un
 * 409) abandonne le rendu sans le déclarer en échec : le serveur l'a déjà repris. Une surface qui ne bouge plus depuis
 * `STALL_MS` est un rendu qui cale : échec déclaré. Un serveur qui ne répond pas est redemandé après une attente.
 */
import type { ClipNext, ClipTask } from '../types'

/** Pas de la boucle : lecture de la surface et heure des demandes. */
export const TICK_MS = 500
/** Période de l'avancement relayé au serveur. */
export const PROGRESS_EVERY_MS = 2_000
/** Une surface dont rien ne change depuis ce délai cale : le rendu est déclaré en échec. */
export const STALL_MS = 240_000
/** Bornes du délai conseillé par le serveur avant de redemander. */
export const RETRY_MIN_MS = 1_000
export const RETRY_MAX_MS = 60_000
/** Attente après une demande de tâche en erreur (serveur indisponible). */
export const ERROR_BACKOFF_MS = 15_000
/** Attente avant de revérifier quand un export de la page travaille. */
export const EXPORT_RECHECK_MS = 2_000
/** Attente après un rendu abandonné (prise perdue) ou un échec déclaré. */
export const AFTER_ABORT_MS = 3_000
export const AFTER_FAIL_MS = 1_000

/** Ce que la surface de rendu montre à un instant (cf. `ClipRenderSurface.snapshot`). */
export type SurfaceSnapshot =
  | { kind: 'loading' }
  | { kind: 'rendering'; done: number; total: number }
  | { kind: 'done'; blob: Blob | null }
  | { kind: 'error'; reason: string }

export type EngineState =
  | { phase: 'idle'; pollDueAt: number }
  | { phase: 'asking' }
  | {
      phase: 'rendering'
      task: ClipTask
      /** Avancement, de 0 à 1. */
      progress: number
      /** Dernière heure à laquelle la surface a changé (chargement, image rendue). */
      changedAt: number
      /** Dernière heure à laquelle l'avancement est parti vers le serveur. */
      progressSentAt: number
    }
  | { phase: 'uploading'; task: ClipTask }
  | { phase: 'failing'; task: ClipTask }

export type EngineEvent =
  | { type: 'tick'; now: number; exportActive: boolean }
  | { type: 'next_result'; now: number; next: ClipNext }
  | { type: 'next_error'; now: number }
  | { type: 'surface'; now: number; snapshot: SurfaceSnapshot }
  | { type: 'progress_ack'; now: number; abort: boolean }
  | { type: 'upload_done'; now: number }
  | { type: 'upload_error'; now: number; claimLost: boolean; detail: string }
  | { type: 'fail_sent'; now: number }

export type EngineEffect =
  | { type: 'fetch_next' }
  | { type: 'open_surface'; task: ClipTask }
  | { type: 'read_surface' }
  | { type: 'close_surface' }
  | { type: 'send_progress'; task: ClipTask; progress: number }
  | { type: 'upload'; task: ClipTask; blob: Blob }
  | { type: 'send_fail'; task: ClipTask; detail: string }
  /** La file ou la bibliothèque a changé : les listes se relisent. */
  | { type: 'refresh'; playerSlug: string }

export interface Transition {
  state: EngineState
  effects: EngineEffect[]
}

export const INITIAL_STATE: EngineState = { phase: 'idle', pollDueAt: 0 }

const stay = (state: EngineState): Transition => ({ state, effects: [] })

function idleAt(at: number): EngineState {
  return { phase: 'idle', pollDueAt: at }
}

/** Le délai conseillé par le serveur, en ms, borné. */
export function retryDelayMs(retryAfterS: number): number {
  const ms = Number.isFinite(retryAfterS) ? retryAfterS * 1000 : RETRY_MIN_MS
  return Math.min(RETRY_MAX_MS, Math.max(RETRY_MIN_MS, ms))
}

function onTick(state: EngineState, e: Extract<EngineEvent, { type: 'tick' }>): Transition {
  if (state.phase === 'idle') {
    if (e.now < state.pollDueAt) return stay(state)
    // Jamais en parallèle d'un export : la demande attend sa fin.
    if (e.exportActive) return stay(idleAt(e.now + EXPORT_RECHECK_MS))
    return { state: { phase: 'asking' }, effects: [{ type: 'fetch_next' }] }
  }
  if (state.phase === 'rendering') return { state, effects: [{ type: 'read_surface' }] }
  return stay(state)
}

function onNext(state: EngineState, e: Extract<EngineEvent, { type: 'next_result' }>): Transition {
  if (state.phase !== 'asking') return stay(state)
  const task = e.next.task
  if (!task) return stay(idleAt(e.now + retryDelayMs(e.next.retry_after_s)))
  return {
    state: { phase: 'rendering', task, progress: 0, changedAt: e.now, progressSentAt: e.now },
    effects: [{ type: 'open_surface', task }],
  }
}

/** Le rendu s'abandonne : la surface se ferme, le serveur n'est pas prévenu (il a repris la prise, ou il la reprendra). */
function abandon(now: number, delayMs: number): Transition {
  return { state: idleAt(now + delayMs), effects: [{ type: 'close_surface' }] }
}

/** Le rendu échoue : la surface se ferme et l'échec part au serveur. */
function failWith(task: ClipTask, detail: string): Transition {
  return { state: { phase: 'failing', task }, effects: [{ type: 'close_surface' }, { type: 'send_fail', task, detail }] }
}

function onSurface(state: EngineState, e: Extract<EngineEvent, { type: 'surface' }>): Transition {
  if (state.phase !== 'rendering') return stay(state)
  const { snapshot, now } = e
  if (snapshot.kind === 'error') return failWith(state.task, `page de rendu : ${snapshot.reason}`)
  if (snapshot.kind === 'done') {
    if (!snapshot.blob) return failWith(state.task, 'page de rendu : rendu terminé sans fichier')
    return { state: { phase: 'uploading', task: state.task }, effects: [{ type: 'upload', task: state.task, blob: snapshot.blob }] }
  }
  const progress = snapshot.kind === 'rendering' && snapshot.total > 0 ? Math.min(1, snapshot.done / snapshot.total) : state.progress
  const changedAt = progress !== state.progress ? now : state.changedAt
  if (now - changedAt >= STALL_MS) return failWith(state.task, `page de rendu : aucun changement depuis ${Math.round(STALL_MS / 1000)} s`)
  const due = now - state.progressSentAt >= PROGRESS_EVERY_MS
  return {
    state: { ...state, progress, changedAt, progressSentAt: due ? now : state.progressSentAt },
    effects: due ? [{ type: 'send_progress', task: state.task, progress }] : [],
  }
}

function onProgressAck(state: EngineState, e: Extract<EngineEvent, { type: 'progress_ack' }>): Transition {
  if (state.phase !== 'rendering' || !e.abort) return stay(state)
  return abandon(e.now, AFTER_ABORT_MS)
}

function onUpload(state: EngineState, e: Extract<EngineEvent, { type: 'upload_done' | 'upload_error' }>): Transition {
  if (state.phase !== 'uploading') return stay(state)
  if (e.type === 'upload_done') {
    return { state: idleAt(e.now), effects: [{ type: 'close_surface' }, { type: 'refresh', playerSlug: state.task.player_slug }] }
  }
  // Prise perdue pendant l'envoi : le serveur l'a reprise, rien à déclarer.
  if (e.claimLost) return { state: idleAt(e.now + AFTER_ABORT_MS), effects: [{ type: 'close_surface' }] }
  return failWith(state.task, `envoi du fichier : ${e.detail}`)
}

/**
 * transition : l'état suivant et les gestes à faire pour un événement. Un événement qui n'a plus de sens dans la phase
 * courante (une réponse arrivée après l'abandon du rendu) est ignoré.
 */
export function transition(state: EngineState, event: EngineEvent): Transition {
  switch (event.type) {
    case 'tick':
      return onTick(state, event)
    case 'next_result':
      return onNext(state, event)
    case 'next_error':
      return state.phase === 'asking' ? stay(idleAt(event.now + ERROR_BACKOFF_MS)) : stay(state)
    case 'surface':
      return onSurface(state, event)
    case 'progress_ack':
      return onProgressAck(state, event)
    case 'upload_done':
    case 'upload_error':
      return onUpload(state, event)
    case 'fail_sent':
      return state.phase === 'failing'
        ? { state: idleAt(event.now + AFTER_FAIL_MS), effects: [{ type: 'refresh', playerSlug: state.task.player_slug }] }
        : stay(state)
  }
}
