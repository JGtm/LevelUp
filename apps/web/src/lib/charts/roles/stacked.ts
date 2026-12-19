/**
 * stacked.ts — LES BARRES DE PARTS DE RÔLES (Séries temporelles par période, Escouade par membre).
 *
 * Une ligne = une catégorie (une période, un membre) avec ses trois cumuls servis. La barre est
 * normalisée : les trois parts, en pourcentages entiers, somment à 100 (`rolePercents`). Une
 * catégorie sans mesure (aucun match avec film) n'a pas de barre : elle est absente, jamais une
 * barre de zéros.
 */
import { roleDurationsFromServed, type ServedRoleTime } from './fromServer'
import { ROLE_KEYS, roleShares, rolePercents, type RoleLabels } from './model'

export interface RoleBarRow {
  /** Étiquette de la catégorie : libellé de période ou gamertag. */
  category: string
  served: ServedRoleTime | null | undefined
}

/** Un point de barre empilée : composantes nommées par le libellé du rôle, en pourcentage. */
export interface RoleStackedPoint {
  category: string
  components: Record<string, number>
}

/** Les barres des catégories mesurées, dans l'ordre reçu. */
export function roleStackedPoints(rows: readonly RoleBarRow[], labels: RoleLabels): RoleStackedPoint[] {
  const out: RoleStackedPoint[] = []
  for (const row of rows) {
    const shares = roleShares(roleDurationsFromServed(row.served))
    if (!shares) continue
    const percents = rolePercents(shares)
    out.push({
      category: row.category,
      components: Object.fromEntries(ROLE_KEYS.map((k) => [labels[k], percents[k]])),
    })
  }
  return out
}
