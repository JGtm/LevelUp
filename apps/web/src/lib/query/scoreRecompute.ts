/**
 * Suivi du recalcul des notes d'un joueur (performance et niveau), que le serveur fait en tâche de fond après
 * l'exclusion ou la réintégration d'un match.
 */
import type { QueryClient } from '@tanstack/react-query'
import { api, getApiTitleSlug } from '@/lib/api/client'
import type { components } from '@/lib/api/generated'
import { invalidatePlayerStats } from './playerStats'

type ScoreRecomputeStatus = components['schemas']['ScoreRecomputeStatus']

const POLL_MS = 2_000
/** Au-delà, le suivi s'arrête : le serveur borne un recalcul à dix minutes. */
const MAX_POLLS = 300
/** Lectures en échec de suite avant d'abandonner le suivi (serveur arrêté). */
const MAX_FAILURES = 5

/** Suivis en cours, un par titre et par joueur. */
const watched = new Set<string>()

const pause = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms))

async function waitForEnd(titleSlug: string, playerSlug: string): Promise<void> {
  let failures = 0
  for (let i = 0; i < MAX_POLLS && failures < MAX_FAILURES; i++) {
    await pause(POLL_MS)
    // L'autre titre est affiché : le client ne lit que lui. Le suivi reprend au retour.
    if (getApiTitleSlug() !== titleSlug) continue
    try {
      const { running } = await api.get<ScoreRecomputeStatus>(`/players/${playerSlug}/score-recompute`)
      if (!running) return
      failures = 0
    } catch {
      failures++
    }
  }
}

/**
 * Relit les pages du joueur quand le recalcul de ses notes est fini. Vit hors des composants : le suivi continue quand
 * l'utilisateur change de page. Une demande faite pendant un suivi est servie par lui : le serveur enchaîne les
 * recalculs du joueur sans repasser à l'arrêt entre deux.
 */
export async function refreshAfterScoreRecompute(queryClient: QueryClient, playerSlug: string): Promise<void> {
  const titleSlug = getApiTitleSlug()
  const key = `${titleSlug}/${playerSlug}`
  if (watched.has(key)) return
  watched.add(key)
  try {
    await waitForEnd(titleSlug, playerSlug)
  } finally {
    watched.delete(key)
  }
  invalidatePlayerStats(queryClient, playerSlug)
}
