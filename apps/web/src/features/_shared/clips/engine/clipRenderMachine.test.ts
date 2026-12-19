/**
 * La machine d'états du moteur de rendu : chaque phase, chaque événement, sans horloge ni réseau. Ce que ces tests
 * cadenassent : un seul rendu à la fois, jamais pendant un export, l'avancement relayé toutes les 2 s, la prise perdue qui
 * abandonne sans déclarer d'échec, le rendu qui cale ou qui échoue déclaré au serveur, l'attente après une erreur.
 */
import { describe, expect, it } from 'vitest'

import { task } from '../clips.testutil'
import {
  AFTER_ABORT_MS,
  AFTER_FAIL_MS,
  ERROR_BACKOFF_MS,
  EXPORT_RECHECK_MS,
  INITIAL_STATE,
  PROGRESS_EVERY_MS,
  RETRY_MAX_MS,
  RETRY_MIN_MS,
  STALL_MS,
  retryDelayMs,
  transition,
  type EngineState,
} from './clipRenderMachine'

const T = task()
const rendering = (over: Partial<Extract<EngineState, { phase: 'rendering' }>> = {}): EngineState => ({
  phase: 'rendering',
  task: T,
  progress: 0,
  changedAt: 0,
  progressSentAt: 0,
  ...over,
})

describe('demander une tâche', () => {
  it('au repos, demande dès l’heure dite', () => {
    const t = transition(INITIAL_STATE, { type: 'tick', now: 10, exportActive: false })
    expect(t.state).toEqual({ phase: 'asking' })
    expect(t.effects).toEqual([{ type: 'fetch_next' }])
  })

  it('attend l’heure dite avant de demander', () => {
    const t = transition({ phase: 'idle', pollDueAt: 5_000 }, { type: 'tick', now: 4_999, exportActive: false })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 5_000 })
    expect(t.effects).toEqual([])
  })

  it('ne demande rien pendant un export, et revérifie peu après', () => {
    const t = transition(INITIAL_STATE, { type: 'tick', now: 10, exportActive: true })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 10 + EXPORT_RECHECK_MS })
    expect(t.effects).toEqual([])
  })

  it('ne redemande rien tant qu’une demande est en vol, qu’un rendu travaille ou qu’un envoi part', () => {
    for (const state of [{ phase: 'asking' }, { phase: 'uploading', task: T }, { phase: 'failing', task: T }] as EngineState[]) {
      const t = transition(state, { type: 'tick', now: 1e9, exportActive: false })
      expect(t.state).toBe(state)
      expect(t.effects).toEqual([])
    }
    expect(transition(rendering(), { type: 'tick', now: 1, exportActive: false }).effects).toEqual([{ type: 'read_surface' }])
  })

  it('une tâche donnée ouvre la surface et démarre le rendu', () => {
    const t = transition({ phase: 'asking' }, { type: 'next_result', now: 100, next: { task: T, message: '', retry_after_s: 0 } })
    expect(t.state).toEqual({ phase: 'rendering', task: T, progress: 0, changedAt: 100, progressSentAt: 100 })
    expect(t.effects).toEqual([{ type: 'open_surface', task: T }])
  })

  it('sans tâche, redemande après le délai conseillé par le serveur, borné', () => {
    const t = transition({ phase: 'asking' }, { type: 'next_result', now: 100, next: { wait: 'game', message: 'Partie en cours.', retry_after_s: 5 } })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 5_100 })
    expect(retryDelayMs(0)).toBe(RETRY_MIN_MS)
    expect(retryDelayMs(3_600)).toBe(RETRY_MAX_MS)
    expect(retryDelayMs(Number.NaN)).toBe(RETRY_MIN_MS)
  })

  it('une erreur du serveur attend avant de redemander', () => {
    const t = transition({ phase: 'asking' }, { type: 'next_error', now: 100 })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 100 + ERROR_BACKOFF_MS })
  })

  it('ignore une réponse arrivée hors de sa phase', () => {
    const s = rendering()
    expect(transition(s, { type: 'next_result', now: 1, next: { task: T, message: '', retry_after_s: 0 } }).state).toBe(s)
    expect(transition(s, { type: 'next_error', now: 1 }).state).toBe(s)
  })
})

describe('le rendu', () => {
  it('relaie l’avancement toutes les 2 s, pas plus souvent', () => {
    let s = rendering()
    let t = transition(s, { type: 'surface', now: 1_000, snapshot: { kind: 'rendering', done: 90, total: 900 } })
    expect(t.effects).toEqual([])
    expect(t.state).toMatchObject({ progress: 0.1, changedAt: 1_000, progressSentAt: 0 })
    s = t.state
    t = transition(s, { type: 'surface', now: PROGRESS_EVERY_MS, snapshot: { kind: 'rendering', done: 180, total: 900 } })
    expect(t.effects).toEqual([{ type: 'send_progress', task: T, progress: 0.2 }])
    expect(t.state).toMatchObject({ progressSentAt: PROGRESS_EVERY_MS })
  })

  it('relaie un signe de vie pendant le chargement, avancement à zéro', () => {
    const t = transition(rendering({ progressSentAt: 0 }), { type: 'surface', now: PROGRESS_EVERY_MS, snapshot: { kind: 'loading' } })
    expect(t.effects).toEqual([{ type: 'send_progress', task: T, progress: 0 }])
  })

  it('termine par l’envoi du fichier : la surface reste ouverte jusqu’à la fin de l’envoi', () => {
    const blob = new Blob(['mp4'])
    const t = transition(rendering({ progress: 1 }), { type: 'surface', now: 9, snapshot: { kind: 'done', blob } })
    expect(t.state).toEqual({ phase: 'uploading', task: T })
    expect(t.effects).toEqual([{ type: 'upload', task: T, blob }])
  })

  it('déclare l’échec quand la page finit sans fichier', () => {
    const t = transition(rendering(), { type: 'surface', now: 9, snapshot: { kind: 'done', blob: null } })
    expect(t.state).toEqual({ phase: 'failing', task: T })
    expect(t.effects).toEqual([{ type: 'close_surface' }, { type: 'send_fail', task: T, detail: expect.stringContaining('sans fichier') }])
  })

  it('déclare l’échec de la page, avec sa raison, et ferme la surface', () => {
    const t = transition(rendering(), { type: 'surface', now: 9, snapshot: { kind: 'error', reason: 'scene-timeout' } })
    expect(t.state).toEqual({ phase: 'failing', task: T })
    expect(t.effects).toEqual([{ type: 'close_surface' }, { type: 'send_fail', task: T, detail: 'page de rendu : scene-timeout' }])
  })

  it('déclare en échec un rendu dont rien ne change depuis trop longtemps', () => {
    const t = transition(rendering({ progress: 0.4, changedAt: 0 }), { type: 'surface', now: STALL_MS, snapshot: { kind: 'rendering', done: 360, total: 900 } })
    expect(t.state).toEqual({ phase: 'failing', task: T })
  })

  it('ne déclare pas en échec un rendu qui avance', () => {
    const t = transition(rendering({ progress: 0.4, changedAt: 0 }), { type: 'surface', now: STALL_MS, snapshot: { kind: 'rendering', done: 450, total: 900 } })
    expect(t.state).toMatchObject({ phase: 'rendering', progress: 0.5, changedAt: STALL_MS })
  })

  it('abandonne sans déclarer d’échec quand la prise est perdue', () => {
    const t = transition(rendering(), { type: 'progress_ack', now: 50, abort: true })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 50 + AFTER_ABORT_MS })
    expect(t.effects).toEqual([{ type: 'close_surface' }])
  })

  it('continue quand le serveur ne demande pas d’abandon', () => {
    const s = rendering()
    expect(transition(s, { type: 'progress_ack', now: 50, abort: false }).state).toBe(s)
  })
})

describe('l’envoi et l’échec', () => {
  const uploading: EngineState = { phase: 'uploading', task: T }

  it('un fichier reçu ferme la surface, relit les listes et redemande tout de suite', () => {
    const t = transition(uploading, { type: 'upload_done', now: 70 })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 70 })
    expect(t.effects).toEqual([{ type: 'close_surface' }, { type: 'refresh', playerSlug: T.player_slug }])
  })

  it('une prise perdue pendant l’envoi abandonne sans échec', () => {
    const t = transition(uploading, { type: 'upload_error', now: 70, claimLost: true, detail: 'x' })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 70 + AFTER_ABORT_MS })
    expect(t.effects).toEqual([{ type: 'close_surface' }])
  })

  it('un envoi refusé est déclaré en échec', () => {
    const t = transition(uploading, { type: 'upload_error', now: 70, claimLost: false, detail: 'trop volumineux' })
    expect(t.state).toEqual({ phase: 'failing', task: T })
    expect(t.effects).toContainEqual({ type: 'send_fail', task: T, detail: 'envoi du fichier : trop volumineux' })
  })

  it('un échec transmis relit les listes et redemande après une courte attente', () => {
    const t = transition({ phase: 'failing', task: T }, { type: 'fail_sent', now: 80 })
    expect(t.state).toEqual({ phase: 'idle', pollDueAt: 80 + AFTER_FAIL_MS })
    expect(t.effects).toEqual([{ type: 'refresh', playerSlug: T.player_slug }])
  })

  it('ignore un envoi ou un échec transmis hors de sa phase', () => {
    const s = rendering()
    expect(transition(s, { type: 'upload_done', now: 1 }).state).toBe(s)
    expect(transition(s, { type: 'fail_sent', now: 1 }).state).toBe(s)
  })
})
