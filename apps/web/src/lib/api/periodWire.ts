/**
 * periodWire — format de la période envoyée au serveur.
 *
 * Le magasin des filtres, les champs de date, le lien `?f=` et les saisons
 * gardent la période en « AAAA-MM-JJ ». Le serveur, lui, décode `period` en date
 * complète (« 2026-09-03T00:00:00Z ») et refuse une date seule en 400. La
 * conversion se fait ICI, en un seul point : `serializeBody` est le sérialiseur
 * du client HTTP, donc toute période envoyée (préréglage 7/30/90 jours, saisie à
 * la main, saison) la traverse sans que chaque page y pense.
 */

const DATE_SEULE = /^\d{4}-\d{2}-\d{2}$/

/** Début de la journée UTC ; une date déjà complète est rendue telle quelle. */
export function dayStartUtc(date: string): string {
  return DATE_SEULE.test(date) ? `${date}T00:00:00Z` : date
}

/** Fin de la journée UTC ; une date déjà complète est rendue telle quelle. */
export function dayEndUtc(date: string): string {
  return DATE_SEULE.test(date) ? `${date}T23:59:59Z` : date
}

function isPeriodObject(value: unknown): value is { start_date?: unknown; end_date?: unknown } {
  return typeof value === 'object' && value !== null && !Array.isArray(value) && ('start_date' in value || 'end_date' in value)
}

/** Bornes de date isolées d'un corps (Explorateur, historique) : le serveur les décode aussi en date complète. */
const BORNES_ISOLEES: Record<string, (date: string) => string> = {
  match_start_date: dayStartUtc,
  match_end_date: dayEndUtc,
}

/** JSON du corps d'une requête, avec toute période de filtres et toute borne de date au format du serveur. */
export function serializeBody(body: unknown): string {
  return JSON.stringify(body, (key, value: unknown) => {
    const borne = BORNES_ISOLEES[key]
    if (borne) return typeof value === 'string' ? borne(value) : value
    if (key !== 'period' || !isPeriodObject(value)) return value
    const { start_date: start, end_date: end } = value
    return {
      ...value,
      ...(typeof start === 'string' ? { start_date: dayStartUtc(start) } : {}),
      ...(typeof end === 'string' ? { end_date: dayEndUtc(end) } : {}),
    }
  })
}
