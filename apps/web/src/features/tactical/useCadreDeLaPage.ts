/**
 * useCadreDeLaPage — L'ÉTAT DU PLEIN CADRE de la page Tactique : le plan occupe-t-il toute la page, et la colonne d'analyse
 * (zone, rejeux, bilan, séquence) est-elle ouverte à côté de lui ?
 *
 * L'état vit AU-DESSUS de la vue (la page le tient) : la vue est recréée à chaque changement de carte (`key`), et sortir du plein cadre
 * parce qu'on change de carte serait une surprise. La colonne est REPLIÉE à l'entrée : le plan prend d'abord toute la place.
 * Rien n'est mémorisé : un plein cadre est une manière de regarder, pas un endroit.
 */
import { useCallback, useMemo, useState } from 'react'

export interface CadreDeLaPage {
  plein: boolean
  colonneOuverte: boolean
  entrer: () => void
  quitter: () => void
  basculerColonne: () => void
}

export function useCadreDeLaPage(): CadreDeLaPage {
  const [etat, setEtat] = useState({ plein: false, colonneOuverte: false })
  const entrer = useCallback(() => setEtat({ plein: true, colonneOuverte: false }), [])
  const quitter = useCallback(() => setEtat({ plein: false, colonneOuverte: false }), [])
  const basculerColonne = useCallback(() => setEtat((e) => ({ ...e, colonneOuverte: !e.colonneOuverte })), [])
  return useMemo(() => ({ ...etat, entrer, quitter, basculerColonne }), [etat, entrer, quitter, basculerColonne])
}
