/**
 * AscensionLayout — layout parent des onglets de la section Ascension.
 *
 *   /ascension               → onglet « Profil » (index) : comment le joueur joue
 *   /ascension/progresser    → onglet « Progresser » : sur quoi il travaille
 *   /ascension/parcours      → onglet « Parcours » : ce qu'il a accompli
 *   /ascension/tactique      → onglet « Tactique »
 *
 * L'en-tête (titre, chapeau), le bandeau d'astuces (`AscensionTipsBanner`, au-dessus de la barre
 * d'onglets) et la barre d'onglets sont posés au-dessus par `SectionHeader` (layout joueur), comme
 * pour toutes les sections : les onglets viennent de `L1_SECTIONS`. Ce layout ne rend que le
 * contenu de l'onglet (<Outlet />).
 *
 * L'onglet « Tactique » est derrière la capacité `replay` (déclarée sur son onglet de `L1_SECTIONS`) :
 * un titre sans décodage de film ne produit aucune position mesurée, donc aucune lecture de
 * placement ; l'onglet n'apparaît pas plutôt que de mener à une page morte. C'est la PREMIÈRE des deux
 * portes ; la seconde est sur la route elle-même (cf. `features/tactical/TacticalTab`), parce
 * qu'une URL peut être ouverte directement sans passer par la barre.
 */
import { Outlet } from '@tanstack/react-router'

export function AscensionLayout() {
  return (
    <main className="space-y-6 p-6">
      <Outlet />
    </main>
  )
}
