/**
 * historyLimit.logic — la limite d'historique choisie par le joueur sur un titre : tout l'historique, depuis
 * une date, ou les N derniers matchs. Brouillon de saisie (texte des champs) et conversion vers le corps de
 * la requête. Aucune dépendance React.
 *
 * Les bornes sont celles du serveur (`domain.HistoryLimitMaxMatches`) : le serveur reste juge, l'écran
 * évite seulement un aller-retour pour une saisie qu'il sait refusée.
 */
import type { HistoryLimit } from '@/lib/api/types'

export type HistoryLimitKind = HistoryLimit['kind']

/** Plus grand nombre de matchs récents accepté (profondeur maximale d'un parcours de l'historique). */
export const HISTORY_LIMIT_MAX_MATCHES = 50_000

/** Ce que les champs du formulaire contiennent : le genre, la date saisie, le nombre saisi (textes). */
export interface HistoryLimitDraft {
  kind: HistoryLimitKind
  /** AAAA-MM-JJ, tel que le champ date le donne. */
  since: string
  matches: string
}

export const ALL_HISTORY_DRAFT: HistoryLimitDraft = { kind: 'all', since: '', matches: '' }

/** Ce qui manque ou déborde dans une saisie. */
export type HistoryLimitIssue = 'since_missing' | 'since_invalid' | 'since_future' | 'matches_invalid'

export type HistoryLimitParse = { ok: true; limit: HistoryLimit } | { ok: false; issue: HistoryLimitIssue }

/** Le brouillon d'une limite servie par le serveur (celle qu'une fiche porte déjà). */
export function draftFromLimit(limit: HistoryLimit | null | undefined): HistoryLimitDraft {
  if (!limit || limit.kind === 'all') return ALL_HISTORY_DRAFT
  if (limit.kind === 'since') return { kind: 'since', since: limit.since ?? '', matches: '' }
  return { kind: 'last', since: '', matches: limit.matches ? String(limit.matches) : '' }
}

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/

function isRealDate(day: string): boolean {
  if (!DATE_RE.test(day)) return false
  const d = new Date(`${day}T00:00:00Z`)
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === day
}

/** Le corps de la requête pour un brouillon, ou ce qui l'en empêche. Les champs étrangers au genre sont écartés. */
/** Le jour courant en UTC (AAAA-MM-JJ), celui que le serveur compare : une date postérieure n'a aucun match. */
export function todayUtc(now: Date = new Date()): string {
  return now.toISOString().slice(0, 10)
}

export function limitFromDraft(draft: HistoryLimitDraft, today: string = todayUtc()): HistoryLimitParse {
  if (draft.kind === 'all') return { ok: true, limit: { kind: 'all' } }
  if (draft.kind === 'since') {
    const since = draft.since.trim()
    if (since === '') return { ok: false, issue: 'since_missing' }
    if (!isRealDate(since)) return { ok: false, issue: 'since_invalid' }
    if (since > today) return { ok: false, issue: 'since_future' }
    return { ok: true, limit: { kind: 'since', since } }
  }
  const text = draft.matches.trim()
  const n = /^\d+$/.test(text) ? Number(text) : Number.NaN
  if (!Number.isInteger(n) || n < 1 || n > HISTORY_LIMIT_MAX_MATCHES) return { ok: false, issue: 'matches_invalid' }
  return { ok: true, limit: { kind: 'last', matches: n } }
}

/** Les deux limites disent-elles la même chose ? (« all » sans date ni nombre.) */
export function sameLimit(a: HistoryLimit | null | undefined, b: HistoryLimit | null | undefined): boolean {
  const kindA = a?.kind ?? 'all'
  const kindB = b?.kind ?? 'all'
  if (kindA !== kindB) return false
  if (kindA === 'since') return (a?.since ?? '') === (b?.since ?? '')
  if (kindA === 'last') return (a?.matches ?? 0) === (b?.matches ?? 0)
  return true
}
