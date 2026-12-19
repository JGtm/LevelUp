/**
 * cotesMenuCamera.ts — LES COTES DU MENU DE LA CAMÉRA (`ui/ReplayCameraMenu.tsx`), en pixels : son panneau à une
 * liste (« Suivre ») et son rappel. Le composant lit ce tableau et n'écrit aucun nombre ; le bouton qui l'ouvre a le format des commandes de
 * la barre (`ui/compactButton`).
 *
 * Elles s'appliquent en `style` : une classe Tailwind arbitraire ne naît que si elle est écrite en clair.
 */
export interface CotesMenuCamera {
  /** Écart entre le haut de la barre et le bas du panneau, qui s'ouvre vers le haut. */
  panneauEcartPx: number
  /** Largeur de la liste « Suivre ». */
  listeLargeurPx: number
  /** Hauteur maximale du panneau : au-delà, il défile (deux camps de dix joueurs). */
  panneauHauteurMaxPx: number
  /** Hauteur d'une entrée de liste. */
  entreeHauteurPx: number
  /** Le rappel sous la liste : écart au-dessus de son filet, marge intérieure, corps du texte et interligne. */
  noteEcartPx: number
  notePadding: string
  noteTaillePx: number
  noteInterligne: number
}

export const COTES_MENU_CAMERA: CotesMenuCamera = Object.freeze({
  panneauEcartPx: 6,
  listeLargeurPx: 206,
  panneauHauteurMaxPx: 320,
  entreeHauteurPx: 28,
  noteEcartPx: 2,
  notePadding: '6px 8px 4px',
  noteTaillePx: 11,
  noteInterligne: 1.3,
})
