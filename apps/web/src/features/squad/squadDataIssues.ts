/**
 * squadDataIssues — lecture des dégradations de chargement remontées par l'API Escouade
 * (`data_issues`). Le serveur n'envoie que des codes stables ; la page n'en tire que trois
 * sorties, jamais un texte par code :
 *  - `busy` : une lecture secondaire a expiré parce que la base est occupée (`db_busy`) ;
 *  - `failure` : toute autre dégradation, hors codes des coéquipiers sans note ;
 *  - les coéquipiers sans note : `untracked` (pas de profil) et `syncing` (première
 *    synchronisation en cours), qui ont leur ligne discrète (`SquadUntrackedNotice`).
 */
import type { DataIssue } from '@/lib/api/types'

/** Base occupée : une lecture secondaire a expiré, la réponse reste servie. */
const DB_BUSY = 'db_busy'
/** Coéquipier sélectionné sans profil : un état à expliquer, pas un chargement en échec. */
const NOT_TRACKED = 'teammate_not_tracked'
/** Coéquipier avec profil dont la première synchronisation n'a pas encore créé la base. */
const NOT_SYNCED = 'teammate_not_synced'

export interface SquadDataIssues {
  busy: boolean
  failure: boolean
  /** Gamertags sans profil, dans l'ordre du serveur, sans doublon. */
  untracked: string[]
  /** Gamertags dont la première synchronisation tourne, dans l'ordre du serveur, sans doublon. */
  syncing: string[]
}

function addName(names: string[], issue: DataIssue): void {
  if (issue.detail && !names.includes(issue.detail)) names.push(issue.detail)
}

export function classifyDataIssues(issues: DataIssue[] | null | undefined): SquadDataIssues {
  const out: SquadDataIssues = { busy: false, failure: false, untracked: [], syncing: [] }
  for (const issue of issues ?? []) {
    if (issue.code === DB_BUSY) out.busy = true
    else if (issue.code === NOT_TRACKED) addName(out.untracked, issue)
    else if (issue.code === NOT_SYNCED) addName(out.syncing, issue)
    else out.failure = true
  }
  return out
}
