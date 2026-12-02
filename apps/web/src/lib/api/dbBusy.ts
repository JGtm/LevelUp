/**
 * Base occupée : le serveur répond 503 avec le code `db_busy` (et `Retry-After: 5`) quand une
 * lecture n'a pas pu passer parce qu'une écriture longue tient la base (synchronisation,
 * recalcul des notes au démarrage). Le cas est transitoire : une page qui le reçoit dit que les
 * données se mettent à jour et réessaie seule, au lieu d'afficher une erreur.
 *
 * Un seul prédicat côté web, comme côté serveur (`dbfault`) : 503 ET code `db_busy`. Un autre 503
 * (route sous capacité absente, service non câblé) n'est pas une base occupée.
 */
import { apiErrorCode } from './client'

/** Période du nouvel essai tant que la dernière erreur est une base occupée (= `Retry-After`). */
export const DB_BUSY_RETRY_MS = 5_000

/** Code machine servi par le serveur pour une base occupée. */
const DB_BUSY_CODE = 'db_busy'

/** L'erreur d'une requête est-elle une base occupée (503 `db_busy`) ? */
export function isDbBusyError(err: unknown): boolean {
  if (err == null || typeof err !== 'object') return false
  const status = (err as { status?: unknown }).status
  return status === 503 && apiErrorCode(err) === DB_BUSY_CODE
}

/**
 * `refetchInterval` d'une requête selon sa dernière erreur : 5 s tant qu'elle est `db_busy`,
 * sinon aucun rechargement. La requête qui réussit efface son erreur et cesse de sonder.
 */
export function dbBusyRefetchInterval(lastError: unknown): number | false {
  return isDbBusyError(lastError) ? DB_BUSY_RETRY_MS : false
}
