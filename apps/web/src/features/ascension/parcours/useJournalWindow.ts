/**
 * Fenêtre du journal du parcours : le genre filtré et le nombre de lignes demandées au serveur.
 *
 * Le filtre suit l'adresse : une cible qui arrive (ou change) sur un journal déjà filtré lui impose son genre,
 * ou tous les genres quand elle désigne une ligne précise, et ramène la fenêtre à sa taille de départ. Hors
 * changement de cible, le filtre reste celui que le joueur a choisi.
 */
import { useState } from 'react'
import { filterForTarget, initialFilter, type JournalFilter, type TargetEvent } from './parcours_logic'

/** Lignes servies par défaut, puis ajoutées à chaque « Afficher plus ». */
export const JOURNAL_PAGE = 50
/** Plafond du serveur ; aussi la fenêtre quand l'adresse désigne une ligne précise. */
export const JOURNAL_LIMIT_MAX = 200

export interface JournalWindow {
  filter: JournalFilter
  setFilter: (filter: JournalFilter) => void
  /** Lignes demandées au serveur pour le filtre courant. */
  limit: number
  hasMore: (received: number) => boolean
  more: () => void
}

export function useJournalWindow(target: TargetEvent | null): JournalWindow {
  const targetKey = target ? `${target.kind}:${target.id ?? ''}` : ''
  const [seenTarget, setSeenTarget] = useState(targetKey)
  const [filter, setFilterState] = useState<JournalFilter>(() => initialFilter(target))
  const [pages, setPages] = useState(1)

  // Une cible nouvelle impose son genre et ramène la fenêtre à sa taille de départ (ajustement pendant le rendu).
  if (seenTarget !== targetKey) {
    setSeenTarget(targetKey)
    const forced = filterForTarget(target)
    if (forced) {
      setFilterState(forced)
      setPages(1)
    }
  }

  const limit = target?.id != null ? JOURNAL_LIMIT_MAX : Math.min(JOURNAL_LIMIT_MAX, pages * JOURNAL_PAGE)
  return {
    filter,
    setFilter: (next) => {
      setFilterState(next)
      setPages(1)
    },
    limit,
    hasMore: (received) => limit < JOURNAL_LIMIT_MAX && received >= limit,
    more: () => setPages((p) => p + 1),
  }
}
