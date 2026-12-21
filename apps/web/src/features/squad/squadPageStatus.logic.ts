/**
 * squadPageStatus — ce que la page Escouade dit de l'état de sa lecture : rien, base occupée
 * (message « Données en cours de mise à jour » et nouvel essai toutes les 5 s) ou panne (une
 * phrase en tête). La base occupée prime : tant qu'elle dure, le reste peut n'être qu'un effet
 * de la même lecture manquée.
 */
import { DB_BUSY_RETRY_MS } from '@/lib/api/dbBusy'
import type { DataIssue } from '@/lib/api/types'
import { classifyDataIssues } from './squadDataIssues'

export type SquadPageStatus = 'none' | 'busy' | 'failure'

export function squadPageStatus(issues: DataIssue[] | null | undefined): SquadPageStatus {
  const { busy, failure } = classifyDataIssues(issues)
  if (busy) return 'busy'
  return failure ? 'failure' : 'none'
}

/** Période du nouvel essai de la requête de la page : 5 s tant que `db_busy` est présent, sinon aucun. */
export function squadRetryInterval(issues: DataIssue[] | null | undefined): number | false {
  return squadPageStatus(issues) === 'busy' ? DB_BUSY_RETRY_MS : false
}
