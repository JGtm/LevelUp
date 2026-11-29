/**
 * HistoryLimitField — le choix de la profondeur d'historique d'un titre : « Tout l'historique »,
 * « Depuis le… » (une date) ou « Les … derniers matchs » (un nombre). Présentationnel et contrôlé : le
 * brouillon vit chez l'appelant (Réglages › Synchronisation, première synchronisation), qui valide
 * (`limitFromDraft`) et enregistre. Seul le champ du genre choisi est affiché.
 */
import { Input } from '@/components/ui/input'
import type { Locale } from '@/lib/i18n/locale'

import { todayUtc, type HistoryLimitDraft, type HistoryLimitIssue, type HistoryLimitKind } from './historyLimit.logic'
import { getHistoryLimitText } from './historyLimitText'

interface HistoryLimitFieldProps {
  value: HistoryLimitDraft
  onChange: (next: HistoryLimitDraft) => void
  locale: Locale
  /** Distingue les groupes de radios de plusieurs titres sur une même page. */
  idPrefix: string
  disabled?: boolean
  /** Ce qui manque ou déborde dans la saisie, quand l'appelant l'a constaté. */
  issue?: HistoryLimitIssue | null
}

export function HistoryLimitField({ value, onChange, locale, idPrefix, disabled, issue }: HistoryLimitFieldProps) {
  const t = getHistoryLimitText(locale)
  const options: ReadonlyArray<readonly [HistoryLimitKind, string]> = [
    ['all', t.optionAll],
    ['since', t.optionSince],
    ['last', t.optionLast],
  ]
  return (
    <fieldset className="space-y-2" disabled={disabled} data-testid={`${idPrefix}-limit-field`}>
      <legend className="text-xs font-medium text-muted-foreground">{t.groupLabel}</legend>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
        {options.map(([kind, label]) => (
          <label key={kind} className="flex cursor-pointer items-center gap-1.5 text-sm">
            <input
              type="radio"
              name={`${idPrefix}-limit-kind`}
              value={kind}
              checked={value.kind === kind}
              onChange={() => onChange({ ...value, kind })}
            />
            {label}
          </label>
        ))}
      </div>
      {value.kind === 'since' && (
        <div className="flex max-w-xs flex-col gap-1">
          <label htmlFor={`${idPrefix}-limit-since`} className="text-xs text-muted-foreground">
            {t.sinceLabel}
          </label>
          <Input
            id={`${idPrefix}-limit-since`}
            type="date"
            max={todayUtc()}
            value={value.since}
            onChange={(e) => onChange({ ...value, since: e.target.value })}
            aria-invalid={issue === 'since_missing' || issue === 'since_invalid' || issue === 'since_future'}
          />
        </div>
      )}
      {value.kind === 'last' && (
        <div className="flex max-w-xs flex-col gap-1">
          <label htmlFor={`${idPrefix}-limit-matches`} className="text-xs text-muted-foreground">
            {t.matchesLabel}
          </label>
          <span className="flex items-center gap-2">
            <Input
              id={`${idPrefix}-limit-matches`}
              type="number"
              inputMode="numeric"
              min={1}
              step={1}
              value={value.matches}
              onChange={(e) => onChange({ ...value, matches: e.target.value })}
              aria-invalid={issue === 'matches_invalid'}
            />
            <span className="shrink-0 text-sm text-foreground">{t.matchesUnit}</span>
          </span>
        </div>
      )}
      {issue && (
        <p role="alert" className="text-xs text-destructive">
          {t.issues[issue]}
        </p>
      )}
    </fieldset>
  )
}
