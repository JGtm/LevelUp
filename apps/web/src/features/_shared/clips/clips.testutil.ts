/** Fixtures des tests des clips : un clip de la file, et une file. */
import type { ClipJobView, ClipQueueState, ClipTask } from './types'

/** Le titre des clips des fixtures : n'importe quel identifiant de titre, la logique ne l'interprète pas. */
export const TEST_TITLE = 'titre_test'

export function job(over: Partial<ClipJobView> = {}): ClipJobView {
  return {
    id: 'j1',
    title_slug: TEST_TITLE,
    match_id: 'm1',
    player_slug: 'joueur',
    moment_id: 'x1',
    xuid: '1',
    start_replay_ms: 1000,
    end_replay_ms: 9000,
    map_name: '',
    mode_name: '',
    fps: 60,
    state: 'queued',
    position: 1,
    progress: 0,
    message: '',
    requested_at: '2026-12-02T10:00:00Z',
    ...over,
  }
}

export function queue(jobs: ClipJobView[], block: ClipQueueState['block'] = { reason: '', message: '' }): ClipQueueState {
  return { jobs, block, clip_count: 0, used_bytes: 0, warn_bytes: 1, over_warn: false, warn_message: '', free_bytes: 1 }
}

/** Une tâche de rendu telle que le serveur la donne. */
export function task(over: Partial<ClipTask> = {}): ClipTask {
  return {
    job_id: 'job-1',
    claim: 'claim-1',
    title_slug: TEST_TITLE,
    match_id: 'match-1',
    player_slug: 'joueur',
    xuid: '1000000000000001',
    start_replay_ms: 120_000,
    end_replay_ms: 135_000,
    acts_ms: [125_000, 130_500],
    rules: 'moment',
    fps: 60,
    resolution: 1080,
    quality: 'high',
    ...over,
  }
}
