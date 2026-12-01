/**
 * syncProgress — ce que l'écran « Personnalisation » de l'assistant dit de la synchronisation du
 * joueur qui vient d'être créé, et quand il la lance. Fonctions pures, au vu de
 * `GET /players/{slug}/sync/status`.
 *
 * Le serveur ne sert aucun identifiant de travail à l'ouverture de l'assistant : au premier lancement
 * du bureau un cycle part à la création du profil sans travail suivi (`running`), et sur le site rien
 * ne part avant le prochain cycle périodique (`starting` : l'écran lance la synchronisation une fois).
 */
import type { PlayerSyncStatus } from '@/lib/api/types'

export type SyncProgressKind =
  | 'loading'
  | 'tracked'
  | 'running'
  | 'starting' // rien ne tourne et le joueur peut écrire : l'écran lance la synchronisation une fois
  | 'done'
  | 'failed'
  | 'waiting_connection'
  | 'hidden'

export interface SyncProgressInput {
  status: PlayerSyncStatus | undefined
  /** Le serveur demande de reconnecter le compte Xbox avant toute synchronisation. */
  reauthRequired: boolean
  /** La session peut écrire sur ce profil (elle seule peut y lancer une synchronisation). */
  canWrite: boolean
}

const TERMINAL_JOB_STATUSES: ReadonlySet<string> = new Set(['succeeded', 'failed', 'cancelled', 'interrupted'])

export function resolveSyncProgress({ status, reauthRequired, canWrite }: SyncProgressInput): SyncProgressKind {
  if (!status) return 'loading'
  const job = status.job
  if (job && !TERMINAL_JOB_STATUSES.has(job.status)) return 'tracked'
  if (status.syncing) return 'running'
  if (job) return job.status === 'succeeded' ? 'done' : 'failed'
  if (reauthRequired) return 'waiting_connection'
  if (!canWrite || status.cooldown_retry_after_s > 0) return 'hidden'
  return 'starting'
}
