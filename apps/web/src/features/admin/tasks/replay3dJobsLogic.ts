/**
 * replay3dJobsLogic.ts — la logique pure de la section « Rejeu 3D » de l'onglet Tâches : compteurs, place occupée,
 * libellés de ce que chaque ligne attend, et le lien qui ouvre le rejeu d'un match en 3D. Aucun React : testable seul.
 */
import type { AdminManifestKey } from '@/lib/i18n/generated/admin'
import { intlLocale } from '@/lib/formatters'
import type { Locale } from '@/lib/i18n/locale'
import type { PlayerSummary } from '@/lib/api/types'
import type {
  Replay3DDesktopState,
  Replay3DJobMatch,
  Replay3DJobQueued,
  Replay3DJobQuality,
  Replay3DLibrariesState,
} from '@/features/_shared/replay3d/desktop'

/** Les quatre compteurs d'en-tête : en file, en cours, prêts et échecs (les totaux de l'index, pas les listes bornées). */
export interface JobCounts {
  queued: number
  running: number
  ready: number
  failed: number
}

export function jobCountsOf(state: Replay3DDesktopState): JobCounts {
  return {
    queued: state.queue.length,
    running: state.active ? 1 : 0,
    ready: state.ready_total,
    failed: state.failures_total,
  }
}

/** La place des fichiers 3D, comme les réglages la lisent : les cartes face au plafond (qui ne porte qu'elles), les bibliothèques à part. */
export interface SpaceUsage {
  mapsBytes: number
  capBytes: number
  librariesBytes: number
  freeBytes: number
  overCap: boolean
}

export function spaceUsageOf(state: Replay3DDesktopState): SpaceUsage {
  return {
    mapsBytes: state.maps_bytes,
    capBytes: state.cap_bytes,
    librariesBytes: state.libraries_bytes,
    freeBytes: state.free_bytes,
    overCap: state.over_cap_bytes > 0,
  }
}

/** Y a-t-il au moins un échec que « Tout réessayer » relancerait ? Sinon le bouton ne s'affiche pas. */
export function hasRetryable(state: Replay3DDesktopState): boolean {
  return state.failures.some((f) => f.retryable)
}

const LIBRARY_STATE_KEYS: Record<Replay3DLibrariesState['state'], AdminManifestKey> = {
  unavailable: 'admin.tasks.r3d.lib_unavailable',
  absent: 'admin.tasks.r3d.lib_absent',
  queued: 'admin.tasks.r3d.lib_queued',
  building: 'admin.tasks.r3d.lib_building',
  ready: 'admin.tasks.r3d.lib_ready',
  outdated: 'admin.tasks.r3d.lib_outdated',
  failed: 'admin.tasks.r3d.lib_failed',
  no_space: 'admin.tasks.r3d.lib_no_space',
}

/** Le libellé de l'état des bibliothèques communes. */
export function libraryStateKey(state: Replay3DLibrariesState['state']): AdminManifestKey {
  return LIBRARY_STATE_KEYS[state] ?? 'admin.tasks.r3d.lib_unavailable'
}

/** Le texte du serveur dit ce que le libellé ne dit pas (le pourcentage, la place qui manque, la cause d'un échec) : il s'affiche dans ces états. */
export function libraryShowsServerMessage(lib: Replay3DLibrariesState): boolean {
  return lib.message !== '' && (lib.state === 'building' || lib.state === 'no_space' || lib.state === 'failed')
}

const QUALITY_KEYS: Record<Replay3DJobQuality, AdminManifestKey> = {
  standard: 'admin.tasks.r3d.quality_standard',
  high: 'admin.tasks.r3d.quality_high',
}

export function qualityKey(quality: Replay3DJobQuality): AdminManifestKey {
  return QUALITY_KEYS[quality] ?? 'admin.tasks.r3d.quality_standard'
}

/** Ce qu'une demande en file attend, en clé de libellé et heure éventuelle de la prochaine tentative. */
export interface WaitLabel {
  key: AdminManifestKey
  /** Heure (ISO 8601) de la prochaine tentative, à écrire à la suite du libellé. */
  at?: string
}

/** `null` : la demande n'attend rien d'autre que son tour. */
export function waitLabelOf(item: Replay3DJobQueued): WaitLabel | null {
  if (item.waiting_for === 'game') return { key: 'admin.tasks.r3d.wait_game' }
  if (item.waiting_for === 'download') return { key: 'admin.tasks.r3d.wait_download' }
  if (item.waiting_for === 'film') return { key: 'admin.tasks.r3d.wait_film', at: item.next_attempt_at }
  return null
}

/**
 * « Générer maintenant » n'a de sens que si la demande n'est pas déjà la suivante à partir sans attendre, ni retenue par
 * le téléchargement du jeu.
 */
export function canPromote(item: Replay3DJobQueued): boolean {
  if (item.waiting_for === 'download') return false
  return !(item.position === 1 && item.requested && !item.waiting_for)
}

/** Ce que la ligne d'un match montre : la carte (ou l'identifiant court à défaut), le mode, la date. */
export interface MatchLabel {
  primary: string
  secondary: string
  /** La carte n'est pas connue : `primary` est l'identifiant court du match. */
  fallback: boolean
}

const SHORT_ID_LENGTH = 8

/**
 * `neutral` : l'étiquette d'une ligne qui ne montre jamais d'identifiant (les clips) ; sans elle, la carte inconnue se
 * remplace par l'identifiant court du match.
 */
export function matchLabelOf(match: Replay3DJobMatch, neutral?: string): MatchLabel {
  const map = match.map_name.trim()
  if (map === '' && neutral !== undefined) return { primary: neutral, secondary: match.mode_name.trim(), fallback: false }
  return {
    primary: map || match.match_id.slice(0, SHORT_ID_LENGTH),
    secondary: match.mode_name.trim(),
    fallback: map === '',
  }
}

/** Les paramètres de la route du rejeu d'un match. */
export interface ReplayLinkParams {
  titleSlug: string
  playerSlug: string
  matchId: string
}

/**
 * Le lien vers le rejeu du match : le joueur du travail (par son xuid) parmi les joueurs connus, à défaut le joueur
 * courant ; `requesterSlug` (un clip sait quel joueur l'a demandé) passe avant. `null` sans joueur à désigner : la ligne se montre sans lien, jamais avec un lien mort.
 */
export function replayLinkOf(
  match: Replay3DJobMatch,
  players: readonly Pick<PlayerSummary, 'xuid' | 'player_slug'>[],
  currentPlayerSlug: string | undefined,
  requesterSlug?: string,
): ReplayLinkParams | null {
  const owner = match.xuid ? players.find((p) => p.xuid === match.xuid)?.player_slug : undefined
  const playerSlug = requesterSlug || owner || currentPlayerSlug
  if (!playerSlug || !match.title_slug) return null
  return { titleSlug: match.title_slug, playerSlug, matchId: match.match_id }
}

/** L'heure d'un instant ISO 8601, sur le cadran de la langue (« 21:07 ») ; vide si l'instant est illisible. */
export function clockTimeOf(iso: string, locale: Locale): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleTimeString(intlLocale(locale), { hour: '2-digit', minute: '2-digit' })
}
