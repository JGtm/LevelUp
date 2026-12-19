/**
 * settingRowStyle — CE QUE PARTAGENT TOUTES LES LIGNES D'UN PANNEAU DE RÉGLAGES : le retrait d'un réglage enfant et
 * l'allure d'une ligne grisée. Une seule définition : la règle des réglages enfants (même retrait, même bord droit, même
 * hauteur de ligne) ne se recopie dans aucune forme de ligne ni dans aucun panneau (rejeu, plan de la Tactique).
 */

/** LE RETRAIT D'UN RÉGLAGE ENFANT : une seule valeur, pour toutes les lignes et toutes les formes. */
export const CHILD_CLASS = 'ml-4'

/** Une ligne grisée reste atteignable au clavier : son focus dit pourquoi. */
export const DISABLED_ROW =
  'cursor-not-allowed opacity-50 hover:bg-transparent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

/** Les attributs d'une ligne grisée : atteignable au clavier, annoncée désactivée. */
export function inertProps(active: boolean) {
  return active ? {} : ({ tabIndex: 0, 'aria-disabled': true } as const)
}
