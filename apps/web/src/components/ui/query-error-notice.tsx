import { Button } from './button'
import { Notice } from './notice'

interface QueryErrorNoticeProps {
  title: string
  retryLabel: string
  onRetry: () => void
  testId?: string
}

/** Lecture échouée : bandeau d'erreur avec un bouton qui relance la lecture. Distinct du chargement et du vide. */
export function QueryErrorNotice({ title, retryLabel, onRetry, testId }: QueryErrorNoticeProps) {
  return (
    <Notice tone="error" title={title} testId={testId}>
      <Button size="sm" variant="outline" className="mt-2" onClick={onRetry}>
        {retryLabel}
      </Button>
    </Notice>
  )
}
