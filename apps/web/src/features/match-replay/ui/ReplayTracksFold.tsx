/**
 * ReplayTracksFold — LA ZONE REPLIABLE DES PISTES de la frise : une grille dont la rangée passe de `1fr` à `0fr`
 * (hauteur du contenu, puis zéro), donc une transition de hauteur sans mesure ni nombre écrit. Le conteneur reste dans
 * l'arbre, replié il pèse zéro ; son contenu n'existe qu'ouvert ou le temps du repli (`useFoldPresence`).
 *
 * Il porte `FOLD_ATTR` et `FOLD_OPEN_ATTR` : la mesure de la place du terrain le lit (cf. `useFoldPresence`). Replié, il est
 * retiré de l'arbre d'accessibilité et du clavier (`inert`) pendant la transition.
 */
import type { ReactNode } from 'react'

import { FOLD_ATTR, FOLD_MS, FOLD_OPEN_ATTR, useFoldPresence } from '../hooks/useFoldPresence'
import { useReducedMotion } from '../hooks/useReducedMotion'

export function ReplayTracksFold({ open, children }: { open: boolean; children: ReactNode }) {
  const animated = !useReducedMotion()
  const { mounted, rowsOpen } = useFoldPresence(open, animated)
  return (
    <div
      {...{ [FOLD_ATTR]: '', [FOLD_OPEN_ATTR]: open ? 'true' : 'false' }}
      className="grid"
      style={{
        gridTemplateRows: rowsOpen ? '1fr' : '0fr',
        transition: animated ? `grid-template-rows ${FOLD_MS}ms ease` : undefined,
      }}
      inert={!open}
    >
      <div className="min-h-0 overflow-hidden">{mounted ? children : null}</div>
    </div>
  )
}
