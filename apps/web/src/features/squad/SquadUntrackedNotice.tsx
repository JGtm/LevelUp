/**
 * SquadUntrackedNotice — bandeau des coéquipiers sélectionnés que LevelUp ne suit pas : ce qui manque à la
 * page, et comment les suivre. L'administrateur (l'utilisateur unique d'une application de bureau en est un)
 * les ajoute d'ici ; les autres lisent à qui le demander.
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Notice } from '@/components/ui/notice'
import { HistoryLimitField } from '@/features/_shared/historyLimit/HistoryLimitField'
import {
  limitFromDraft,
  todayUtc,
  type HistoryLimitDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import type { TeammateRow } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters'
import { useAppShellStore } from '@/stores/appShellStore'
import { useFollowTeammates, type TeammateToFollow } from './followTeammates'
import { getSquadText } from './i18n'

interface SquadUntrackedNoticeProps {
  /** Coéquipiers sélectionnés sans profil suivi (`untrackedTeammates`). */
  gamertags: string[]
  /** Lignes de la page : elles portent le xuid, sans lequel un joueur ne se synchronise pas. */
  teammates: TeammateRow[]
}

export function SquadUntrackedNotice({ gamertags, teammates }: SquadUntrackedNoticeProps) {
  const locale = useAppShellStore((s) => s.locale)
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  const t = getSquadText(locale).untracked
  const [open, setOpen] = useState(false)
  if (gamertags.length === 0) return null

  const joinNames = (names: string[]) => new Intl.ListFormat(intlLocale(locale), { type: 'conjunction' }).format(names)
  const players: TeammateToFollow[] = gamertags.flatMap((gamertag) => {
    const xuid = teammates.find((row) => row.gamertag === gamertag)?.xuid
    return xuid ? [{ gamertag, xuid }] : []
  })
  const canFollow = isAdmin && players.length > 0
  const followNames = joinNames(players.map((p) => p.gamertag))

  return (
    <div className="mx-4 mt-3">
      <Notice tone="info" title={t.title(joinNames(gamertags), gamertags.length)} testId="squad-untracked">
        <p>{t.missing}</p>
        {!isAdmin && <p className="mt-1">{t.askAdmin}</p>}
        {canFollow && (
          <Button type="button" size="sm" variant="outline" className="mt-2" onClick={() => setOpen(true)}>
            {t.follow(followNames, players.length)}
          </Button>
        )}
      </Notice>
      {open && <FollowDialog players={players} joinNames={joinNames} onClose={() => setOpen(false)} />}
    </div>
  )
}

interface FollowDialogProps {
  players: TeammateToFollow[]
  joinNames: (names: string[]) => string
  onClose: () => void
}

/** Confirmation du suivi, avec la profondeur d'historique (par défaut : à partir d'aujourd'hui). */
function FollowDialog({ players, joinNames, onClose }: FollowDialogProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = getSquadText(locale).untracked
  const follow = useFollowTeammates()
  const [draft, setDraft] = useState<HistoryLimitDraft>(() => ({ kind: 'since', since: todayUtc(), matches: '' }))
  const [issue, setIssue] = useState<HistoryLimitIssue | null>(null)

  function handleConfirm() {
    const parsed = limitFromDraft(draft)
    if (!parsed.ok) {
      setIssue(parsed.issue)
      return
    }
    follow.mutate(
      { players, limit: parsed.limit },
      {
        onSuccess: ({ followed, failed }) => {
          if (followed.length > 0) toast.success(t.success(joinNames(followed)))
          if (failed.length > 0) toast.error(t.failure(joinNames(failed)))
          onClose()
        },
      },
    )
  }

  return (
    <AlertDialog
      open
      onOpenChange={(next) => !next && onClose()}
      title={t.dialogTitle(joinNames(players.map((p) => p.gamertag)))}
      description={t.dialogDescription}
      confirmLabel={t.confirm}
      cancelLabel={t.cancel}
      busy={follow.isPending}
      onConfirm={handleConfirm}
    >
      <HistoryLimitField
        value={draft}
        onChange={(next) => {
          setDraft(next)
          setIssue(null)
        }}
        locale={locale}
        idPrefix="squad-follow"
        disabled={follow.isPending}
        issue={issue}
      />
    </AlertDialog>
  )
}
