/**
 * ProgresserFocusChange — fenêtre « Changer de cap » (« Choisir un cap » quand aucun cap n'existe) : la dimension du profil à travailler (libellés
 * servis par le profil) et la sélection de matchs sur laquelle le mesurer. Valider démarre le nouveau cap ; le serveur
 * abandonne le cap en cours, sans pénalité, dans la même opération. Le profil n'est lu qu'à l'ouverture de la
 * fenêtre (même clé et même cache que la page Profil) ; sans dimension mesurée, la fenêtre le dit et ne propose
 * pas de démarrer.
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { apiErrorCode } from '@/lib/api/client'
import { useChangeFocus } from '../profile/queries'
import { DEFAULT_WINDOW } from '../profil/profil_logic'
import { useAscensionProfile } from '../profil/queries'
import {
  buildFocusChange,
  DEFAULT_FOCUS_SCOPE,
  FOCUS_SCOPES,
  focusChangeState,
  focusDimensions,
  focusStartErrorKey,
  type FocusScope,
} from './progresser_logic'
import { useProgresserI18n } from './useProgresserI18n'

const NOTICE_KEYS = {
  loading: 'ascension_progresser.focus.change_loading',
  error: 'ascension_progresser.focus.change_unavailable',
  none: 'ascension_progresser.focus.change_none',
} as const

const SELECT_CLASS = 'w-full rounded-md border border-border bg-background px-3 py-2 text-sm'

interface ProgresserFocusChangeProps {
  playerSlug: string
  /** Un cap existe : la fenêtre le change ; sinon elle en choisit un. */
  hasFocus: boolean
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ProgresserFocusChange({ playerSlug, hasFocus, open, onOpenChange }: ProgresserFocusChangeProps) {
  const { t, scopeLabel } = useProgresserI18n()
  const profile = useAscensionProfile(playerSlug, DEFAULT_WINDOW, DEFAULT_FOCUS_SCOPE, { enabled: open })
  const dimensions = focusDimensions(profile.data)
  const state = focusChangeState(profile, dimensions)
  const change = useChangeFocus(playerSlug)
  const [picked, setPicked] = useState('')
  const [scope, setScope] = useState<FocusScope>(DEFAULT_FOCUS_SCOPE)
  const choice = dimensions.some((d) => d.key === picked) ? picked : (dimensions[0]?.key ?? '')

  const confirm = () => {
    const request = buildFocusChange(choice, scope, dimensions)
    if (!request) return
    change.mutate(request, {
      onSuccess: () => onOpenChange(false),
      onError: (err) => toast.error(t(focusStartErrorKey(apiErrorCode(err)))),
    })
  }

  return (
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t(hasFocus ? 'ascension_progresser.focus.change' : 'ascension_progresser.focus.choose')}
      description=""
      confirmLabel={t('ascension_progresser.focus.change_confirm')}
      cancelLabel={t('ascension_progresser.focus.change_cancel')}
      busy={change.isPending}
      hideConfirm={state !== 'ready'}
      autoFocusConfirm={false}
      onConfirm={confirm}
    >
      {state !== 'ready' ? (
        <p data-testid="focus-change-notice" className="text-sm text-muted-foreground">
          {t(NOTICE_KEYS[state])}
        </p>
      ) : (
        <div className="space-y-3">
          <label className="block space-y-1">
            <span className="text-xs text-muted-foreground">{t('ascension_progresser.focus.change_axis')}</span>
            <select className={SELECT_CLASS} value={choice} onChange={(e) => setPicked(e.target.value)}>
              {dimensions.map((d) => (
                <option key={d.key} value={d.key}>
                  {d.label}
                </option>
              ))}
            </select>
          </label>
          <label className="block space-y-1">
            <span className="text-xs text-muted-foreground">{t('ascension_progresser.focus.change_playlist')}</span>
            <select className={SELECT_CLASS} value={scope} onChange={(e) => setScope(e.target.value as FocusScope)}>
              {FOCUS_SCOPES.map((p) => (
                <option key={p} value={p}>
                  {scopeLabel(p)}
                </option>
              ))}
            </select>
          </label>
        </div>
      )}
    </AlertDialog>
  )
}
