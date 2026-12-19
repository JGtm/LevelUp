/**
 * replayCardPress — LA FICHE D'UN JOUEUR EST UN BOUTON : ce que la page lui donne pour qu'un clic ouvre la fiche détaillée
 * du joueur, et les attributs que ce bouton porte. Écrit une seule fois pour `ReplayPlayerCard`, dans ses trois formes.
 * L'habit de la fiche ouverte et l'anneau de focus sont dans la feuille de la fiche (`rc--sel`, `.rc:focus-visible`).
 */
import type { KeyboardEvent } from 'react'

import { PRESS_GUARDS } from './replayPressGuards'

/**
 * LA FICHE EN BOUTON (panneau de joueur) : ce que la page donne à une fiche pour qu'un clic
 * ouvre le panneau du joueur. `selected` = son panneau est ouvert (`aria-pressed`), `label` = son
 * nom accessible. SANS `press`, la fiche reste une boîte inerte, nœud pour nœud : les attributs
 * de bouton ne s'ajoutent que quand la page le demande.
 */
export interface TilePress {
  label: string
  selected: boolean
  onActivate: () => void
}

/**
 * LES ATTRIBUTS D'UNE FICHE-BOUTON : un `div` `role="button"` plutôt qu'un `<button>` — la fiche
 * contient des boîtes (barres, cellules, boutons d'action), qu'un bouton HTML n'admet pas. Entrée et Espace
 * activent ; la souris ne prend pas le focus et Espace ne remonte pas au raccourci de lecture
 * (`PRESS_GUARDS`).
 */
export function pressProps(press: TilePress) {
  return {
    role: 'button' as const,
    // Repère de la fiche : le panneau de joueur lui rend le focus à sa fermeture.
    'data-replay-player-card': '',
    tabIndex: 0,
    'aria-pressed': press.selected,
    'aria-label': press.label,
    onClick: press.onActivate,
    onMouseDown: PRESS_GUARDS.onMouseDown,
    onKeyDown: (e: KeyboardEvent<HTMLDivElement>) => {
      PRESS_GUARDS.onKeyDown(e)
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault()
        press.onActivate()
      }
    },
  }
}
