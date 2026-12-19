/**
 * clipDuration — LA DURÉE D'UN CLIP, règle unique : un clip dure au moins 8 s et au plus 20 s (tranché en C.0,
 * 2026-12-02) ; un clutch ou un acte d'objectif commence 3 s plus tôt, dans ces mêmes bornes. `features/match-replay/export/clipWindow.ts` en tire la fenêtre de film du rendu ; les colonnes « Clip »
 * des tableaux et le total « environ X s » d'une sélection l'appliquent aux bornes du moment : même règle, aucune copie.
 *
 * L'affichage ne connaît que les bornes du moment. Le rendu peut en plus raccourcir la fin d'un clip à 1,5 s après la mort
 * du joueur suivi, ou se heurter au bord du film, deux cas que le document de rejeu seul donne : la durée affichée est
 * donc celle que le rendu produit au plus.
 */

/** Durée minimale d'un clip, en millisecondes de film. */
export const CLIP_MIN_MS = 8_000
/** Durée maximale d'un clip, en millisecondes de film. */
export const CLIP_MAX_MS = 20_000

/** La marge d'avant ajoutée au début d'un clutch ou d'un acte d'objectif, pour en montrer l'approche (D-9). */
export const CLIP_LEAD_EXTRA_MS = 3_000

/** Les natures de moment qui reçoivent la marge d'avant (valeurs de `kind` servies par l'API). */
const LEAD_KINDS: ReadonlySet<string> = new Set(['clutch', 'objective'])

const MS_PER_SECOND = 1_000

/** La marge d'avant de la nature `kind` : 0 pour toute autre nature ou une nature absente. */
export function clipLeadMs(kind?: string | null): number {
  return kind && LEAD_KINDS.has(kind) ? CLIP_LEAD_EXTRA_MS : 0
}

/** La durée d'un clip dont le moment couvre `spanMs` : la durée du moment plus la marge de sa nature, bornée de 8 à 20 s. */
export function clipDurationMs(spanMs: number, kind?: string | null): number {
  return Math.min(Math.max(spanMs + clipLeadMs(kind), CLIP_MIN_MS), CLIP_MAX_MS)
}

/** Les bornes d'un moment sur l'axe du rejeu, telles que l'API les sert. */
export interface MomentSpan {
  start_replay_ms: number
  end_replay_ms: number
  /** La nature du moment ; absente : aucune marge d'avant. */
  kind?: string
}

/** La durée affichée du clip d'un moment, en secondes entières (arrondie au-dessus). */
export function clipSecondsOf(moment: MomentSpan): number {
  return Math.ceil(clipDurationMs(moment.end_replay_ms - moment.start_replay_ms, moment.kind) / MS_PER_SECOND)
}
