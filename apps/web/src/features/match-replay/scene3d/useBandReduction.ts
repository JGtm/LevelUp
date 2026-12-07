/**
 * useBandReduction — LA RÉDUCTION DU BANDEAU DE GÉNÉRATION en pastille. Seul le bandeau de génération se réduit ; la
 * réduction n'est pas mémorisée : dès que la vue n'est plus une génération (échec, file, absence, scène), ou dès que
 * le match change, le bandeau est déployé au prochain affichage. Une génération qui s'achève pendant la réduction garde un instant la
 * pastille « prêt » (`ready`), posée par-dessus la scène déjà ouverte.
 */
import { useEffect, useState } from 'react'

import type { StageView } from './scene3dStageLogic'

/** Durée de la pastille « prêt » avant qu'elle disparaisse. */
export const READY_PILL_MS = 1300

export interface BandReduction {
  /** Le bandeau est rangé en pastille. */
  reduced: boolean
  /** La génération vient de s'achever pendant la réduction. */
  ready: boolean
  reduce: () => void
  expand: () => void
}

/** isReducible : seule la génération (préparation des données comprise) se réduit. */
export function isReducible(view: StageView): boolean {
  return view.kind === 'band' && view.band.kind === 'building'
}

export function useBandReduction(view: StageView, matchId: string | undefined): BandReduction {
  const reducible = isReducible(view)
  const [reduced, setReduced] = useState(false)
  const [ready, setReady] = useState(false)
  const [reducedFor, setReducedFor] = useState(matchId)
  // La réduction ne passe jamais d'un match à l'autre, même quand les deux sont en génération.
  if (reducedFor !== matchId) {
    setReducedFor(matchId)
    if (reduced) setReduced(false)
  }
  if (!reducible && reduced) {
    setReduced(false)
    if (view.kind === 'scene') setReady(true)
  }
  useEffect(() => {
    if (!ready) return undefined
    const timer = setTimeout(() => setReady(false), READY_PILL_MS)
    return () => clearTimeout(timer)
  }, [ready])
  return { reduced: reduced && reducible, ready, reduce: () => setReduced(true), expand: () => setReduced(false) }
}
