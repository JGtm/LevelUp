/**
 * useDbBusy — « la base est occupée » tenu d'un bout à l'autre des nouvelles tentatives.
 *
 * Pourquoi un état à part : sur une requête SANS donnée, chaque nouveau fetch remet `error` à
 * `null` et le statut à `pending` (TanStack Query, `fetchState`). Une page qui ne lit que
 * `isError && isDbBusyError(error)` montre le message une fraction du cycle, puis une page vide
 * ou « Chargement… » pendant l'essai suivant (jusqu'à 10 s), puis le message : elle clignote.
 *
 * L'état est vrai depuis le premier 503 `db_busy` (dernière erreur, ou échec de la tentative en
 * cours) jusqu'au premier succès de la requête ou jusqu'à une erreur d'une autre nature. Les
 * pages le testent AVANT leur branche de chargement.
 *
 * Changement de requête (autre joueur, autre match) : une requête neuve n'a jamais d'erreur
 * enregistrée (`errorUpdatedAt` à 0), l'état retombe alors à faux sans attendre.
 */
import { useState } from 'react'
import { isDbBusyError } from './dbBusy'

/** Ce que le hook lit du résultat d'un `useQuery` (le résultat entier s'y passe tel quel). */
export interface DbBusyProbe {
  status: 'pending' | 'error' | 'success'
  error: unknown
  failureReason: unknown
  errorUpdatedAt: number
}

/** Transition pure : l'état suivant, connu l'état tenu et le résultat courant de la requête. */
export function nextDbBusy(held: boolean, q: DbBusyProbe): boolean {
  if (q.status === 'success') return false
  if (q.status === 'error') return isDbBusyError(q.error)
  // En cours, sans donnée. L'échec de la tentative en cours fait foi s'il existe ; sinon l'erreur
  // du fetch précédent a été effacée : l'état tenu reste, tant que cette requête a déjà échoué.
  if (q.failureReason != null) return isDbBusyError(q.failureReason)
  return held && q.errorUpdatedAt > 0
}

export function useDbBusy(q: DbBusyProbe): boolean {
  const [held, setHeld] = useState(false)
  const next = nextDbBusy(held, q)
  if (next !== held) setHeld(next)
  return next
}

/** Ce que la page fait d'une base occupée : rien, laisser la place au message, ou garder ses données. */
export type DbBusyView = 'none' | 'blocking' | 'banner'

/**
 * Une page SANS donnée cède la place au message (`blocking`). Une page qui a déjà ses données les
 * garde et affiche le message en bandeau (`banner`) : un rechargement raté ne vide pas l'écran.
 */
export function dbBusyView(busy: boolean, hasData: boolean): DbBusyView {
  if (!busy) return 'none'
  return hasData ? 'banner' : 'blocking'
}

/** `useDbBusy` + la décision d'affichage. Les pages testent `blocking` avant leur branche de chargement. */
export function useDbBusyView(q: DbBusyProbe & { data: unknown }): DbBusyView {
  return dbBusyView(useDbBusy(q), q.data !== undefined)
}
