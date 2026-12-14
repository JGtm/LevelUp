/**
 * Types + API client des campagnes d'amélioration (cap du moment d'Ascension).
 */
import { api } from './api/client'

import type { components } from '@/lib/api/generated'
// ─── Campagne V1 §4.5 ──────────────────────────────────────────────────────

export type CampaignStatus = 'active' | 'paused' | 'completed' | 'abandoned'
export type ImprovementCampaign = Omit<components['schemas']['ImprovementCampaign'], 'status'> & {
  status: CampaignStatus
}

export interface StartCampaignBody {
  /** Clé d'une dimension du profil. */
  axis: string
  /** Sélection de matchs du profil : `all`, `ranked` ou `social`. */
  playlist_group?: string
}

// ─── API client ────────────────────────────────────────────────────────────

export const campaignApi = {
  start: (playerSlug: string, body: StartCampaignBody) =>
    api.post<ImprovementCampaign>(
      `/players/${encodeURIComponent(playerSlug)}/campaigns`,
      body,
    ),

  pause: (playerSlug: string, id: string) =>
    api.post<void>(
      `/players/${encodeURIComponent(playerSlug)}/campaigns/${encodeURIComponent(id)}/pause`,
    ),

  resume: (playerSlug: string, id: string) =>
    api.post<void>(
      `/players/${encodeURIComponent(playerSlug)}/campaigns/${encodeURIComponent(id)}/resume`,
    ),

  close: (playerSlug: string, id: string) =>
    api.post<void>(
      `/players/${encodeURIComponent(playerSlug)}/campaigns/${encodeURIComponent(id)}/close`,
    ),
}
