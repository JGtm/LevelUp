/**
 * test/reglages — LES RÉGLAGES D'ORIGINE du plan pour les tests des cartes de l'onglet Tactique : la lecture « Morts », « Moi »,
 * aucun filtre de réapparition, tous les calques allumés, aucune composition. Un test qui en change un le dit : `{ ...REGLAGES, ... }`.
 * Rien ici n'asserte.
 */
import type { ReglagesDuPlan } from '../TacticalPlanCard'

export const REGLAGES: ReglagesDuPlan = {
  question: 'morts',
  onQuestionChange: () => {},
  qui: 'moi',
  onQuiChange: () => {},
  escouadeDisponible: false,
  spawn: '',
  onSpawnChange: () => {},
  vies: 'depart',
  onViesChange: () => {},
  grappes: [],
  zonesVisibles: true,
  onZonesVisiblesChange: () => {},
  chaleurVisible: true,
  tueursVisibles: true,
  coequipiersVisibles: true,
  onCalqueChange: () => {},
  onReset: () => {},
}
