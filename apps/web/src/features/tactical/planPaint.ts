/**
 * planPaint.ts — l'ORDRE des calques du plan de l'onglet Tactique, posés sur le fond de carte :
 *  -1. les TRAITS DU RELIEF (ruptures de hauteur, courbes de niveau, liseré : `lib/replay/relief/reliefLinesLayer`), qui
 *      font partie du fond, tout en dessous ;
 *   1. les CONTOURS des zones nommées (callouts du jeu), SOUS la chaleur ;
 *   2. la chaleur (`drawTacticalHeatmap`), LISSÉE par l'appelant (`chaleurLissee.ts`) et aux bords
 *      adoucis d'un léger flou : des zones de chaleur comme au rejeu, plus des carrés ;
 *   3. les NOMS des zones, AU-DESSUS, à leur point de référence.
 *
 * Les zones se peignent avec LE peintre du rejeu 2D (`lib/replay/calloutsPaint.ts`) : mêmes règles
 * (grandes zones à aplat léger et frontière, fines en pointillé, un nom par zone sur la plus haute,
 * blanc cerné de noir) et même taille de libellé. Seule l'encre change : celle du texte de l'app
 * (`text-foreground`, lue par l'appelant), que le peintre atténue — le plan n'a pas la série de
 * teintes du rejeu, ses couleurs sont celles de la chaleur.
 */
import type { Locale } from '@/lib/i18n/locale'
import { drawCalloutsLabels, drawCalloutsShapes, type CalloutZoneReady } from '@/lib/replay/calloutsPaint'
import { drawReliefLinesLayer, type ReliefLinesInput } from '@/lib/replay/relief/reliefLinesLayer'
import { flouDeLaChaleur, peindreLaChaleurLissee } from '@/lib/replay/chaleurLissee'
import type { TacticalGrid } from '@/lib/replay/heatPaint'

import { projectionDuPlan, vueDuPlan, type FenetreDuPlan, type RepereTactique } from './tacticalView.logic'

/** Ce que le plan peint, une fois la lecture réindexée sur son repère. */
export interface PeintureDuPlan {
  /** La grille à peindre (déjà lissée), réindexée sur le repère ; `null` = pas de chaleur (le calque est éteint). */
  grid: TacticalGrid | null
  ramp: readonly string[]
  /** Les zones nommées servies avec la lecture ([] quand le titre ou la carte n'en a pas). */
  zones: readonly CalloutZoneReady[]
  locale: Locale
  /** L'encre des contours, déjà résolue (jeton `foreground`). */
  encre: string
  /** Les traits du relief (filtrés par la coupe) ; `null`/absent = pas de traits. */
  reliefLines?: ReliefLinesInput | null
}

/**
 * peindreLePlan peint les trois calques dans leur ordre, projetés sur la FENÊTRE visible (le repère
 * entier à 1x) ; rien quand le repère est inexploitable.
 */
export function peindreLePlan(
  ctx: CanvasRenderingContext2D,
  repere: RepereTactique,
  canvasWidth: number,
  peinture: PeintureDuPlan,
  fenetre: FenetreDuPlan = repere,
): void {
  const vue = vueDuPlan(repere, canvasWidth, fenetre)
  const projection = projectionDuPlan(repere, canvasWidth, fenetre)
  if (!vue || !projection) return
  const { zones, locale, encre, reliefLines } = peinture
  if (reliefLines) drawReliefLinesLayer(ctx, reliefLines, projection)
  drawCalloutsShapes(ctx, zones, projection, { bigColors: [encre], fineInk: encre, locale })
  if (peinture.grid) peindreLaChaleurLissee(ctx, peinture.grid, vue, peinture.ramp, flouDeLaChaleur(repere.pasM, vue.scale))
  drawCalloutsLabels(ctx, zones, projection, locale)
}
