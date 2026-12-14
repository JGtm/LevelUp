/**
 * Logique du bloc « Objectifs d'escouade » : objectifs en cours, résumé de la progression, corps de la
 * création d'un objectif à partir d'une proposition du serveur.
 */
import type { SquadChallengeView, SquadMemberProgress, SquadProposal } from '@/lib/prestige'

/**
 * Réussi : au moins un inscrit, et tous les inscrits ont atteint la cible (la règle du serveur,
 * `squadSucceeded`). Un objectif réussi n'est plus en cours et ne bloque pas les propositions suivantes.
 */
export function isSucceeded(c: Pick<SquadChallengeView, 'members'>): boolean {
  const enrolled = (c.members ?? []).filter(isEnrolled)
  return enrolled.length > 0 && enrolled.every((m) => m.reached)
}

/** Objectifs encore en cours : ni expirés (le serveur les liste encore) ni réussis. */
export function runningChallenges(challenges: readonly SquadChallengeView[]): SquadChallengeView[] {
  return challenges.filter((c) => !c.expired && !isSucceeded(c))
}

/** Objectifs réussis, dans l'ordre servi. */
export function succeededChallenges(challenges: readonly SquadChallengeView[]): SquadChallengeView[] {
  return challenges.filter(isSucceeded)
}

/** Un membre est inscrit sauf si le serveur dit explicitement le contraire. */
export function isEnrolled(m: Pick<SquadMemberProgress, 'enrolled'>): boolean {
  return m.enrolled !== false
}

/** Membres dont la progression compte : l'objectif est réussi quand tous les inscrits ont atteint la cible. */
export function enrolledMembers(members: readonly SquadMemberProgress[]): SquadMemberProgress[] {
  return members.filter(isEnrolled)
}

export function reachedCount(members: readonly SquadMemberProgress[]): number {
  return members.filter((m) => m.reached).length
}

/** Part de la cible atteinte par un membre, de 0 à 1. */
export function memberRatio(m: SquadMemberProgress): number {
  if (m.reached) return 1
  return m.target > 0 ? Math.min(1, Math.max(0, m.value / m.target)) : 0
}

/** Un membre peut rejoindre un objectif en cours qu'il ne partage pas encore ; un objectif expiré ne se rejoint plus. */
export function canJoin(challenge: Pick<SquadChallengeView, 'expired' | 'participants'>, playerSlug: string): boolean {
  return !challenge.expired && !(challenge.participants ?? []).some((p) => p.user_id === playerSlug)
}

export interface LaunchBody {
  template_id: string
  title_slug: string
  mode: 'collective'
  eval_type: SquadProposal['eval_type']
  window_type: SquadProposal['window_type']
  window_value?: string
  target_per_member: number
  created_by: string
}

/** Corps de la création d'un objectif collectif depuis une proposition : la règle du modèle servie, telle quelle. */
export function launchBody(p: SquadProposal, titleSlug: string, playerSlug: string): LaunchBody {
  return {
    template_id: p.template_id,
    title_slug: titleSlug,
    mode: 'collective',
    eval_type: p.eval_type,
    window_type: p.window_type,
    window_value: p.window_value,
    target_per_member: p.target_per_member,
    created_by: playerSlug,
  }
}
