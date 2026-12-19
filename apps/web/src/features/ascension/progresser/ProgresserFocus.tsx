/**
 * ProgresserFocus — « Cap du moment » : l'axe travaillé (la campagne d'amélioration active), son niveau
 * au départ et actuel, puis la série lissée en courbe avec le départ. La cible est celle de l'objectif accepté du coach sur
 * cette dimension (valeur / cible, dans l'unité de l'objectif), ou un bloc en pointillé sans objectif. Sans cap, un bloc
 * vide en pointillé avec « Choisir un cap ». « Changer de cap », « Mettre en pause » / « Reprendre » et « Clore »
 * sont ceux de la campagne ; un cap en pause porte la mention « En pause ».
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { LineMarksChart } from '@/components/charts/LineMarksChart'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar } from '@/lib/accessibility'
import { formatDate } from '@/lib/formatters'
import { ChartCard } from '@/components/ui/chart-card'
import { ProgressBar } from '@/components/ui/progress-bar'
import { useCampaignMutations } from '../profile/queries'
import type { AscensionFocus } from '../types'
import { ProgresserFocusChange } from './ProgresserFocusChange'
import { buildFocusModel, type FocusTargetModel } from './progresser_logic'
import { Figure } from '../Figure'
import { useProgresserI18n, type ProgresserT } from './useProgresserI18n'

interface ProgresserFocusProps {
  playerSlug: string
  focus: AscensionFocus | undefined
  /** Profil d'un ami : le cap se lit, sans clôture. */
  readOnly: boolean
}

function PauseResumeButton({ playerSlug, focus, t }: { playerSlug: string; focus: AscensionFocus; t: ProgresserT }) {
  const { pause, resume } = useCampaignMutations(playerSlug)
  const paused = focus.status === 'paused'
  const mutation = paused ? resume : pause
  const run = () =>
    mutation.mutate(focus.id, {
      onError: () => toast.error(t(paused ? 'ascension_progresser.focus.resume_error' : 'ascension_progresser.focus.pause_error')),
    })
  return (
    <Button size="sm" variant="outline" disabled={mutation.isPending} onClick={run}>
      {t(paused ? 'ascension_progresser.focus.resume' : 'ascension_progresser.focus.pause')}
    </Button>
  )
}

function FocusActions({
  playerSlug,
  focus,
  t,
  onChange,
}: {
  playerSlug: string
  focus: AscensionFocus
  t: ProgresserT
  onChange: () => void
}) {
  return (
    <span className="flex items-center gap-2">
      <Button size="sm" variant="outline" onClick={onChange}>
        {t('ascension_progresser.focus.change')}
      </Button>
      <PauseResumeButton playerSlug={playerSlug} focus={focus} t={t} />
      <CloseButton playerSlug={playerSlug} focus={focus} t={t} />
    </span>
  )
}

function CloseButton({ playerSlug, focus, t }: { playerSlug: string; focus: AscensionFocus; t: ProgresserT }) {
  const { close } = useCampaignMutations(playerSlug)
  const [open, setOpen] = useState(false)
  const confirm = () =>
    close.mutate(focus.id, {
      onSuccess: () => setOpen(false),
      onError: () => toast.error(t('ascension_progresser.focus.close_error')),
    })
  return (
    <>
      <Button size="sm" variant="outline" onClick={() => setOpen(true)}>
        {t('ascension_progresser.focus.close')}
      </Button>
      <AlertDialog
        open={open}
        onOpenChange={setOpen}
        title={t('ascension_progresser.focus.close_title')}
        description={t('ascension_progresser.focus.close_description')}
        confirmLabel={t('ascension_progresser.focus.close_confirm')}
        cancelLabel={t('ascension_progresser.focus.close_cancel')}
        busy={close.isPending}
        onConfirm={confirm}
      />
    </>
  )
}

/** Cible du cap : l'objectif du coach sur la dimension avec son avancement, ou un bloc en pointillé sans objectif. */
function FocusTarget({ target, t }: { target: FocusTargetModel | null; t: ProgresserT }) {
  if (!target) {
    return (
      <div
        data-testid="focus-target-empty"
        className="mb-3 rounded-xl border border-dashed border-placeholder-border bg-muted/80 px-4 py-3 text-sm text-muted-foreground"
      >
        <p className="text-xs">{t('ascension_progresser.focus.target')}</p>
        <p>{t('ascension_progresser.focus.target_none')}</p>
      </div>
    )
  }
  const progress = t('ascension_progresser.focus.target_progress', { value: target.valueText, target: target.targetText })
  return (
    <div data-testid="focus-target" className="mb-3 space-y-1">
      <p className="text-xs text-muted-foreground">{t('ascension_progresser.focus.target')}</p>
      <p className="text-sm font-medium text-foreground">{target.label}</p>
      <ProgressBar
        label={target.label}
        value={target.ratio * 100}
        valueText={progress}
        className="h-2 w-full"
        fillColor={tokenCssVar('success')}
      />
      <p className="text-xs tabular-nums text-muted-foreground">{progress}</p>
    </div>
  )
}

export function ProgresserFocus({ playerSlug, focus, readOnly }: ProgresserFocusProps) {
  const { t, intlTag } = useProgresserI18n()
  const [changing, setChanging] = useState(false)
  const title = t('ascension_progresser.focus.title')
  const info = t('ascension_progresser.focus.info')
  if (!focus) {
    return (
      <ChartCard testId="progresser-focus" title={title} info={info}>
        <EmptyStateNotice
          title={t('ascension_progresser.focus.empty_title')}
          description={t('ascension_progresser.focus.empty_description')}
          actionLabel={readOnly ? undefined : t('ascension_progresser.focus.choose')}
          onAction={readOnly ? undefined : () => setChanging(true)}
        />
        {!readOnly && <ProgresserFocusChange playerSlug={playerSlug} hasFocus={false} open={changing} onOpenChange={setChanging} />}
      </ChartCard>
    )
  }
  const model = buildFocusModel(focus, intlTag, {
    start: t('ascension_progresser.focus.legend_start'),
    point: (n) => t('ascension_progresser.focus.point', { n }),
  })
  const missing = t('ascension_progresser.focus.not_measured')
  const startedOn = formatDate(focus.started_at, intlTag, { day: 'numeric', month: 'long' })
  const legend = [{ key: 'series', label: t('ascension_progresser.focus.legend_series'), color: tokenCssVar('chart-series-1') }]
  if (focus.start != null) legend.push({ key: 'start', label: t('ascension_progresser.focus.legend_start'), color: tokenCssVar('zone-neutral') })
  return (
    <ChartCard
      testId="progresser-focus"
      title={title}
      info={info}
      legend={model.points.length > 0 ? legend : undefined}
      trailing={readOnly ? undefined : <FocusActions playerSlug={playerSlug} focus={focus} t={t} onChange={() => setChanging(true)} />}
    >
      {focus.status === 'paused' && (
        <p data-testid="focus-paused" className="mb-2 inline-block rounded-md bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
          {t('ascension_progresser.focus.paused')}
        </p>
      )}
      <div className="mb-3 grid grid-cols-3 gap-3">
        <Figure testId="focus-axis" label={t('ascension_progresser.focus.axis')} value={focus.axis.label} />
        <Figure
          testId="focus-start"
          label={t('ascension_progresser.focus.start', { date: startedOn })}
          value={model.startText ?? missing}
        />
        <Figure testId="focus-current" label={t('ascension_progresser.focus.current')} value={model.currentText ?? missing} />
      </div>
      <FocusTarget target={model.target} t={t} />
      {model.points.length === 0 ? (
        <EmptyStateNotice
          size="compact"
          title={t('ascension_progresser.focus.curve_empty_title')}
          description={t('ascension_progresser.focus.curve_empty_description')}
        />
      ) : (
        <LineMarksChart points={model.points} references={model.references} smooth token="chart-series-1" />
      )}
      {!readOnly && <ProgresserFocusChange playerSlug={playerSlug} hasFocus open={changing} onOpenChange={setChanging} />}
    </ChartCard>
  )
}
