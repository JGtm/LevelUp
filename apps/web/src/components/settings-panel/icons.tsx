/**
 * icons — LES DEUX PICTOGRAMMES d'un panneau de réglages : les curseurs du bouton qui l'ouvre et la croix qui le ferme. Des SVG en
 * ligne, comme les autres icônes du dépôt (aucune bibliothèque d'icônes) : décoratifs, le libellé vit sur le bouton.
 */

/** SlidersIcon — l'icône « curseurs de réglage » (trois glissières à taquets). */
export function SlidersIcon() {
  return (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" className="h-4 w-4" aria-hidden="true">
      <g stroke="currentColor" strokeWidth="1.5" strokeLinecap="round">
        <line x1="2" y1="3.5" x2="14" y2="3.5" />
        <line x1="2" y1="8" x2="14" y2="8" />
        <line x1="2" y1="12.5" x2="14" y2="12.5" />
      </g>
      <g fill="currentColor">
        <circle cx="10.5" cy="3.5" r="2" />
        <circle cx="5.5" cy="8" r="2" />
        <circle cx="9" cy="12.5" r="2" />
      </g>
    </svg>
  )
}

/** CloseIcon — la croix de fermeture du panneau. */
export function CloseIcon() {
  return (
    <svg
      viewBox="0 0 16 16"
      width={13}
      height={13}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M3.5 3.5l9 9M12.5 3.5l-9 9" />
    </svg>
  )
}
