/**
 * test/AvecReglages — l'état que la VUE tient en vrai (le panneau des réglages ouvert, la coupe par étage), pour les tests qui ouvrent le
 * panneau ou choisissent un étage sur une carte seule. Rien ici n'asserte.
 */
import { useState, type ReactNode } from 'react'

import type { ReglagesDuPlan } from '../TacticalPlanCard'
import { REGLAGES } from './reglages'

/** Les réglages de `base`, avec le panneau ouvert et la coupe tenus comme la vue les tient. */
export function AvecReglages({ base = REGLAGES, children }: { base?: ReglagesDuPlan; children: (reglages: ReglagesDuPlan) => ReactNode }) {
  const [panneauOuvert, setPanneauOuvert] = useState(false)
  const [coupe, setCoupe] = useState<number | null>(null)
  return <>{children({ ...base, panneauOuvert, onPanneauOuvert: setPanneauOuvert, coupe, onCoupe: setCoupe })}</>
}
