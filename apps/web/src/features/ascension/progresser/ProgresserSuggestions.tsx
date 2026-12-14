/**
 * ProgresserSuggestions — « Suggestions du coach » : pour chacune, le pourquoi (la mesure du profil et sa
 * référence), la mesure et sa portée (« atteinte H fois sur N »), puis Accepter et Ignorer, qui passent par
 * les mutations du coach. Sans suggestion, un bloc vide en pointillé.
 */
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { useAcceptCoachProposal, useDismissCoachProposal } from '@/features/coach/queries'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionProposal } from '../types'
import { reachOf } from './progresser_logic'
import { useProgresserI18n, type ProgresserT } from './useProgresserI18n'

interface ProgresserSuggestionsProps {
  playerSlug: string
  proposals: readonly AscensionProposal[]
  readOnly: boolean
}

interface LineProps {
  proposal: AscensionProposal
  t: ProgresserT
  tierLabel: (tier: string) => string
  readOnly: boolean
  accepting: boolean
  dismissing: boolean
  onAccept: (id: string) => void
  onDismiss: (id: string) => void
}

function SuggestionLine({ proposal: p, t, tierLabel, readOnly, accepting, dismissing, onAccept, onDismiss }: LineProps) {
  const reach = reachOf(p)
  const busy = accepting || dismissing
  return (
    <li
      data-testid={`suggestion-${p.id}`}
      className="grid gap-3 border-t border-border px-3 py-3 first:border-t-0 @grille-md/page:grid-cols-[minmax(0,1fr)_auto]"
    >
      <div className="min-w-0 space-y-1">
        <p className="text-sm font-medium text-foreground">
          {p.label}{' '}
          <span className="text-xs font-normal text-muted-foreground">
            {t('ascension_progresser.suggestions.meta', { tier: tierLabel(p.tier), points: p.points })}
          </span>
        </p>
        <p className="text-xs text-muted-foreground">
          <span className="font-medium text-foreground">{t('ascension_progresser.suggestions.why')} : </span>
          {p.why}
        </p>
        {(p.measure || reach) && (
          <p className="text-xs text-muted-foreground" data-testid={`suggestion-reach-${p.id}`}>
            <span className="font-medium text-foreground">{t('ascension_progresser.suggestions.measure')} : </span>
            {[p.measure?.label, reach ? t('ascension_progresser.suggestions.reach', reach) : null].filter(Boolean).join(' · ')}
          </p>
        )}
      </div>
      {!readOnly && (
        <div className="flex items-start gap-2">
          <Button size="sm" disabled={busy} onClick={() => onAccept(p.id)}>
            {accepting ? t('ascension_progresser.suggestions.accepting') : t('ascension_progresser.suggestions.accept')}
          </Button>
          <Button size="sm" variant="ghost" disabled={busy} onClick={() => onDismiss(p.id)}>
            {dismissing ? t('ascension_progresser.suggestions.ignoring') : t('ascension_progresser.suggestions.ignore')}
          </Button>
        </div>
      )}
    </li>
  )
}

export function ProgresserSuggestions({ playerSlug, proposals, readOnly }: ProgresserSuggestionsProps) {
  const { t, tierLabel } = useProgresserI18n()
  const accept = useAcceptCoachProposal(playerSlug)
  const dismiss = useDismissCoachProposal(playerSlug)

  const onAccept = (id: string) =>
    accept.mutate(id, {
      onSuccess: () => toast.success(t('ascension_progresser.suggestions.accepted')),
      onError: () => toast.error(t('ascension_progresser.suggestions.accept_error')),
    })
  const onDismiss = (id: string) =>
    dismiss.mutate(id, {
      onSuccess: () => toast.success(t('ascension_progresser.suggestions.ignored')),
      onError: () => toast.error(t('ascension_progresser.suggestions.ignore_error')),
    })

  return (
    <ChartCard
      testId="progresser-suggestions"
      title={t('ascension_progresser.suggestions.title')}
      info={t('ascension_progresser.suggestions.info')}
    >
      {proposals.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_progresser.suggestions.empty_title')}
          description={t('ascension_progresser.suggestions.empty_description')}
        />
      ) : (
        <ul className="-m-3">
          {proposals.map((p) => (
            <SuggestionLine
              key={p.id}
              proposal={p}
              t={t}
              tierLabel={tierLabel}
              readOnly={readOnly}
              accepting={accept.isPending && accept.variables === p.id}
              dismissing={dismiss.isPending && dismiss.variables === p.id}
              onAccept={onAccept}
              onDismiss={onDismiss}
            />
          ))}
        </ul>
      )}
    </ChartCard>
  )
}
