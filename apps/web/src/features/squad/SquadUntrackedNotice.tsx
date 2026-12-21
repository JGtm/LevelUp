/**
 * SquadUntrackedNotice — ligne discrète sous le choix de l'escouade pour les coéquipiers sans note de
 * performance ni rang : sans profil dans LevelUp (l'administrateur, qui est aussi l'utilisateur unique d'une
 * application de bureau, lance leur synchronisation d'ici ; les autres lisent qu'il est seul à pouvoir le
 * faire) ou dont la première synchronisation tourne (aucun bouton).
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { HistoryLimitField } from '@/features/_shared/historyLimit/HistoryLimitField'
import {
  limitFromDraft,
  todayUtc,
  type HistoryLimitDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import type { TeammateRow } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'
import { useFollowTeammates, type TeammateToFollow } from './followTeammates'
import { getSquadText } from './i18n'

interface SquadUntrackedNoticeProps {
  /** Coéquipiers sélectionnés sans profil (`classifyDataIssues`). */
  untracked: string[]
  /** Coéquipiers dont la première synchronisation tourne. */
  syncing: string[]
  /** Lignes de la page : elles portent le xuid, sans lequel un joueur ne se synchronise pas. */
  teammates: TeammateRow[]
}

/** Liste de noms dans la langue (« A et B », « A, B et C »). */
function joinNames(locale: Locale, names: string[]): string {
  return new Intl.ListFormat(intlLocale(locale), { type: 'conjunction' }).format(names)
}

export function SquadUntrackedNotice({ untracked, syncing, teammates }: SquadUntrackedNoticeProps) {
  const locale = useAppShellStore((s) => s.locale)
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  const t = getSquadText(locale).untracked
  const [open, setOpen] = useState(false)
  if (untracked.length === 0 && syncing.length === 0) return null

  const players: TeammateToFollow[] = untracked.flatMap((gamertag) => {
    const xuid = teammates.find((row) => row.gamertag === gamertag)?.xuid
    return xuid ? [{ gamertag, xuid }] : []
  })
  const canSync = isAdmin && players.length > 0

  return (
    <div className="mx-4 mt-2 space-y-1 text-xs text-muted-foreground" data-testid="squad-untracked">
      {untracked.length > 0 && (
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1" data-testid="squad-untracked-missing">
          <span>
            {t.missing(joinNames(locale, untracked), untracked.length)}
            {!isAdmin && ` ${t.adminOnly(untracked.length)}`}
          </span>
          {canSync && (
            <Button type="button" size="sm" variant="outline" onClick={() => setOpen(true)}>
              {t.sync(players.length)}
            </Button>
          )}
        </p>
      )}
      {syncing.length > 0 && (
        <p data-testid="squad-syncing">{t.syncing(joinNames(locale, syncing), syncing.length)}</p>
      )}
      {open && <FollowDialog players={players} onClose={() => setOpen(false)} />}
    </div>
  )
}

interface FollowDialogProps {
  players: TeammateToFollow[]
  onClose: () => void
}

/** Confirmation de la synchronisation, avec la profondeur d'historique (par défaut : à partir d'aujourd'hui). */
function FollowDialog({ players, onClose }: FollowDialogProps) {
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
          if (followed.length > 0) toast.success(t.success(joinNames(locale, followed)))
          if (failed.length > 0) toast.error(t.failure(joinNames(locale, failed)))
          onClose()
        },
      },
    )
  }

  return (
    <AlertDialog
      open
      onOpenChange={(next) => !next && onClose()}
      title={t.dialogTitle(joinNames(locale, players.map((p) => p.gamertag)))}
      description={t.dialogDescription(players.length)}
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
