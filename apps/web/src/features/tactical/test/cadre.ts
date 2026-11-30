/**
 * test/cadre — LE CADRE D'UNE PAGE HORS PLEIN CADRE, pour les tests des cartes et des vues de l'onglet Tactique : la page ordinaire,
 * colonne d'analyse à sa place. Un test du plein cadre monte la vraie page (`useCadreDeLaPage`). Rien ici n'asserte.
 */
import type { MenuDesCartes } from '../TacticalMenuDesCartes'
import type { CadreDeLaPage } from '../useCadreDeLaPage'

export const CADRE_STANDARD: CadreDeLaPage = {
  plein: false,
  colonneOuverte: false,
  entrer: () => {},
  quitter: () => {},
  basculerColonne: () => {},
}

/** Aucune carte jouée à proposer : le nom de la carte reste un simple titre. */
export const MENU_CARTES_VIDE: MenuDesCartes = { cartes: [], carteActive: 'streets', onSelect: () => {} }
