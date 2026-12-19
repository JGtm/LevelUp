/**
 * MatchHeader.rankProgress — la barre de progression du rang dans le sous-palier : calcul pur, sans rendu.
 */
import { tokenCssVar } from '@/lib/accessibility'
import { gridForRatingTypes, subTierPosition } from '@/lib/skillTiers'
import type { MatchViewRank } from '@/lib/api/types'

const clamp01 = (x: number) => Math.max(0, Math.min(1, x))

/** La barre de progression : portion stable (avant le match) et segment du gain ou de la perte du match, en %. */
export interface RankProgress {
  baseFillPct: number
  deltaStartPct: number
  deltaWidthPct: number
  deltaColor: string
}

/**
 * Barre composite de progression DANS le sous-palier courant, ou null quand le rang n'a pas de valeur ou de
 * grille (Onyx, palier ouvert).
 *
 * Calculée depuis `numeric_value` + la grille réelle du type de rating (CSR =
 * sous-paliers de 50 pts ; LUSR = échelle legacy 1000-2000 avec sous-paliers
 * de largeur variable 33/67/100 selon le tier). L'ancienne reconstruction
 * `progress_pct - delta/50` supposait à tort 50 pts pour TOUS les ratings :
 * sur LUSR la base "avant match" tombait sous 0 et la barre passait entièrement
 * en vert même sans changement de sous-palier (cf. thought_log 2026-06-09).
 */
export function rankProgress(rank: MatchViewRank): RankProgress | null {
  const grid = gridForRatingTypes([rank.rating_type])
  const currentPos = rank.numeric_value != null ? subTierPosition(grid, rank.numeric_value) : null
  if (!currentPos || rank.numeric_value == null) return null

  // Position courante (après match) dans le sous-palier.
  const currentFill = currentPos.pct
  // Position avant ce match, ramenée DANS le sous-palier courant : si le match
  // a fait entrer dans un nouveau sous-palier, "avant" était sous la borne basse
  // → clampé à 0 (barre qui se remplit depuis le bas du nouveau palier).
  const beforeFill = clamp01(
    (rank.numeric_value - (rank.delta_value ?? 0) - currentPos.subTierMin) / currentPos.subTierWidth,
  )
  const delta = rank.delta_value ?? 0
  return {
    // Portion stable = la plus petite des deux positions
    baseFillPct: Math.min(currentFill, beforeFill) * 100,
    deltaStartPct: Math.min(currentFill, beforeFill) * 100,
    deltaWidthPct: Math.abs(currentFill - beforeFill) * 100,
    deltaColor: tokenCssVar(delta > 0 ? 'divergent-pos' : delta < 0 ? 'divergent-neg' : 'divergent-neutral'),
  }
}
