/**
 * Types des routes des clips des temps forts. Ils sont écrits à la main : ces routes ne sont montées que sous la
 * capacité de déploiement `can_render_clips` (application de bureau) et n'entrent pas dans le contrat généré. Les
 * noms et les champs suivent `domain/clip.go` ; les textes (`message`) arrivent déjà résolus dans la langue de la
 * requête. Aucun nom ne finit par « Response » : un type de ce genre à la main est refusé par le garde de
 * `lib/api/response-types.guard.test.ts`.
 */

/** L'état d'un clip dans la file. `paused` : un clip en attente que la file retient (voir `pause_reason`). */
export type ClipJobState = 'queued' | 'paused' | 'running' | 'ready' | 'failed' | 'cancelled'

/** Ce qui retient la file : la partie en cours d'abord, puis les rejeux, la synchronisation, la préparation 3D, la place. */
export type ClipPauseReason = 'game' | 'replay_regen' | 'sync' | 'preparation_3d' | 'low_disk'

export type ClipFailReason = 'render_failed' | 'render_stalled' | 'moment_gone' | 'preparation_3d_failed' | 'store_failed'

/** Un clip de la file. */
export interface ClipJobView {
  id: string
  title_slug: string
  match_id: string
  /** Joueur suivi qui a demandé le clip. */
  player_slug: string
  /** Identité du moment des temps forts. */
  moment_id: string
  /** Joueur dont le clip montre la vue. */
  xuid: string
  start_replay_ms: number
  end_replay_ms: number
  fps: number
  state: ClipJobState
  /** Rang dans la file (1 = le suivant) ; 0 hors file. */
  position: number
  /** Avancement du rendu, de 0 à 1 (clip en cours seulement). */
  progress: number
  pause_reason?: ClipPauseReason
  fail_reason?: ClipFailReason
  /** Texte à afficher ; vide quand l'état se passe de texte. */
  message: string
  requested_at: string
  finished_at?: string
  media_path?: string
  size_bytes?: number
}

/** Ce qui retient la file en ce moment ; `reason` vide quand rien ne la retient. */
export interface ClipQueueBlock {
  reason: ClipPauseReason | ''
  message: string
}

/** GET /desktop/clips : la file, la place occupée par les clips et l'espace libre. */
export interface ClipQueueState {
  /** Le clip en cours, puis ceux qui attendent, puis les derniers terminés (le plus récent d'abord). */
  jobs: ClipJobView[] | null
  block: ClipQueueBlock
  clip_count: number
  used_bytes: number
  warn_bytes: number
  over_warn: boolean
  warn_message: string
  free_bytes: number
  min_free_bytes: number
}

/** Un moment demandé. */
export interface ClipRequestItem {
  match_id: string
  moment_id: string
}

/** Le sort d'un moment demandé : `error` est absent quand il est accepté. */
export interface ClipRequestResult {
  match_id: string
  moment_id: string
  /** Faux pour un doublon (déjà en file, en cours ou déjà rendu). */
  created: boolean
  error?: 'invalid' | 'match_not_participant' | 'moment_not_found' | 'unavailable'
  job?: ClipJobView
}

/** POST /players/{player_slug}/clips : un résultat par moment, dans l'ordre de la demande. */
export interface ClipRequestOutcome {
  items: ClipRequestResult[] | null
}

/** Ce que la page de rendu reçoit pour rendre un clip. */
export interface ClipTask {
  job_id: string
  /** Le jeton de cette prise : il accompagne la progression, le MP4 et l'échec. */
  claim: string
  title_slug: string
  match_id: string
  player_slug: string
  /** Joueur dont la vue est rendue (`clipPov`). */
  xuid: string
  start_replay_ms: number
  end_replay_ms: number
  acts_ms: number[] | null
  rules: 'moment'
  fps: 30 | 60
  resolution: number
  quality: 'high'
}

/** POST /desktop/clips/render/next : `task` est absent quand il n'y a rien à rendre maintenant. */
export interface ClipNext {
  task?: ClipTask
  /** Pourquoi aucune tâche n'est donnée. */
  wait?: ClipPauseReason | 'busy' | 'idle'
  message: string
  /** Délai conseillé avant de redemander, en secondes. */
  retry_after_s: number
}

/** POST .../progress : `abort` vrai, la prise est perdue (partie lancée, annulation) et la page abandonne. */
export interface ClipProgressAck {
  abort: boolean
}

/** POST .../fail. */
export interface ClipFailBody {
  claim: string
  code?: string
  detail?: string
}
