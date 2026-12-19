/**
 * Prestige API — types et helpers pour le module Prestige (défis, arcs, PP, leaderboard).
 *
 * Aligné sur le contrat Go internal/prestige (Phase 1+2+3+4 backend).
 * Les types reflètent la sérialisation JSON du package Go ; toute évolution
 * du backend doit être répercutée ici.
 *
 * Le câblage des routes côté serveur est conditionnel à prestige_enabled —
 * les appels peuvent retourner 404 si le flag est désactivé. Les UI doivent
 * gérer gracieusement (skeleton + message de feature désactivée).
 */
import { api } from './api/client'

import type { components } from '@/lib/api/generated'
import type { SquadOrientation } from '@/lib/api/types'
// ──────────────────────── Enums ────────────────────────

export type ChallengeStatus =
  | 'draft'
  | 'active'
  | 'completed'
  | 'expired'
  | 'abandoned'
  | 'archived'

export type Tier = 'normal' | 'heroic' | 'legendary' | 'mythic'

export type Cadence = 'daily' | 'weekly' | 'monthly' | 'free'

export type EvalType = 'threshold' | 'cumulative'

export type WindowType = 'session' | 'rolling_days' | 'last_n_matches' | 'deadline' | 'matches_internal'

export type ChallengeMode = 'libre' | 'pilote'


export type SquadMode = 'collective' | 'competitive'

// ──────────────────────── Couleurs paliers ────────────────────────

/**
 * Couleurs des paliers selon Annexe B / Annexe F du plan conceptuel.
 *
 * Ces hex sont **autorisés** par exception explicite à la règle CLAUDE.md
 * sur les couleurs : ce sont des couleurs identitaires de gamification
 * (référence Halo Infinite cosmétiques rareté). Documentées dans le doc
 * de plan PLAN_challenges_xp_system.md.
 */
export const TIER_COLORS: Record<Tier, string> = {

  normal: '#9CA3AF',

  heroic: '#3B82F6',

  legendary: '#8B5CF6',

  mythic: '#F59E0B',
}

// ──────────────────────── Domaine ────────────────────────

export type Challenge = Omit<components['schemas']['Challenge'], 'window_type' | 'cadence' | 'eval_type' | 'mode' | 'tier' | 'status' | 'is_squad'> & {
  window_type: WindowType
  cadence: Cadence
  eval_type: EvalType
  mode: ChallengeMode
  tier?: Tier
  status: ChallengeStatus
  is_squad?: boolean
}

export type Arc = components['schemas']['Arc']

/** Étape d'un arc préconstruit ; non exportée : atteinte par `PresetArc.steps`. */
interface PresetArcStep {
  preset_arc_id: string
  position: number
  template_id: string
  target_tier: Tier
}

/** Arc préconstruit du catalogue du titre, à adopter. */
export interface PresetArc {
  id: string
  title_slug: string
  /** Titre et description dans la langue de la requête (le serveur choisit, repli anglais). */
  title: string
  description?: string
  schema_version: number
  updated_at: string
  steps?: PresetArcStep[]
}

/** Réponse de POST /pilot-mode/enable (auto-attribution du mode pilote). */
export type PilotModeAttribution = components['schemas']['PilotModeAttribution']

export interface CreateArcBody {
  user_id: string
  title_slug: string
  title: string
  description?: string
}

export interface PrestigeLevel {
  index: number
  name: string
  threshold_pp: number
  next_threshold_pp: number
  progress_ratio: number
}

export type UserPrestige = components['schemas']['UserPrestige']

export type Template = Omit<components['schemas']['Template'], 'window_type' | 'cadence' | 'eval_type'> & {
  window_type: WindowType
  cadence: Cadence
  eval_type: EvalType
}

export type SquadChallenge = Omit<components['schemas']['SquadChallenge'], 'mode' | 'eval_type' | 'window_type'> & {
  mode: SquadMode
  eval_type: EvalType
  window_type: WindowType
}

/** Participation d'un membre à un défi d'escouade (réponse enrichie). */
export interface SquadChallengeParticipant {
  squad_challenge_id: string
  user_id: string
  chosen_tier?: Tier
  data_tier: string
  current_value: number
  completed_at?: string
  is_private: boolean
  joined_at: string
}

/** Défi d'escouade enrichi pour l'affichage : libellés localisés (depuis le
 *  template, dans la langue de la requête ; vide si défi sans template) et progression de chaque membre. Sur-ensemble
 *  strict de SquadChallenge (le backend aplatit le défi de base dans la vue). */
export interface SquadChallengeView extends SquadChallenge {
  label?: string
  /** true si expires_at est dépassé (le défi reste listé mais non rejoignable). */
  expired: boolean
  /** Progression de chaque membre de l'escouade, calculée par le serveur à chaque lecture. */
  members: SquadMemberProgress[]
  /** Participants courants ; sert à savoir si le joueur a déjà rejoint l'objectif. */
  participants: SquadChallengeParticipant[]
  /** Points de prestige gagnés par le membre qui lit à la réussite (palier choisi, héroïque à défaut). */
  points: number
}

/** Progression d'un membre sur un défi d'escouade : valeur, cible par membre, atteinte. */
export interface SquadMemberProgress {
  gamertag: string
  value: number
  target: number
  reached: boolean
  /** Inscrit à l'objectif : seuls les inscrits comptent pour la réussite ; absent = inscrit (ancienne réponse). */
  enrolled?: boolean
}

/** Escouade (roster) — entité Squad côté backend (clé xuid). */
export type Squad = components['schemas']['Squad']

/** Membre d'escouade. `user_id` (player_slug) renseigné si le membre est un
 *  utilisateur de l'app (accès lecture/écriture aux objectifs) ; vide sinon.
 *  `gamertag` est un snapshot d'affichage (libellé au moment de l'ajout). */
export interface SquadMember {
  squad_id: string
  xuid: string
  user_id?: string
  gamertag?: string
  joined_at: string
}

/** Escouade + son roster (réponse de listMySquads).
 *  `usual_playlists` / `usual_modes` : indice dérivé des matchs communs réels du
 *  roster (top par fréquence, labels) — auto-adaptatif, jamais stocké. Absent
 *  si non calculé/indisponible. */
export interface SquadWithMembers {
  squad: Squad
  members: SquadMember[]
  usual_playlists?: string[]
  usual_modes?: string[]
}

/** Membre initial fourni à la création d'une escouade. */
export interface SquadMemberInput {
  xuid: string
  gamertag?: string
}

// ──────────────────────── DTOs requête ────────────────────────

export interface CreateChallengeBody {
  user_id: string
  title_slug: string
  arc_id?: string
  template_id?: string
  metric: string
  target: number
  window_type: WindowType
  window_value?: string
  cadence: Cadence
  eval_type: EvalType
  mode: ChallengeMode
  label?: string
  is_private?: boolean
  target_per_member?: number
  position?: number
}

// ──────────────────────── API client ────────────────────────

/**
 * Préfixe player-scoped de TOUTES les routes Prestige/Ascension/Escouade.
 *
 * Le module Prestige est monté côté serveur SOUS /players/{player_slug}
 * (server_apiv1.go — groupe gardé par ownershipMW, ADR 0029). L'acteur de la
 * requête (created_by / requested_by / user_id) sert de {player_slug} : le
 * segment de path sert TOUJOURS à ownershipMW ; les handlers qui ont besoin de
 * l'acteur pour leur logique métier le relisent depuis le body/la query. Les
 * routes unitaires par id (get/update/abandon/suggest-next d'un défi ou arc) ne
 * lisent pas d'acteur du tout — le slug ne sert qu'à ownershipMW ; le caller
 * fournit alors le slug du joueur courant. Un appel top-level (sans ce préfixe)
 * tombe en 404 (cause du bug « Enregistrer cette compo » côté squad, et du 404
 * silencieux des écritures/lectures unitaires défis/arcs/templates).
 *
 * Chokepoint unique — ne JAMAIS inliner `/players/${...}` pour une route
 * prestige (garde-rail : prestige.paths.test.ts, qui exige que chaque fonction
 * exportée produise un chemin /players/…, jamais un chemin nu top-level).
 */
const scopedToPlayer = (actorSlug: string) => `/players/${encodeURIComponent(actorSlug)}`

/**
 * Section api.prestige — toutes les requêtes vers les endpoints Prestige.
 *
 * Si le backend retourne 404 (prestige_enabled désactivé), les fonctions
 * propagent l'erreur ; les hooks React Query l'interpréteront comme
 * "feature désactivée".
 */
export const prestigeApi = {
  // Défis. Le body (createChallenge) porte user_id ; les routes unitaires par id
  // reçoivent le slug de l'acteur (joueur courant) pour ownershipMW.
  createChallenge: (body: CreateChallengeBody) =>
    api.post<Challenge>(`${scopedToPlayer(body.user_id)}/prestige/challenges`, body),

  getChallenge: (id: string, actorSlug: string) =>
    api.get<Challenge>(`${scopedToPlayer(actorSlug)}/prestige/challenges/${id}`),

  listActiveChallenges: (userId: string, titleSlug: string) =>
    api.get<{ challenges: Challenge[]; count: number }>(
      `${scopedToPlayer(userId)}/prestige/challenges?user_id=${encodeURIComponent(userId)}&title_slug=${encodeURIComponent(titleSlug)}`,
    ),

  abandonChallenge: (id: string, actorSlug: string) =>
    api.delete<void>(`${scopedToPlayer(actorSlug)}/prestige/challenges/${id}`),

  suggestNext: (id: string, actorSlug: string) =>
    api.post<{ suggestions: Template[] }>(`${scopedToPlayer(actorSlug)}/prestige/challenges/${id}/suggest-next`),

  // Mode pilote : enable attribue des objectifs, disable archive les objectifs pilotés actifs ; l'état se lit
  // sur la source `pilot_mode` des objectifs de `ascension/progress`.
  enablePilotMode: (userId: string, titleSlug: string) =>
    api.post<PilotModeAttribution>(`${scopedToPlayer(userId)}/pilot-mode/enable`, {
      user_id: userId,
      title_slug: titleSlug,
    }),

  disablePilotMode: (userId: string, titleSlug: string) =>
    api.post<void>(`${scopedToPlayer(userId)}/pilot-mode/disable`, {
      user_id: userId,
      title_slug: titleSlug,
    }),

  createArc: (body: CreateArcBody) => api.post<Arc>(`${scopedToPlayer(body.user_id)}/arcs`, body),

  /** Supprime un arc. cascade=true supprime aussi les objectifs (abandon, ou hard delete si l'arc a
   *  moins d'une heure) ; cascade=false les détache (gardés, libres). */
  deleteArc: (id: string, userId: string, cascade: boolean) =>
    api.delete<void>(
      `${scopedToPlayer(userId)}/arcs/${id}?user_id=${encodeURIComponent(userId)}&objectives=${cascade ? 'delete' : 'detach'}`,
    ),

  listArcPresets: (userId: string, titleSlug: string) =>
    api.get<{ presets: PresetArc[]; count: number }>(
      `${scopedToPlayer(userId)}/arcs/presets?user_id=${encodeURIComponent(userId)}&title_slug=${encodeURIComponent(titleSlug)}`,
    ),

  adoptArcPreset: (presetId: string, userId: string, titleSlug: string) =>
    api.post<Arc>(`${scopedToPlayer(userId)}/arcs/presets/${encodeURIComponent(presetId)}/adopt`, {
      user_id: userId,
      title_slug: titleSlug,
    }),

  listArcs: (userId: string, titleSlug: string) =>
    api.get<{ arcs: Arc[]; count: number }>(
      `${scopedToPlayer(userId)}/arcs?user_id=${encodeURIComponent(userId)}&title_slug=${encodeURIComponent(titleSlug)}`,
    ),

  // Prestige (PP + niveau)
  getMyPrestige: (userId: string, titleSlug?: string) => {
    const qs = titleSlug
      ? `?user_id=${encodeURIComponent(userId)}&title_slug=${encodeURIComponent(titleSlug)}`
      : `?user_id=${encodeURIComponent(userId)}`
    return api.get<UserPrestige>(`${scopedToPlayer(userId)}/prestige/me${qs}`)
  },

  // Templates
  suggestTemplates: (userId: string, titleSlug: string, count = 3) =>
    api.get<{ templates: Template[] }>(
      `${scopedToPlayer(userId)}/templates/suggest?user_id=${encodeURIComponent(userId)}&title_slug=${encodeURIComponent(titleSlug)}&count=${count}`,
    ),

  // Squad
  createSquadChallenge: (
    squadId: string,
    body: {
      template_id?: string
      title_slug: string
      mode: SquadMode
      eval_type: EvalType
      window_type: WindowType
      window_value?: string
      target_per_member?: number
      created_by: string
    },
  ) => api.post<SquadChallenge>(`${scopedToPlayer(body.created_by)}/squads/${squadId}/challenges`, body),

  listSquadChallenges: (squadId: string, requestedBy: string) =>
    api.get<{
      squad_challenges: SquadChallengeView[]
      count: number
      proposals: SquadProposal[]
    }>(
      `${scopedToPlayer(requestedBy)}/squads/${squadId}/challenges`,
    ),

  joinSquadChallenge: (id: string, body: { user_id: string; chosen_tier?: Tier; is_private?: boolean }) =>
    api.post<void>(`${scopedToPlayer(body.user_id)}/squad-challenges/${id}/join`, body),

  // Abandon d'un défi d'escouade (archivage) : il sort de la liste active.
  abandonSquadChallenge: (id: string, requestedBy: string) =>
    api.delete<void>(
      `${scopedToPlayer(requestedBy)}/squad-challenges/${encodeURIComponent(id)}?requested_by=${encodeURIComponent(requestedBy)}`,
    ),

  // Squad roster (CRUD) — clé xuid, cf. backend Phase C.
  createSquad: (body: { name: string; created_by: string; members?: SquadMemberInput[] }) =>
    api.post<Squad>(`${scopedToPlayer(body.created_by)}/squads`, body),

  listMySquads: (userId: string) =>
    api.get<{ squads: SquadWithMembers[]; count: number }>(
      `${scopedToPlayer(userId)}/squads?user_id=${encodeURIComponent(userId)}`,
    ),

  // Renommer une escouade (membre-user requis côté backend).
  renameSquad: (squadId: string, body: { name: string; requested_by: string }) =>
    api.patch<void>(`${scopedToPlayer(body.requested_by)}/squads/${encodeURIComponent(squadId)}`, body),

  // Supprimer une escouade (retrait append-only de tous les membres).
  deleteSquad: (squadId: string, requestedBy: string) =>
    api.delete<void>(
      `${scopedToPlayer(requestedBy)}/squads/${encodeURIComponent(squadId)}?requested_by=${encodeURIComponent(requestedBy)}`,
    ),

  // Orientation de l'escouade sur les six dimensions du Profil (libellés dans la langue de la requête).
  squadOrientation: (squadId: string, requestedBy: string) =>
    api.get<SquadOrientation>(
      `${scopedToPlayer(requestedBy)}/squads/${encodeURIComponent(squadId)}/orientation?requested_by=${encodeURIComponent(requestedBy)}`,
    ),
}

/** Défi suggéré à une escouade sans objectif en cours : modèle, raison citant la mesure de l'escouade, points. */
export interface SquadProposal {
  template_id: string
  label: string
  why: string
  points: number
  /** Preuve de portée : la cible a été atteinte `hits` fois sur les `of` dernières unités ; `unit` = match commun, ou session commune pour un modèle cumulatif. */
  reach: { hits: number; of: number; unit: 'match' | 'session' }
  /** Règle du modèle, renvoyée telle quelle à la création de l'objectif d'escouade avec `template_id`. */
  eval_type: EvalType
  window_type: WindowType
  window_value?: string
  target_per_member: number
}
