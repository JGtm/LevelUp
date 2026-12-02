/**
 * PoolSharingChoice — la question de consentement « mise en commun du jeton » : titre, explication,
 * lien vers la politique de confidentialité, deux boutons de même poids. Aucun n'est présélectionné :
 * un accord par défaut ne serait pas un consentement. Tant que rien n'est choisi, le jeton ne sert que
 * son propriétaire.
 *
 * Partagée entre le bandeau de première connexion (`components/shell/PoolSharingBanner`, qui confirme
 * par un toast via `onResult`) et l'assistant de premier lancement (qui n'a pas de toast : `showState`
 * dit l'état et l'échec en ligne). Les textes sont ceux de `poolSharingText`.
 */
import { useState } from 'react'
import { Link } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { useAppShellStore } from '@/stores/appShellStore'
import { getPoolSharingText } from './poolSharingText'
import { useSetPoolSharing } from './poolSharingQueries'

export type PoolSharingResult = 'granted' | 'declined' | 'failed'

interface PoolSharingChoiceProps {
  /** Dit l'état courant (choisi ou non) et l'échec sous les boutons. */
  showState?: boolean
  /** Résultat de chaque décision, pour un appelant qui veut le confirmer à sa façon. */
  onResult?: (result: PoolSharingResult) => void
}

export function PoolSharingChoice({ showState = false, onResult }: PoolSharingChoiceProps) {
  const poolSharing = useAppShellStore((s) => s.poolSharing)
  const locale = useAppShellStore((s) => s.locale)
  const mutation = useSetPoolSharing()
  const [failed, setFailed] = useState(false)
  const t = getPoolSharingText(locale)

  function decide(granted: boolean) {
    setFailed(false)
    mutation.mutate(granted, {
      onSuccess: () => onResult?.(granted ? 'granted' : 'declined'),
      onError: () => {
        setFailed(true)
        onResult?.('failed')
      },
    })
  }

  const decided = poolSharing === 'granted' || poolSharing === 'declined'
  const stateText = {
    granted: t.stateGranted,
    declined: t.stateDeclined,
    undecided: t.stateUndecided,
    unavailable: '',
  }[poolSharing]

  return (
    <div>
      <p className="font-medium text-foreground">{t.bannerTitle}</p>
      <p className="mt-1 max-w-3xl text-muted-foreground">
        {t.bannerBody}{' '}
        <Link to="/privacy" className="underline underline-offset-2 hover:text-foreground">
          {t.learnMore}
        </Link>
      </p>
      <div className="mt-3 flex flex-wrap gap-2">
        <Button
          size="sm"
          variant="outline"
          disabled={mutation.isPending}
          aria-pressed={decided ? poolSharing === 'granted' : undefined}
          onClick={() => decide(true)}
        >
          {t.accept}
        </Button>
        <Button
          size="sm"
          variant="outline"
          disabled={mutation.isPending}
          aria-pressed={decided ? poolSharing === 'declined' : undefined}
          onClick={() => decide(false)}
        >
          {t.decline}
        </Button>
      </div>
      {showState && failed && (
        <p role="alert" className="mt-2 text-xs text-destructive">
          {t.toastFailed}
        </p>
      )}
      {showState && !failed && stateText !== '' && (
        <p className="mt-2 text-xs text-muted-foreground">{stateText}</p>
      )}
    </div>
  )
}
