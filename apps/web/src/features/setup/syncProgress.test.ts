/**
 * Tests — syncProgress : ce que l'écran « Personnalisation » dit de la synchronisation, et quand il la lance.
 */
import { describe, expect, it } from 'vitest'
import type { PlayerSyncStatus } from '@/lib/api/types'
import { resolveSyncProgress, type SyncProgressInput } from './syncProgress'

const repos: PlayerSyncStatus = { player_slug: 'gt', syncing: false, cooldown_retry_after_s: 0 }

function job(status: string): NonNullable<PlayerSyncStatus['job']> {
  return { job_id: 'j1', job_type: 'sync', status }
}

const base: SyncProgressInput = { status: repos, reauthRequired: false, canWrite: true, syncObserved: false }

describe('resolveSyncProgress', () => {
  it('attend la première réponse du serveur', () => {
    expect(resolveSyncProgress({ ...base, status: undefined })).toBe('loading')
  })

  it('suit le travail quand le serveur en tient un en cours', () => {
    expect(resolveSyncProgress({ ...base, status: { ...repos, syncing: true, job: job('running') } })).toBe('tracked')
    expect(resolveSyncProgress({ ...base, status: { ...repos, syncing: true, job: job('queued') } })).toBe('tracked')
  })

  it('dit « en cours » sans pourcentage quand une synchronisation tourne sans travail suivi (bureau)', () => {
    expect(resolveSyncProgress({ ...base, status: { ...repos, syncing: true } })).toBe('running')
  })

  it('dit la fin et l’échec du dernier travail quand rien ne tourne plus', () => {
    expect(resolveSyncProgress({ ...base, status: { ...repos, job: job('succeeded') } })).toBe('done')
    expect(resolveSyncProgress({ ...base, status: { ...repos, job: job('failed') } })).toBe('failed')
    expect(resolveSyncProgress({ ...base, status: { ...repos, job: job('interrupted') } })).toBe('failed')
  })

  it('annonce un lancement quand rien ne tourne et que le joueur peut écrire sur son profil', () => {
    expect(resolveSyncProgress(base)).toBe('starting')
  })

  it('dit « terminé » sans relancer quand l’écran a vu une synchronisation tourner puis plus rien', () => {
    expect(resolveSyncProgress({ ...base, syncObserved: true })).toBe('done')
    expect(resolveSyncProgress({ ...base, syncObserved: true, status: { ...repos, cooldown_retry_after_s: 120 } })).toBe('done')
    // Un travail terminé en échec garde son état : l'observation n'efface pas l'échec.
    expect(resolveSyncProgress({ ...base, syncObserved: true, status: { ...repos, job: job('failed') } })).toBe('failed')
    // Tant qu'elle tourne, rien ne change.
    expect(resolveSyncProgress({ ...base, syncObserved: true, status: { ...repos, syncing: true } })).toBe('running')
  })

  it('demande la reconnexion quand elle est requise, sans lancer', () => {
    expect(resolveSyncProgress({ ...base, reauthRequired: true })).toBe('waiting_connection')
  })

  it('ne dit rien sur un profil où le joueur ne peut pas écrire, ni pendant le délai d’attente', () => {
    expect(resolveSyncProgress({ ...base, canWrite: false })).toBe('hidden')
    expect(resolveSyncProgress({ ...base, status: { ...repos, cooldown_retry_after_s: 120 } })).toBe('hidden')
  })
})
