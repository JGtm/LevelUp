/**
 * replay3dJobsLogic — les compteurs, la place, les libellés d'attente et le lien vers le rejeu d'un match.
 */
import { describe, expect, it } from 'vitest'

import type {
  Replay3DDesktopState,
  Replay3DJobFailed,
  Replay3DJobMatch,
  Replay3DJobQueued,
} from '@/features/_shared/replay3d/desktop'
import { replay3dDesktopFixture } from '@/test/replay3dDesktopFixture'

import {
  canPromote,
  clockTimeOf,
  hasRetryable,
  jobCountsOf,
  libraryShowsServerMessage,
  libraryStateKey,
  matchLabelOf,
  qualityKey,
  replayLinkOf,
  spaceUsageOf,
  waitLabelOf,
} from './replay3dJobsLogic'

const match = (over: Partial<Replay3DJobMatch> = {}): Replay3DJobMatch => ({
  title_slug: 'halo_infinite',
  match_id: '3f2a9c1e-0000-4000-8000-000000000001',
  xuid: '2533',
  map_name: 'Recharge',
  mode_name: 'Slayer',
  ...over,
})

const queued = (over: Partial<Replay3DJobQueued> = {}): Replay3DJobQueued => ({
  position: 2,
  match: match(),
  quality: 'standard',
  requested: false,
  ...over,
})

const failed = (over: Partial<Replay3DJobFailed> = {}): Replay3DJobFailed => ({
  match: match(),
  quality: 'standard',
  message: 'Échec',
  retryable: false,
  failed_at: '2026-11-30T12:00:00Z',
  ...over,
})

const state = (over: Partial<Replay3DDesktopState> = {}): Replay3DDesktopState =>
  ({ ...replay3dDesktopFixture, ...over }) as Replay3DDesktopState

describe('jobCountsOf', () => {
  it('compte la file, la préparation en cours, et les prêts et échecs de tout l’index (pas des listes bornées)', () => {
    const s = state({
      queue: [queued(), queued({ position: 3 })],
      active: { match: match(), quality: 'high', step: 'building', progress: 0.4, started_at: '2026-11-30T12:00:00Z', message: '' },
      recent: [{ match: match(), quality: 'standard', finished_at: '2026-11-30T12:00:00Z', duration_ms: 1 }],
      failures: [failed(), failed(), failed()],
      ready_total: 87,
      failures_total: 130,
    })
    expect(jobCountsOf(s)).toEqual({ queued: 2, running: 1, ready: 87, failed: 130 })
  })

  it('rend zéro partout sans préparation', () => {
    expect(jobCountsOf(state())).toEqual({ queued: 0, running: 0, ready: 0, failed: 0 })
  })
})

describe('spaceUsageOf', () => {
  it('compte les cartes face au plafond, qui ne porte qu’elles, et les bibliothèques à part', () => {
    const s = state({ maps_bytes: 6, libraries_bytes: 4, cap_bytes: 20, free_bytes: 50, over_cap_bytes: 0 })
    expect(spaceUsageOf(s)).toEqual({ mapsBytes: 6, capBytes: 20, librariesBytes: 4, freeBytes: 50, overCap: false })
  })

  it('signale le dépassement du plafond', () => {
    expect(spaceUsageOf(state({ over_cap_bytes: 1 })).overCap).toBe(true)
  })
})

describe('hasRetryable', () => {
  it('est faux sans échec réessayable : « Tout réessayer » ne s’affiche pas', () => {
    expect(hasRetryable(state({ failures: [failed()] }))).toBe(false)
    expect(hasRetryable(state())).toBe(false)
  })

  it('est vrai dès qu’un échec se réessaie', () => {
    expect(hasRetryable(state({ failures: [failed(), failed({ retryable: true })] }))).toBe(true)
  })
})

describe('libellés', () => {
  it('chaque état des bibliothèques a son libellé', () => {
    expect(libraryStateKey('ready')).toBe('admin.tasks.r3d.lib_ready')
    expect(libraryStateKey('no_space')).toBe('admin.tasks.r3d.lib_no_space')
  })

  it('le texte du serveur ne s’affiche que pour la construction, la place et l’échec', () => {
    expect(libraryShowsServerMessage({ state: 'failed', message: 'Halo Infinite est encore en cours de téléchargement.' })).toBe(true)
    expect(libraryShowsServerMessage({ state: 'building', message: 'Préparation : 40 %' })).toBe(true)
    expect(libraryShowsServerMessage({ state: 'no_space', message: 'Il manque 1 Go' })).toBe(true)
    expect(libraryShowsServerMessage({ state: 'ready', message: 'Éléments communs prêts.' })).toBe(false)
    expect(libraryShowsServerMessage({ state: 'building', message: '' })).toBe(false)
  })

  it('chaque qualité a son libellé', () => {
    expect(qualityKey('standard')).toBe('admin.tasks.r3d.quality_standard')
    expect(qualityKey('high')).toBe('admin.tasks.r3d.quality_high')
  })
})

describe('waitLabelOf', () => {
  it('une préparation automatique attend la fin de la partie', () => {
    expect(waitLabelOf(queued({ waiting_for: 'game' }))).toEqual({ key: 'admin.tasks.r3d.wait_game' })
  })

  it('une attente du film porte l’heure de la prochaine tentative', () => {
    expect(waitLabelOf(queued({ waiting_for: 'film', next_attempt_at: '2026-11-30T12:05:00Z' }))).toEqual({
      key: 'admin.tasks.r3d.wait_film',
      at: '2026-11-30T12:05:00Z',
    })
  })

  it('une demande retenue attend la fin du téléchargement du jeu', () => {
    expect(waitLabelOf(queued({ waiting_for: 'download' }))).toEqual({ key: 'admin.tasks.r3d.wait_download' })
  })

  it('rien à dire d’une demande qui n’attend que son tour', () => {
    expect(waitLabelOf(queued())).toBeNull()
  })
})

describe('canPromote', () => {
  it('« Générer maintenant » n’est pas offert à la demande du joueur déjà première et sans attente', () => {
    expect(canPromote(queued({ position: 1, requested: true }))).toBe(false)
  })

  it('il n’est pas offert tant que le jeu se télécharge : rien ne partirait', () => {
    expect(canPromote(queued({ position: 3, requested: false, waiting_for: 'download' }))).toBe(false)
  })

  it('il est offert à toute autre demande, première automatique comprise', () => {
    expect(canPromote(queued({ position: 1, requested: false }))).toBe(true)
    expect(canPromote(queued({ position: 1, requested: true, waiting_for: 'film' }))).toBe(true)
    expect(canPromote(queued({ position: 3, requested: true }))).toBe(true)
  })
})

describe('matchLabelOf', () => {
  it('écrit la carte et le mode', () => {
    expect(matchLabelOf(match())).toEqual({ primary: 'Recharge', secondary: 'Slayer', fallback: false })
  })

  it('à défaut de carte, écrit l’identifiant court du match', () => {
    expect(matchLabelOf(match({ map_name: '', mode_name: '' }))).toEqual({ primary: '3f2a9c1e', secondary: '', fallback: true })
  })

  it('avec une étiquette neutre, la carte inconnue ne montre jamais l’identifiant', () => {
    expect(matchLabelOf(match({ map_name: '', mode_name: '' }), 'Match')).toEqual({ primary: 'Match', secondary: '', fallback: false })
    expect(matchLabelOf(match(), 'Match')).toEqual({ primary: 'Recharge', secondary: 'Slayer', fallback: false })
  })
})

describe('replayLinkOf', () => {
  const players = [
    { xuid: '111', player_slug: 'alice' },
    { xuid: '2533', player_slug: 'bob' },
  ]

  it('désigne le joueur du travail par son xuid', () => {
    expect(replayLinkOf(match(), players, 'alice')).toEqual({
      titleSlug: 'halo_infinite',
      playerSlug: 'bob',
      matchId: '3f2a9c1e-0000-4000-8000-000000000001',
    })
  })

  it('le joueur qui a demandé le clip passe avant le xuid du match', () => {
    expect(replayLinkOf(match(), players, 'alice', 'carol')?.playerSlug).toBe('carol')
  })

  it('à défaut, retombe sur le joueur courant', () => {
    expect(replayLinkOf(match({ xuid: '' }), players, 'alice')?.playerSlug).toBe('alice')
    expect(replayLinkOf(match({ xuid: '999' }), players, 'alice')?.playerSlug).toBe('alice')
  })

  it('sans joueur à désigner, pas de lien', () => {
    expect(replayLinkOf(match({ xuid: '' }), players, undefined)).toBeNull()
    expect(replayLinkOf(match({ title_slug: '' }), players, 'alice')).toBeNull()
  })
})

describe('clockTimeOf', () => {
  it('écrit l’heure sur deux chiffres et rend vide un instant illisible', () => {
    expect(clockTimeOf('2026-11-30T12:05:00Z', 'en')).toMatch(/\d{1,2}:05/)
    expect(clockTimeOf('pas une date', 'fr')).toBe('')
  })
})
