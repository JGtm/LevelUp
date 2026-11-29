/**
 * ficheIcons — LES PICTOGRAMMES DE LA FICHE DU JOUEUR : « Seul », « Lire de son côté », les deux flèches du sélecteur et le
 * chevron du nom. Dessinés sur une grille de 16, au trait de la couleur du texte qui les porte (`currentColor`) : aucune
 * couleur écrite ici. Décoratifs (`aria-hidden`) : le nom accessible est celui du bouton.
 */
import type { ReactNode } from 'react'

function Icon({ px, children }: { px: number; children: ReactNode }) {
  return (
    <svg viewBox="0 0 16 16" width={px} height={px} fill="none" stroke="currentColor" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false" className="shrink-0">
      {children}
    </svg>
  )
}

/** Un buste : « Seul ». */
export function SoloIcon({ px }: { px: number }) {
  return (
    <Icon px={px}>
      <g strokeWidth="1.5">
        <circle cx="8" cy="5.3" r="2.4" />
        <path d="M3.4 13.5c.5-2.7 2.3-4.1 4.6-4.1s4.1 1.4 4.6 4.1" />
      </g>
    </Icon>
  )
}

/** Des équerres autour d'un point : « Lire de son côté » (ce qu'on regarde, sans bouger la caméra). */
export function SideIcon({ px }: { px: number }) {
  return (
    <Icon px={px}>
      <g strokeWidth="1.5">
        <path d="M2 5V2.5h2.5M11.5 2.5H14V5M14 11v2.5h-2.5M4.5 13.5H2V11" />
        <circle cx="8" cy="8" r="2.2" />
      </g>
    </Icon>
  )
}

export function PreviousIcon({ px }: { px: number }) {
  return (
    <Icon px={px}>
      <path d="M10 3L5 8l5 5" strokeWidth="1.7" />
    </Icon>
  )
}

export function NextIcon({ px }: { px: number }) {
  return (
    <Icon px={px}>
      <path d="M6 3l5 5-5 5" strokeWidth="1.7" />
    </Icon>
  )
}

export function ChevronDownIcon({ px }: { px: number }) {
  return (
    <Icon px={px}>
      <path d="M3.5 6l4.5 4.5L12.5 6" strokeWidth="1.6" />
    </Icon>
  )
}
