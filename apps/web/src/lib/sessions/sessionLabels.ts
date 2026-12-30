/**
 * lib/sessions/sessionLabels — l'identite d'un LABEL DE SESSION, et sa reconciliation.
 *
 * ─── POURQUOI CE MODULE EXISTE, ET POURQUOI IL EST DANS `lib/` ────────────────
 *
 * Un label de session est fabrique cote Go (`buildSessionLabel`) et embarque son
 * COMPTE DE MATCHS : « 02/04/2026 19:00–23:45 (13) ». Le backend, lui, filtre par
 * EGALITE STRICTE sur ce label. Deux matchs de plus a la prochaine synchronisation, et
 * un label persiste (URL partagee, miroir localStorage) devient un ZOMBIE : il ne
 * correspond plus a aucune session, la case a cocher n'existe plus, et la lecture
 * revient vide sans que rien ne l'explique.
 *
 * La reconciliation vient de la page Escouade, qui a rencontre le probleme la premiere.
 * Elle a ete DEPLACEE ici le 2026-09-06 parce que l'onglet Tactique persiste lui aussi
 * des labels de session : deux consommateurs, une seule definition — la recopier aurait
 * donne deux notions d'identite d'une session (CLAUDE.md n 6).
 */
import type { SessionLabelEntry } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

/**
 * Retire le suffixe " (N)" (match-count figé au sync, cf. buildSessionLabel
 * côté Go) d'un label de session pour obtenir une clé d'identité stable.
 */
export function stripSessionCountSuffix(label: string): string {
  return label.replace(/\s*\(\d+\)\s*$/, '').trim()
}

/**
 * Réconcilie les labels de sessions pickés contre la liste de sessions courante.
 *
 * Les labels backend embarquent un suffixe " (N)" qui change au gré des syncs.
 * Un label persisté en localStorage avec un ancien compte devient un "zombie" :
 * compté par le rail mais sans case à cocher correspondante (donc indécochable)
 * et filtré à 0 match côté backend. On remappe chaque label pické vers sa forme
 * courante (matching sur la clé sans suffixe) et on droppe les zombies
 * introuvables + les doublons. L'ordre des labels valides est préservé.
 */
export function reconcileSquadSessionLabels(
  picked: string[],
  sessions: SessionLabelEntry[],
): string[] {
  if (picked.length === 0 || sessions.length === 0) return picked
  const currentByKey = new Map(sessions.map((s) => [stripSessionCountSuffix(s.label), s.label]))
  const reconciled: string[] = []
  for (const label of picked) {
    const current = currentByKey.get(stripSessionCountSuffix(label))
    if (current && !reconciled.includes(current)) reconciled.push(current)
  }
  return reconciled
}

/** « 23/07/2026 20:04–21:14 (4) » ou « 23/07/2026 20:04 (1) » : la forme de `buildSessionLabel` (Go), en UTC. */
const SESSION_LABEL = /^(\d{2})\/(\d{2})\/(\d{4}) (\d{2}):(\d{2})(?:–(\d{2}):(\d{2}))?(\s*\(\d+\))?\s*$/

/**
 * Le TEXTE d'une session à l'écran : son label, à l'heure du navigateur et au format de la langue.
 *
 * Le label du serveur est une CLÉ, écrite en UTC : il se renvoie et se compare tel quel, il ne s'affiche jamais
 * (les heures seraient décalées de celles des matchs). Un texte d'une autre forme (« 2026-S18 ») est rendu tel quel.
 */
export function sessionLabelText(label: string, locale: Locale): string {
  const m = SESSION_LABEL.exec(label)
  if (!m) return label
  const [, day, month, year, h1, min1, h2, min2, count = ''] = m
  const at = (h: string, min: string, days = 0) => new Date(Date.UTC(+year, +month - 1, +day + days, +h, +min))
  const tag = intlLocale(locale)
  const time = (d: Date) => d.toLocaleTimeString(tag, { hour: '2-digit', minute: '2-digit' })
  const start = at(h1, min1)
  // Le label ne porte que le jour du début : une fin plus petite est celle du lendemain (compte les nuits de changement d'heure).
  const endDay = h2 && `${h2}${min2}` < `${h1}${min1}` ? 1 : 0
  const date = start.toLocaleDateString(tag, { day: '2-digit', month: '2-digit', year: 'numeric' })
  return `${date} ${time(start)}${h2 ? `–${time(at(h2, min2, endDay))}` : ''}${count}`
}
