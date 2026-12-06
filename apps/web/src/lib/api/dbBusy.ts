/**
 * Base occupée : le serveur répond 503 avec le code `db_busy` (et `Retry-After: 5`) quand une
 * lecture n'a pas pu passer parce qu'une écriture longue tient la base (synchronisation,
 * recalcul des notes au démarrage). Le cas est transitoire : une page qui le reçoit dit que les
 * données se mettent à jour et réessaie seule, au lieu d'afficher une erreur.
 *
 * Un seul prédicat côté web, comme côté serveur (`dbfault`) : 503 ET un code de base occupée. Un
 * autre 503 (route sous capacité absente, service non câblé) n'est pas une base occupée.
 *
 * L'accueil sert ses propres codes pour la même situation (`home_page_db_busy`, bascule d'une
 * synchronisation ; `home_page_db_recovering`, connexion en cours de récupération) : ils comptent
 * comme `db_busy`, sans changer le contrat de l'API.
 */
import { apiErrorCode } from './client'

/** Période du nouvel essai tant que la dernière erreur est une base occupée (= `Retry-After`). */
export const DB_BUSY_RETRY_MS = 5_000

/** Codes machine servis par le serveur pour une base occupée (503 seulement). */
const DB_BUSY_CODES: ReadonlySet<string> = new Set(['db_busy', 'home_page_db_busy', 'home_page_db_recovering'])

/** L'erreur d'une requête est-elle une base occupée (503 et un des codes ci-dessus) ? */
export function isDbBusyError(err: unknown): boolean {
  if (err == null || typeof err !== 'object') return false
  const status = (err as { status?: unknown }).status
  const code = apiErrorCode(err)
  return status === 503 && code != null && DB_BUSY_CODES.has(code)
}

/**
 * `refetchInterval` d'une requête selon sa dernière erreur : 5 s tant qu'elle est `db_busy`,
 * sinon aucun rechargement. La requête qui réussit efface son erreur et cesse de sonder.
 */
export function dbBusyRefetchInterval(lastError: unknown): number | false {
  return isDbBusyError(lastError) ? DB_BUSY_RETRY_MS : false
}

/**
 * `refetchInterval` d'une requête qui a son propre rythme (analyse en cours, première synchro) :
 * 5 s tant que sa dernière erreur est une base occupée, sinon son rythme. Une requête qui pose son
 * `refetchInterval` remplace celui du `queryClient` : sans cette composition, elle ne réessaierait
 * pas sur base occupée.
 */
export function withDbBusyRefetch<TData>(
  own: (data: TData | undefined) => number | false,
): (query: { state: { error: unknown; data: TData | undefined } }) => number | false {
  return (query) => (isDbBusyError(query.state.error) ? DB_BUSY_RETRY_MS : own(query.state.data))
}
