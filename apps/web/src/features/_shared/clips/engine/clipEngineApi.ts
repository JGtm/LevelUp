/**
 * clipEngineApi — LES QUATRE APPELS DU MOTEUR DE RENDU au serveur, par le client d'API (titre, langue, cookies, erreurs) :
 * la prochaine tâche, l'avancement, le MP4 et l'échec. Les types suivent `domain/clip.go`.
 */
import { api } from '@/lib/api/client'

import type { ClipFailBody, ClipNext, ClipProgressAck, ClipTask } from '../types'

const BASE = '/desktop/clips/render'

/** La cause brute d'un échec ne part qu'au journal du serveur, bornée comme il l'attend. */
const FAIL_DETAIL_MAX = 500

/** Ce que le moteur demande au serveur ; les tests le remplacent. */
export interface ClipEngineApi {
  next: () => Promise<ClipNext>
  progress: (task: ClipTask, progress: number) => Promise<ClipProgressAck>
  upload: (task: ClipTask, blob: Blob) => Promise<void>
  fail: (task: ClipTask, detail: string) => Promise<void>
}

export const clipEngineApi: ClipEngineApi = {
  next: () => api.post<ClipNext>(`${BASE}/next`),
  progress: (task, progress) =>
    api.post<ClipProgressAck>(`${BASE}/${encodeURIComponent(task.job_id)}/progress`, { claim: task.claim, progress }),
  upload: async (task, blob) => {
    await api.putBlob(`${BASE}/${encodeURIComponent(task.job_id)}/video?claim=${encodeURIComponent(task.claim)}`, blob, 'video/mp4')
  },
  fail: async (task, detail) => {
    const body: ClipFailBody = { claim: task.claim, code: 'render_failed', detail: detail.slice(0, FAIL_DETAIL_MAX) }
    await api.post<void>(`${BASE}/${encodeURIComponent(task.job_id)}/fail`, body)
  },
}
