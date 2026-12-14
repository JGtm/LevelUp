/**
 * squadObjectivesStrings — accès aux libellés du bloc « Objectifs d'escouade », résolus depuis le manifest
 * i18n `squad.focus.*` (source unique FR/EN + parité vérifiée par le build manifest, ADR 0003).
 *
 * `getSquadObjectivesText(locale)` adapte le manifest à un objet `t` ergonomique (statiques + fonctions
 * d'interpolation ICU). Aucun littéral FR/EN en dur ici : tout vit dans `lib/i18n/manifests/squad.toml`.
 */
import { formatMessage } from '@/lib/i18n/format'
import { squadManifest, type SquadManifestKey } from '@/lib/i18n/generated/squad'
import type { Locale } from '@/lib/i18n/locale'

export function getSquadObjectivesText(locale: Locale) {
  const m = (key: SquadManifestKey, values?: Record<string, unknown>) =>
    formatMessage(squadManifest, key, locale, values)
  return {
    title: m('squad.focus.title'),
    info: m('squad.focus.info'),
    saved: (name: string) => m('squad.focus.saved', { name }),
    saveCta: m('squad.focus.save_cta'),
    saving: m('squad.focus.saving'),
    saveSuccess: m('squad.focus.save_success'),
    saveError: m('squad.focus.save_error'),
    summaryRunning: (reached: number, total: number) => m('squad.focus.summary_running', { reached, total }),
    summaryNone: m('squad.focus.summary_none'),
    reward: (points: number) => m('squad.focus.reward', { points }),
    target: (n: number) => m('squad.focus.target', { n }),
    memberValue: (value: number, target: number) => m('squad.focus.member_value', { value, target }),
    legendProgress: m('squad.focus.legend_progress'),
    legendReached: m('squad.focus.legend_reached'),
    legendScope: m('squad.focus.legend_scope'),
    notEnrolled: m('squad.focus.not_enrolled'),
    expired: m('squad.focus.expired'),
    challenge: m('squad.focus.challenge'),
    join: m('squad.focus.join'),
    joinedToast: m('squad.focus.joined_toast'),
    joinError: m('squad.focus.join_error'),
    abandon: m('squad.focus.abandon'),
    confirmAbandon: m('squad.focus.confirm_abandon'),
    challengeDeleted: m('squad.focus.challenge_deleted'),
    challengeDeleteError: m('squad.focus.challenge_delete_error'),
    achieved: m('squad.focus.achieved'),
    loading: m('squad.focus.loading'),
    errorTitle: m('squad.focus.error_title'),
    retry: m('squad.focus.retry'),
    noTeammateTitle: m('squad.focus.no_teammate_title'),
    noTeammateDescription: m('squad.focus.no_teammate_description'),
    orientationErrorTitle: m('squad.orientation.error_title'),
    emptyTitle: m('squad.focus.empty_title'),
    emptyDescription: m('squad.focus.empty_description'),
    emptyNoProposal: m('squad.focus.empty_no_proposal'),
    proposals: m('squad.focus.proposals'),
    reach: (hits: number, of: number, unit: 'match' | 'session') =>
      m(unit === 'session' ? 'squad.focus.reach_session' : 'squad.focus.reach_match', { hits, of }),
    launch: m('squad.focus.launch'),
    launching: m('squad.focus.launching'),
    launched: m('squad.focus.launched'),
    launchError: m('squad.focus.launch_error'),
    orientationTitle: m('squad.orientation.title'),
    orientationInfo: m('squad.orientation.info'),
    orientationAria: m('squad.orientation.aria'),
    orientationWork: m('squad.orientation.work'),
    orientationStrong: m('squad.orientation.strong'),
    orientationNotRanked: m('squad.orientation.not_ranked'),
    orientationTipSquad: (label: string, value: string) => m('squad.orientation.tip_squad', { label, value }),
    orientationTipMember: (player: string, value: string) => m('squad.orientation.tip_member', { player, value }),
    orientationTipNotRanked: (label: string) => m('squad.orientation.tip_not_ranked', { label }),
    orientationBuilding: (player: string) => m('squad.orientation.building', { player }),
    orientationLegendSquad: m('squad.orientation.legend_squad'),
    orientationLegendMember: m('squad.orientation.legend_member'),
    orientationEmptyTitle: m('squad.orientation.empty_title'),
    orientationEmptyDescription: m('squad.orientation.empty_description'),
  }
}

/** Forme de l'objet de libellés résolus (consommé par les composants du bloc). */
export type SquadObjectivesText = ReturnType<typeof getSquadObjectivesText>
