/**
 * Présence du bloc « Précision » : le prédicat que lisent à la fois le rendu d'une page et la pose du titre ou de la
 * rangée qui le coiffe (un titre ne se pose jamais au-dessus de rien).
 */
import type { PrecisionBlock } from '@/lib/api/types'

/**
 * Le bloc a de quoi s'afficher : au moins un tir (« Toutes armes » du compteur du jeu) ou une arme. Le serveur
 * l'omet pour un titre sans précision par arme ; un film incomplet ou non lu garde le bloc.
 */
export function hasPrecisionBlock(block: PrecisionBlock | null | undefined): block is PrecisionBlock {
  return block != null && (block.total.shots > 0 || (block.weapons?.length ?? 0) > 0)
}
