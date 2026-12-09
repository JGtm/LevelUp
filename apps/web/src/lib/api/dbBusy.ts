/**
 * Erreurs passagères de lecture : classement unique et nouvel essai automatique.
 *
 * Une lecture qui échoue tombe dans l'une de trois familles (`classifyApiError`), la seule
 * fonction de classement du web :
 *  - `db_busy` : le serveur répond 503 avec le code `db_busy` (et `Retry-After: 5`) quand une
 *    lecture n'a pas pu passer parce qu'une écriture longue tient la base (synchronisation,
 *    recalcul des notes au démarrage) ;
 *  - `transient` : une panne qui peut passer seule : réseau coupé (le `fetch` du client rejette,
 *    marqué `NetworkFailure`), délai dépassé (`TimeoutError`), toute erreur serveur 5xx hors base occupée ;
 *  - `permanent` : tout le reste, dont les 401, 403, 404 et les autres 4xx (la requête elle-même
 *    est en cause, la rejouer ne changerait rien) et les erreurs de programmation (dont toute `TypeError` qui
 *    ne vient pas d'un échec de `fetch`).
 *
 * Ce qu'en font les pages (règle du 2026-12-08) : une page SANS donnée qui reçoit une base
 * occupée cède la place au message « Données en cours de mise à jour » ; une page déjà chargée
 * garde ses données avec ce message en bandeau, pour la base occupée comme pour toute erreur
 * `transient`. Une erreur `permanent` remplace toujours la page. Le nouvel essai promis par le
 * bandeau existe pour les deux familles (`dbBusyRefetchInterval` : 5 s, ou 30 s pour une erreur serveur) ; une erreur
 * `transient` sur une page sans donnée garde son écran d'erreur et son bouton, sans sondage.
 *
 * Un seul prédicat de base occupée côté web, comme côté serveur (`dbfault`) : 503 ET un code de
 * base occupée. Un autre 503 (route sous capacité absente, service non câblé) est `transient`.
 *
 * L'accueil sert ses propres codes pour la même situation (`home_page_db_busy`, bascule d'une
 * synchronisation ; `home_page_db_recovering`, connexion en cours de récupération) : ils comptent
 * comme `db_busy`, sans changer le contrat de l'API.
 */
import { apiErrorCode } from './client'

/** Période du nouvel essai tant que la dernière erreur est passagère (= `Retry-After`). */
export const DB_BUSY_RETRY_MS = 5_000

/**
 * Période du nouvel essai d'une erreur serveur (500, 503 hors base occupée) d'une page déjà chargée. Choix du
 * 2026-12-09 : une erreur 500 durable ne se guérit pas en 5 s, et chaque essai relance le calcul côté serveur,
 * souvent le plus lourd de la page ; un essai toutes les 5 s sans fin le martelait. 30 s donne au plus deux
 * essais par minute (le serveur qui se rétablit est retrouvé en moins d'une demi-minute) sans plafond d'essais :
 * la page se rétablit seule dès que le serveur répond. La base occupée (réponse annoncée `Retry-After: 5`) et la
 * panne de réseau ou le délai dépassé (rien ne charge le serveur) gardent `DB_BUSY_RETRY_MS`.
 */
export const SERVER_ERROR_RETRY_MS = 30_000

/** Codes machine servis par le serveur pour une base occupée (503 seulement). */
const DB_BUSY_CODES: ReadonlySet<string> = new Set(['db_busy', 'home_page_db_busy', 'home_page_db_recovering'])

/**
 * Noms d'erreur d'une panne de réseau ou d'un délai dépassé : `NetworkFailure` (échec de `fetch` marqué par le
 * client, `client.ts`), `TimeoutError` (signal de délai) et `NetworkError`. Une `TypeError` nue n'en fait pas partie :
 * c'est un défaut de programmation, donc une erreur permanente.
 */
const NETWORK_ERROR_NAMES: ReadonlySet<string> = new Set(['NetworkFailure', 'TimeoutError', 'NetworkError'])

/** Premier statut d'une erreur serveur. */
const FIRST_SERVER_ERROR_STATUS = 500

/**
 * Statuts de passerelle jamais rejoués ni relancés seuls (plan perf 2026-09-23, D3.3) : 502 (réponse
 * coupée ou proxy sans réponse) et 504 (délai du proxy dépassé). Le 2026-09-23, une page Escouade
 * tronquée par le serveur remontait en 502 et le rejeu relançait deux fois le même calcul lourd. Ils
 * restent des erreurs passagères pour l'affichage (page gardée, bandeau) ; seul le nouvel essai
 * automatique leur est refusé. 500 et 503 restent rejoués, sauf la base occupée.
 */
export const GATEWAY_STATUSES_NOT_RETRIED: ReadonlySet<number> = new Set([502, 504])

export type ApiErrorClass = 'db_busy' | 'transient' | 'permanent'

/** Classement d'une erreur de lecture : la seule porte, aucune page ne reclasse. */
export function classifyApiError(err: unknown): ApiErrorClass {
  if (err == null || typeof err !== 'object') return 'permanent'
  const { status, name } = err as { status?: unknown; name?: unknown }
  const code = apiErrorCode(err)
  if (status === 503 && code != null && DB_BUSY_CODES.has(code)) return 'db_busy'
  if (typeof status === 'number') return status >= FIRST_SERVER_ERROR_STATUS ? 'transient' : 'permanent'
  return typeof name === 'string' && NETWORK_ERROR_NAMES.has(name) ? 'transient' : 'permanent'
}

/** L'erreur d'une requête est-elle une base occupée (503 et un des codes ci-dessus) ? */
export function isDbBusyError(err: unknown): boolean {
  return classifyApiError(err) === 'db_busy'
}

/** L'erreur est-elle passagère (base occupée comprise) ? */
export function isTransientError(err: unknown): boolean {
  return classifyApiError(err) !== 'permanent'
}

/**
 * `refetchInterval` d'une requête selon sa dernière erreur : 5 s tant qu'elle est une base occupée, ou une
 * panne de réseau ou un délai dépassé d'une requête qui a déjà ses données (`hasData`) ; 30 s
 * (`SERVER_ERROR_RETRY_MS`) pour une erreur serveur de cette requête ; sinon aucun rechargement. Les statuts de
 * passerelle (`GATEWAY_STATUSES_NOT_RETRIED`) ne sont jamais relancés. La requête qui réussit efface son erreur et
 * cesse de sonder. Ce sondage est le seul nouvel essai d'une requête déjà chargée : `queryClient` n'y ajoute pas de rejeu.
 */
export function dbBusyRefetchInterval(lastError: unknown, hasData = false): number | false {
  const family = classifyApiError(lastError)
  if (family === 'db_busy') return DB_BUSY_RETRY_MS
  if (family !== 'transient' || !hasData) return false
  const status = (lastError as { status?: unknown }).status
  if (typeof status !== 'number') return DB_BUSY_RETRY_MS
  return GATEWAY_STATUSES_NOT_RETRIED.has(status) ? false : SERVER_ERROR_RETRY_MS
}

/**
 * `refetchInterval` d'une requête qui a son propre rythme (analyse en cours, première synchro) :
 * 5 s tant que sa dernière erreur appelle un nouvel essai (`dbBusyRefetchInterval`), sinon son
 * rythme. Une requête qui pose son `refetchInterval` remplace celui du `queryClient` : sans cette
 * composition, elle ne réessaierait pas sur erreur passagère.
 */
export function withDbBusyRefetch<TData>(
  own: (data: TData | undefined) => number | false,
): (query: { state: { error: unknown; data: TData | undefined } }) => number | false {
  return (query) => dbBusyRefetchInterval(query.state.error, query.state.data !== undefined) || own(query.state.data)
}
