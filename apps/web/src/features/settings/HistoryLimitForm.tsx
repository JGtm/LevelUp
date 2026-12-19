/**
 * HistoryLimitForm — le réglage de la profondeur d'historique d'un titre, sous l'état de son historique
 * (Réglages › Synchronisation). Le choix part d'un brouillon, validé à l'enregistrement : le serveur range
 * la limite dans la fiche du profil suivi, puis l'état de l'historique est relu.
 *
 * Le formulaire repart de la limite servie à chaque changement de celle-ci (le parent le remonte sur la
 * clé du libellé) : un enregistrement réussi remet le brouillon au niveau du serveur.
 */
import { useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { HistoryLimitField } from '@/features/_shared/historyLimit/HistoryLimitField'
import {
  draftFromLimit,
  limitFromDraft,
  sameLimit,
  type HistoryLimitDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import { useSetHistoryLimit } from '@/features/_shared/historyLimit/historyLimitQueries'
import { getHistoryLimitText } from '@/features/_shared/historyLimit/historyLimitText'
import type { HistoryLimit } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

interface HistoryLimitFormProps {
  playerSlug: string
  titleSlug: string
  /** La limite que la fiche porte aujourd'hui (servie avec l'état de l'historique). */
  current: HistoryLimit
  locale: Locale
  /** La session ne peut pas écrire sur ce profil : le réglage est affiché, sans enregistrement. */
  readOnly?: boolean
}

export function HistoryLimitForm({ playerSlug, titleSlug, current, locale, readOnly }: HistoryLimitFormProps) {
  const t = getHistoryLimitText(locale)
  const [draft, setDraft] = useState<HistoryLimitDraft>(() => draftFromLimit(current))
  const [issue, setIssue] = useState<HistoryLimitIssue | null>(null)
  const save = useSetHistoryLimit(playerSlug)

  const parsed = limitFromDraft(draft)
  const unchanged = parsed.ok && sameLimit(parsed.limit, current)

  function handleChange(next: HistoryLimitDraft) {
    setDraft(next)
    setIssue(null)
  }

  function handleSave() {
    const result = limitFromDraft(draft)
    if (!result.ok) {
      setIssue(result.issue)
      return
    }
    save.mutate(
      { titleSlug, limit: result.limit },
      {
        onSuccess: () => toast.success(t.saved),
        onError: () => toast.error(t.saveFailed),
      },
    )
  }

  return (
    <div className="mt-3 space-y-2" data-testid={`history-limit-form-${titleSlug}`}>
      <HistoryLimitField
        value={draft}
        onChange={handleChange}
        locale={locale}
        idPrefix={`history-${titleSlug}`}
        disabled={readOnly || save.isPending}
        issue={issue}
      />
      <p className="text-xs text-muted-foreground">{t.hint}</p>
      {!readOnly && (
        <Button size="sm" onClick={handleSave} disabled={save.isPending || unchanged}>
          {save.isPending ? t.saving : t.save}
        </Button>
      )}
    </div>
  )
}
