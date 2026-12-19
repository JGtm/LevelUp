/**
 * Silhouettes de joueurs de l'interface : une pour « Solo », trois pour « Escouade ». Décoratives
 * (`aria-hidden` : le nom accessible est porté par l'élément qui les contient), couleur `currentColor`, aucune
 * valeur de couleur écrite ici. Dessinées sur une grille de 16, pleines.
 */
import type { SVGProps } from 'react'

export type PeopleIconProps = Omit<SVGProps<SVGSVGElement>, 'children'>

function PeopleSvg({ children, ...props }: PeopleIconProps & { children: React.ReactNode }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 16 16"
      width="14"
      height="14"
      fill="currentColor"
      aria-hidden="true"
      focusable="false"
      {...props}
    >
      {children}
    </svg>
  )
}

/** Une silhouette : un joueur seul. */
export function SoloSilhouetteIcon(props: PeopleIconProps) {
  return (
    <PeopleSvg {...props}>
      <circle cx="8" cy="5" r="3" />
      <path d="M2.5 14c0-3 2.5-5 5.5-5s5.5 2 5.5 5z" />
    </PeopleSvg>
  )
}

/** Trois silhouettes : une escouade. */
export function SquadSilhouetteIcon(props: PeopleIconProps) {
  return (
    <PeopleSvg {...props}>
      <circle cx="8" cy="4.5" r="2.4" />
      <circle cx="3.4" cy="6" r="2" />
      <circle cx="12.6" cy="6" r="2" />
      <path d="M4 14c0-2.6 1.8-4.4 4-4.4s4 1.8 4 4.4z" />
      <path d="M0 14c0-2.2 1.4-3.6 3.4-3.6 1 0 1.8.3 2.4.9C4.5 12.3 4 13.1 4 14z" />
      <path d="M16 14c0-2.2-1.4-3.6-3.4-3.6-1 0-1.8.3-2.4.9 1.3 1 1.8 1.8 1.8 2.7z" />
    </PeopleSvg>
  )
}
