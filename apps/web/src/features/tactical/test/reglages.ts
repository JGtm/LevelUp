/**
 * test/reglages — LES RÉGLAGES D'ORIGINE du plan pour les tests des cartes de l'onglet Tactique : la lecture « Morts », « Moi »,
 * aucun filtre de réapparition, tous les calques allumés, aucune composition, panneau fermé, « Tout » comme coupe. Un test qui en change un
 * le dit : `{ ...REGLAGES, ... }`. `AvecReglages` (fichier voisin) tient l'état que la VUE tient en vrai (le panneau ouvert, la coupe). Rien ici n'asserte.
 */
import type { ReglagesDuPlan } from '../TacticalPlanCard'

export const REGLAGES: ReglagesDuPlan = {
  question: 'morts',
  onQuestionChange: () => {},
  qui: 'moi',
  onQuiChange: () => {},
  escouadeDisponible: false,
  escouadeEnAttente: false,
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
  panneauOuvert: false,
  onPanneauOuvert: () => {},
  coupe: null,
  onCoupe: () => {},
  memoireDuCadrage: { current: null },
  onReset: () => {},
}
