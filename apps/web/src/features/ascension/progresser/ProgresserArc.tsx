/**
 * ProgresserArc — « Arc en cours » : les étapes de l'arc dans l'ordre, chacune avec son état (terminée, en
 * cours, à venir, manquée) ; l'étape en cours porte sa barre de progression. Sans arc, un bloc vide en
 * pointillé.
 */
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { ChartCard as AscensionCard } from '@/components/ui/chart-card'
import { CreateChallengeForm } from '@/features/prestige/components/CreateChallengeForm'
import type { AscensionArc, AscensionArcStep } from '../types'
import { ArcAbandonDialog, ArcCreateDialog, ArcPresetDialog } from './ProgresserArcDialogs'
import { arcStepNumber, arcView, newArcStepTarget, stepStatusKey } from './progresser_logic'
import { useProgresserI18n } from './useProgresserI18n'

const STEP_TOKEN: Record<AscensionArcStep['status'], SemanticToken> = {
  done: 'success',
  current: 'chart-series-1',
  upcoming: 'zone-neutral',
  missed: 'warning',
}

interface ProgresserArcProps {
  playerSlug: string
  titleSlug: string
  arc: AscensionArc | undefined
  readOnly: boolean
}

type ArcDialog = 'preset' | 'create' | 'abandon' | null

export function ProgresserArc(props: ProgresserArcProps) {
  return props.arc ? <ArcInProgress {...props} arc={props.arc} /> : <ArcNone {...props} />
}

/** Sans arc : bloc vide en pointillé, avec choisir un arc prédéfini ou en créer un. */
function ArcNone({ playerSlug, titleSlug, readOnly }: ProgresserArcProps) {
  const { t } = useProgresserI18n()
  const [dialog, setDialog] = useState<ArcDialog>(null)
  return (
    <AscensionCard
      testId="progresser-arc"
      title={t('ascension_progresser.arc.title')}
      info={t('ascension_progresser.arc.info')}
      trailing={
        readOnly ? undefined : (
          <span className="flex items-center gap-2">
            <Button size="sm" variant="outline" onClick={() => setDialog('preset')}>
              {t('ascension_progresser.arc.choose')}
            </Button>
            <Button size="sm" variant="outline" onClick={() => setDialog('create')}>
              {t('ascension_progresser.arc.create')}
            </Button>
          </span>
        )
      }
    >
      <EmptyStateNotice
        title={t('ascension_progresser.arc.empty_title')}
        description={t('ascension_progresser.arc.empty_description')}
      />
      {!readOnly && (
        <>
          <ArcPresetDialog playerSlug={playerSlug} titleSlug={titleSlug} open={dialog === 'preset'} onOpenChange={(o) => setDialog(o ? 'preset' : null)} />
          <ArcCreateDialog playerSlug={playerSlug} titleSlug={titleSlug} open={dialog === 'create'} onOpenChange={(o) => setDialog(o ? 'create' : null)} />
        </>
      )}
    </AscensionCard>
  )
}

/**
 * Arc en cours (avec étapes) ou arc libre sans étape ; dans les deux cas il s'abandonne et reçoit un objectif
 * de plus (le formulaire de création d'objectif, rattaché à l'arc, remplace alors le contenu du bloc).
 */
function ArcInProgress({ playerSlug, titleSlug, arc, readOnly }: ProgresserArcProps & { arc: AscensionArc }) {
  const { t } = useProgresserI18n()
  const [dialog, setDialog] = useState<ArcDialog>(null)
  const [adding, setAdding] = useState(false)
  const free = arcView(arc) === 'free'
  const { n, total } = arcStepNumber(arc)
  return (
    <AscensionCard
      testId="progresser-arc"
      title={t('ascension_progresser.arc.title')}
      info={t('ascension_progresser.arc.info')}
      trailing={
        <span className="flex items-center gap-3">
          <span className="text-xs text-muted-foreground">
            {free ? arc.label : `${arc.label} · ${t('ascension_progresser.arc.step_of', { n, total })}`}
          </span>
          {!readOnly && (
            <span className="flex items-center gap-2">
              {!adding && (
                <Button size="sm" variant={free ? 'default' : 'outline'} onClick={() => setAdding(true)}>
                  {t('ascension_progresser.arc.add_objective')}
                </Button>
              )}
              <Button size="sm" variant="outline" onClick={() => setDialog('abandon')}>
                {t('ascension_progresser.arc.abandon')}
              </Button>
            </span>
          )}
        </span>
      }
    >
      {adding ? (
        <CreateChallengeForm
          userId={playerSlug}
          titleSlug={titleSlug}
          {...newArcStepTarget(arc)}
          onSuccess={() => setAdding(false)}
          onCancel={() => setAdding(false)}
        />
      ) : free ? (
        <EmptyStateNotice
          title={t('ascension_progresser.arc.free_title')}
          description={t('ascension_progresser.arc.free_description')}
        />
      ) : (
        <ArcSteps steps={arc.steps ?? []} />
      )}
      {!readOnly && (
        <ArcAbandonDialog
          playerSlug={playerSlug}
          titleSlug={titleSlug}
          arc={arc}
          open={dialog === 'abandon'}
          onOpenChange={(o) => setDialog(o ? 'abandon' : null)}
        />
      )}
    </AscensionCard>
  )
}

function ArcSteps({ steps }: { steps: AscensionArcStep[] }) {
  const { t } = useProgresserI18n()
  return (
    <ol className="grid gap-2 @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-4">
      {steps.map((s, i) => (
        <li
          key={`${i}-${s.label}`}
          data-testid={`arc-step-${i}`}
          data-status={s.status}
          className="space-y-1 rounded-md bg-muted/50 px-3 py-2"
        >
          <p className="text-sm font-medium text-foreground">{s.label}</p>
          <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <span
              className="inline-block h-2 w-2 rounded-full"
              style={{ backgroundColor: tokenCssVar(STEP_TOKEN[s.status]) }}
              aria-hidden
            />
            {t(stepStatusKey(s.status))}
            {s.status === 'current' && ` · ${t('ascension_progresser.arc.progress', { percent: Math.round(s.progress * 100) })}`}
          </p>
        </li>
      ))}
    </ol>
  )
}
