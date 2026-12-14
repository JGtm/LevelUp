/**
 * ProgresserObjectives — « Objectifs en cours » : une ligne par objectif (libellé, source, palier et
 * points ; barre et valeur sur la cible ; rythme servi par le serveur ; échéance). « Nouvel objectif »
 * ouvre le formulaire de création de la page Prestige ; « Abandonner » retire un objectif non issu d'un arc.
 */
import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ProgressBar } from '@/components/ui/progress-bar'
import { tokenCssVar } from '@/lib/accessibility'
import { CreateChallengeForm } from '@/features/prestige/components/CreateChallengeForm'
import { useAbandonChallenge } from '@/features/prestige/hooks'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionObjective } from '../types'
import { ProgresserPilot } from './ProgresserPilot'
import { buildObjectiveRows, paceToken, sourceManifestKey, type ObjectiveRow } from './progresser_logic'
import { useProgresserI18n, type ProgresserT } from './useProgresserI18n'

interface ProgresserObjectivesProps {
  playerSlug: string
  titleSlug: string
  objectives: readonly AscensionObjective[]
  /** Objectif visé par l'adresse (notification) : mis en évidence et amené à l'écran. */
  targetId?: string
  readOnly: boolean
}

interface RowProps {
  row: ObjectiveRow
  targeted: boolean
  rowRef?: React.Ref<HTMLLIElement>
  t: ProgresserT
  tierLabel: (tier: string) => string
  readOnly: boolean
  onAbandon: (id: string) => void
}

function expiryText(row: ObjectiveRow, t: ProgresserT): string {
  if (row.expired) return t('ascension_progresser.objectives.expired')
  return row.daysLeft == null ? '' : t('ascension_progresser.objectives.expires_in', { n: row.daysLeft })
}

function ObjectiveLine({ row, targeted, rowRef, t, tierLabel, readOnly, onAbandon }: RowProps) {
  const progress = t(
    row.direction === 'at_most' ? 'ascension_progresser.objectives.progress_at_most' : 'ascension_progresser.objectives.progress',
    { value: row.valueText, target: row.targetText },
  )
  return (
    <li
      ref={rowRef}
      data-testid={`objective-${row.id}`}
      data-targeted={targeted ? 'true' : undefined}
      className={`${targeted ? 'bg-muted ring-2 ring-inset ring-primary ' : ''}grid gap-x-4 gap-y-1 border-t border-border px-3 py-2 first:border-t-0 @grille-md/page:grid-cols-[minmax(0,1.6fr)_minmax(8rem,1fr)_minmax(0,1fr)_auto] @grille-md/page:items-center`}
    >
      <div className="min-w-0">
        <p className="truncate text-sm font-medium text-foreground">{row.label}</p>
        <p className="text-xs text-muted-foreground">
          {t('ascension_progresser.objectives.meta', {
            source: t(sourceManifestKey(row.source)),
            tier: tierLabel(row.tier),
            points: row.points,
            scored: String(row.points > 0),
          })}
        </p>
      </div>
      <div>
        <ProgressBar
          label={row.label}
          value={row.ratio * 100}
          valueText={progress}
          className="h-2 w-full"
          fillColor={tokenCssVar(paceToken(row.paceState))}
        />
        <p className="mt-1 text-xs tabular-nums text-muted-foreground">{progress}</p>
      </div>
      <div className="text-xs text-muted-foreground">
        <p data-testid={`objective-pace-${row.id}`}>{row.paceLabel}</p>
        <p>{expiryText(row, t)}</p>
      </div>
      <div className="md:text-right">
        {!readOnly && row.abandonable && (
          <Button size="sm" variant="ghost" onClick={() => onAbandon(row.id)}>
            {t('ascension_progresser.objectives.abandon')}
          </Button>
        )}
      </div>
    </li>
  )
}

export function ProgresserObjectives({ playerSlug, titleSlug, objectives, targetId, readOnly }: ProgresserObjectivesProps) {
  const { t, tierLabel, intlTag } = useProgresserI18n()
  const abandon = useAbandonChallenge(playerSlug, titleSlug)
  const [showForm, setShowForm] = useState(false)
  const [pendingAbandon, setPendingAbandon] = useState<string | null>(null)
  const rows = buildObjectiveRows(objectives, new Date(), intlTag)
  const targetRef = useRef<HTMLLIElement>(null)
  const targetShown = targetId != null && rows.some((r) => r.id === targetId)
  useEffect(() => {
    if (targetShown) targetRef.current?.scrollIntoView?.({ behavior: 'smooth', block: 'center' })
  }, [targetShown, targetId])

  const confirmAbandon = () => {
    if (!pendingAbandon) return
    abandon.mutate(pendingAbandon, { onSettled: () => setPendingAbandon(null), onError: () => toast.error(t('ascension_progresser.state.error_title')) })
  }

  return (
    <ChartCard
      testId="progresser-objectives"
      title={t('ascension_progresser.objectives.title')}
      info={t('ascension_progresser.objectives.info')}
      trailing={
        readOnly ? undefined : (
          <span className="flex items-center gap-3">
            <ProgresserPilot playerSlug={playerSlug} titleSlug={titleSlug} objectives={objectives} />
            {!showForm && (
              <Button size="sm" variant="outline" onClick={() => setShowForm(true)}>
                {t('ascension_progresser.objectives.new')}
              </Button>
            )}
          </span>
        )
      }
    >
      {showForm ? (
        <CreateChallengeForm
          userId={playerSlug}
          titleSlug={titleSlug}
          onSuccess={() => setShowForm(false)}
          onCancel={() => setShowForm(false)}
        />
      ) : rows.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_progresser.objectives.empty_title')}
          description={t('ascension_progresser.objectives.empty_description')}
        />
      ) : (
        <ul className="-m-3">
          {rows.map((r) => (
            <ObjectiveLine
              key={r.id}
              row={r}
              targeted={r.id === targetId}
              rowRef={r.id === targetId ? targetRef : undefined}
              t={t}
              tierLabel={tierLabel}
              readOnly={readOnly}
              onAbandon={setPendingAbandon}
            />
          ))}
        </ul>
      )}
      <AlertDialog
        open={pendingAbandon != null}
        onOpenChange={(open) => !open && setPendingAbandon(null)}
        title={t('ascension_progresser.objectives.abandon_title')}
        description={t('ascension_progresser.objectives.abandon_description')}
        confirmLabel={t('ascension_progresser.objectives.abandon_confirm')}
        cancelLabel={t('ascension_progresser.objectives.cancel')}
        destructive
        busy={abandon.isPending}
        onConfirm={confirmAbandon}
      />
    </ChartCard>
  )
}
