/**
 * pickerFocus.ts — LE FOCUS DU SÉLECTEUR DE JOUEURS APRÈS UN CHOIX. La fenêtre du Cinéma se remonte à chaque changement de
 * joueur (elle se ré-ancre sur la fiche du nouveau joueur) : le bouton qu'on vient d'utiliser est un nœud neuf, et le focus
 * clavier serait perdu. Le bouton porte un repère (`data-fiche-selecteur`) ; une fois la fiche changée, le focus lui est rendu.
 */

/** Repère du bouton qui garde le focus après le choix : le nom, ou l'une des deux flèches. */
export type FocusTarget = 'name' | 'previous' | 'next'

export const FOCUS_ATTR = 'data-fiche-selecteur'

/** Rend le focus au bouton utilisé une fois la fiche changée (la fenêtre du Cinéma se remonte : le bouton est un nœud neuf). */
export function focusSelecteurSoon(target: FocusTarget): void {
  requestAnimationFrame(() => {
    document.querySelector<HTMLElement>(`[${FOCUS_ATTR}="${target}"]`)?.focus({ preventScroll: true })
  })
}
