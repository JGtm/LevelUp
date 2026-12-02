/**
 * piedDePageAffiche — la coquille pose-t-elle le pied de page global sous la route courante ?
 *
 * Une route le refuse par sa donnée statique `piedDePage: false` (cf. `StaticDataRouteOption`,
 * `app/router/index.ts`) : c'est le cas des vues « cockpit » qui tiennent dans l'écran (onglet
 * Tactique), où le pied de page obligerait à défiler sous une vue faite pour ne pas défiler. Une
 * seule route de la chaîne suffit à le retirer.
 */
export function piedDePageAffiche(matches: ReadonlyArray<{ staticData?: { piedDePage?: boolean } }>): boolean {
  return !matches.some((m) => m.staticData?.piedDePage === false)
}

/**
 * Gabarit de largeur d'une page, déclaré par la donnée statique `gabarit` de sa route
 * (`StaticDataRouteOption`, `app/router/index.ts`) et posé par la coquille sur la boîte de contenu
 * (`data-gabarit`, plafonds dans `styles/globals.css`) :
 * - `lecture` : texte et formulaires, contenu de 1 040 px au plus ;
 * - `tableau` : tableau de bord, contenu de 1 920 px au plus (défaut) ;
 * - `pleine` : sans plafond (Rejeu, Tactique).
 */
export type Gabarit = 'lecture' | 'tableau' | 'pleine'

/** Gabarit d'une route qui n'en déclare aucun. */
const GABARIT_PAR_DEFAUT: Gabarit = 'tableau'

/**
 * gabaritDeLaRoute — gabarit de largeur de la page affichée : la route la plus profonde de la chaîne
 * qui en déclare un l'emporte, sans déclaration nulle part c'est `GABARIT_PAR_DEFAUT`.
 */
export function gabaritDeLaRoute(matches: ReadonlyArray<{ staticData?: { gabarit?: Gabarit } }>): Gabarit {
  for (let i = matches.length - 1; i >= 0; i--) {
    const gabarit = matches[i]?.staticData?.gabarit
    if (gabarit !== undefined) return gabarit
  }
  return GABARIT_PAR_DEFAUT
}
