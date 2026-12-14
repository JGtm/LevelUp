/**
 * SquadObjectivesCard — le bloc « Objectifs d'escouade », toujours visible sous le bandeau de chiffres, à deux
 * états : un objectif en cours (progression de chaque membre vers la cible, points à la réussite) ou aucun
 * objectif (propositions du serveur, chacune avec son motif et un bouton « Lancer »).
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { ChartLegend } from '@/components/charts/ChartLegend'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ProgressBar } from '@/components/ui/progress-bar'
import { QueryErrorNotice } from '@/components/ui/query-error-notice'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { tokenCssVar } from '@/lib/accessibility'
import { apiErrorMessage } from '@/lib/api/client'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import type { SquadChallengeView, SquadMemberProgress, SquadProposal } from '@/lib/prestige'
import {
  useAbandonSquadChallenge,
  useCreateSquadChallenge,
  useJoinSquadChallenge,
  useSquadChallenges,
} from '@/features/prestige/hooks/useSquads'
import { canJoin, enrolledMembers, isEnrolled, launchBody, memberRatio, reachedCount, runningChallenges, succeededChallenges } from './squadObjectives_logic'
import type { SquadObjectivesText } from './squadObjectivesStrings'

interface CardProps {
  squadId: string
  playerSlug: string
  titleSlug: string
  t: SquadObjectivesText
  /** Ligne de contexte sous le titre (nom de l'escouade, axe à renforcer). */
  context?: React.ReactNode
}

/** Ligne d'un membre : barre de progression s'il est inscrit, sinon libellé atténué « Non inscrit ». */
function MemberRow({ member: m, t }: { member: SquadMemberProgress; t: SquadObjectivesText }) {
  if (!isEnrolled(m)) {
    return (
      <li
        data-testid="squad-objective-not-enrolled"
        className="grid grid-cols-[8rem_1fr_5rem] items-center gap-3 py-1.5 text-sm opacity-60"
      >
        <span className="truncate text-muted-foreground">{m.gamertag}</span>
        <span className="text-xs text-muted-foreground">{t.notEnrolled}</span>
      </li>
    )
  }
  return (
    <li className="grid grid-cols-[8rem_1fr_5rem] items-center gap-3 py-1.5 text-sm">
      <span className="truncate text-foreground">{m.gamertag}</span>
      <ProgressBar
        label={m.gamertag}
        value={memberRatio(m) * 100}
        valueText={t.memberValue(Math.round(m.value), m.target)}
        className="h-2 w-full"
        fillColor={tokenCssVar(m.reached ? 'success' : 'chart-series-1')}
      />
      <span className="text-right text-xs tabular-nums text-muted-foreground">{t.memberValue(Math.round(m.value), m.target)}</span>
    </li>
  )
}

function RunningChallenge({
  challenge,
  t,
  canWrite,
  joinable,
  joining,
  onJoin,
  onAbandon,
  abandoning,
}: {
  challenge: SquadChallengeView
  t: SquadObjectivesText
  canWrite: boolean
  joinable: boolean
  joining: boolean
  onJoin: (id: string) => void
  onAbandon: (id: string) => void
  abandoning: boolean
}) {
  const [confirming, setConfirming] = useState(false)
  const members = challenge.members ?? []
  return (
    <div data-testid={`squad-objective-${challenge.id}`}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate text-sm font-medium text-foreground">{challenge.label || t.challenge}</p>
          <p className="text-xs text-muted-foreground">
            {[challenge.target_per_member ? t.target(challenge.target_per_member) : null, challenge.points ? t.reward(challenge.points) : null]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </div>
        {canWrite && (
          <span className="flex shrink-0 items-center gap-2">
          {joinable && (
            <Button size="sm" disabled={joining} onClick={() => onJoin(challenge.id)}>
              {t.join}
            </Button>
          )}
          <Button
            size="sm"
            variant="outline"
            className={confirming ? 'text-destructive' : undefined}
            disabled={abandoning}
            onClick={() => {
              if (!confirming) return setConfirming(true)
              setConfirming(false)
              onAbandon(challenge.id)
            }}
          >
            {confirming ? t.confirmAbandon : t.abandon}
          </Button>
          </span>
        )}
      </div>
      <ul className="mt-2">
        {members.map((m, i) => (
          // Deux membres peuvent partager un libellé vide : l'index désambiguïse la clé.
          <MemberRow key={`${m.gamertag}||${i}`} member={m} t={t} />
        ))}
      </ul>
    </div>
  )
}

/** Objectif réussi : une ligne compacte, sans progression ni action, avec les points gagnés. */
function SucceededRow({ challenge, t }: { challenge: SquadChallengeView; t: SquadObjectivesText }) {
  return (
    <li
      data-testid={`squad-objective-done-${challenge.id}`}
      className="flex items-baseline justify-between gap-3 py-1 text-sm"
    >
      <span className="min-w-0 truncate text-foreground">{challenge.label || t.challenge}</span>
      <span className="shrink-0 text-xs text-muted-foreground">
        {[t.achieved, challenge.points ? t.reward(challenge.points) : null].filter(Boolean).join(' · ')}
      </span>
    </li>
  )
}

function ProposalRow({
  proposal,
  t,
  canLaunch,
  launching,
  onLaunch,
}: {
  proposal: SquadProposal
  t: SquadObjectivesText
  canLaunch: boolean
  launching: boolean
  onLaunch: (p: SquadProposal) => void
}) {
  return (
    <li data-testid={`squad-proposal-${proposal.template_id}`} className="flex items-start justify-between gap-3 border-t border-border py-2 first:border-t-0">
      <div className="min-w-0">
        <p className="text-sm font-medium text-foreground">
          {proposal.label} <span className="text-xs font-normal text-muted-foreground">{t.reward(proposal.points)}</span>
        </p>
        <p className="text-xs text-muted-foreground">{proposal.why}</p>
        <p className="text-xs text-muted-foreground">{t.reach(proposal.reach.hits, proposal.reach.of, proposal.reach.unit)}</p>
      </div>
      {canLaunch && (
        <Button size="sm" disabled={launching} onClick={() => onLaunch(proposal)}>
          {launching ? t.launching : t.launch}
        </Button>
      )}
    </li>
  )
}

export function SquadObjectivesCard({ squadId, playerSlug, titleSlug, t, context }: CardProps) {
  const { data, isLoading, isError, refetch } = useSquadChallenges(squadId, playerSlug)
  const create = useCreateSquadChallenge(squadId)
  const abandon = useAbandonSquadChallenge(squadId)
  const join = useJoinSquadChallenge(squadId)
  // Profil d'un ami (lecture seule) : objectifs et propositions se consultent, rien ne se lance.
  const canWrite = useCanWritePlayer(playerSlug)
  const running = runningChallenges(data?.squad_challenges ?? [])
  const succeeded = succeededChallenges(data?.squad_challenges ?? [])
  const proposals = data?.proposals ?? []
  const members = enrolledMembers(running.flatMap((c) => c.members ?? []))
  const summary = running.length > 0 ? t.summaryRunning(reachedCount(members), members.length) : t.summaryNone

  const onLaunch = (p: SquadProposal) => {
    create.mutate(launchBody(p, titleSlug, playerSlug), {
      onSuccess: () => toast.success(t.launched),
      onError: (err) => toast.error(apiErrorMessage(err) ?? t.launchError),
    })
  }
  const onJoin = (challengeId: string) =>
    join.mutate(
      { challengeId, userId: playerSlug },
      {
        onSuccess: () => toast.success(t.joinedToast),
        onError: (err) => toast.error(apiErrorMessage(err) ?? t.joinError),
      },
    )
  const onAbandon = (id: string) =>
    abandon.mutate(
      { id, requestedBy: playerSlug },
      {
        onSuccess: () => toast.success(t.challengeDeleted),
        onError: (err) => toast.error(apiErrorMessage(err) ?? t.challengeDeleteError),
      },
    )

  return (
    <SectionCard
      title={t.title}
      label={t.title}
      titleAdornment={titleWithInfo(t.info, {
        trailing: <span className="text-xs font-normal text-muted-foreground">{summary}</span>,
        testId: 'squad-objectives-title',
      })}
      footer={
        running.length > 0 ? (
          <div className="px-3 pb-3 pt-1">
            <ChartLegend
              ariaLabel={t.title}
              items={[
                { key: 'progress', label: t.legendProgress, color: tokenCssVar('chart-series-1') },
                { key: 'reached', label: t.legendReached, color: tokenCssVar('success') },
              ]}
            />
            <p className="mt-1 text-center text-xs text-muted-foreground">{t.legendScope}</p>
          </div>
        ) : undefined
      }
    >
      <div className="space-y-3 p-3" data-testid="squad-objectives">
        {context}
        {isError ? (
          <QueryErrorNotice title={t.errorTitle} retryLabel={t.retry} onRetry={() => void refetch()} testId="squad-objectives-error" />
        ) : isLoading ? (
          <p className="text-sm text-muted-foreground" data-testid="squad-objectives-loading">
            {t.loading}
          </p>
        ) : running.length > 0 ? (
          running.map((c) => (
            <RunningChallenge
              key={c.id}
              challenge={c}
              t={t}
              canWrite={canWrite}
              joinable={canJoin(c, playerSlug)}
              joining={join.isPending}
              onJoin={onJoin}
              onAbandon={onAbandon}
              abandoning={abandon.isPending}
            />
          ))
        ) : (
          <>
            <EmptyStateNotice
              size="compact"
              title={t.emptyTitle}
              description={proposals.length > 0 ? t.emptyDescription : t.emptyNoProposal}
            />
            {proposals.length > 0 && (
              <div>
                <h4 className="text-xs font-medium text-muted-foreground">{t.proposals}</h4>
                <ul>
                  {proposals.map((p) => (
                    <ProposalRow
                      key={p.template_id}
                      proposal={p}
                      t={t}
                      canLaunch={canWrite}
                      launching={create.isPending}
                      onLaunch={onLaunch}
                    />
                  ))}
                </ul>
              </div>
            )}
          </>
        )}
        {!isError && !isLoading && succeeded.length > 0 && (
          <ul data-testid="squad-objectives-done" className="border-t border-border pt-2">
            {succeeded.map((c) => (
              <SucceededRow key={c.id} challenge={c} t={t} />
            ))}
          </ul>
        )}
      </div>
    </SectionCard>
  )
}
