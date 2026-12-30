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
import type { MapFrame, TacticalGrid } from '@/lib/replay/heatPaint'
import { rognerAuPlan } from '@/lib/replay/planMask'

import { projectionDuPlan, vueDuPlan, type FenetreDuPlan, type RepereTactique } from './tacticalView.logic'

/** L'image plan qui rogne les contours des zones, et le calage du fond (mètres monde) où elle se pose. */
export interface RognageDuPlan {
  image: HTMLImageElement
  cadre: MapFrame
}

/** Ce que le plan peint, une fois la lecture réindexée sur son repère. */
export interface PeintureDuPlan {
  /** La grille à peindre (déjà lissée), réindexée sur le repère ; `null` = pas de chaleur (le calque est éteint). */
  grid: TacticalGrid | null
  ramp: readonly string[]
  /** Les zones nommées servies avec la lecture ([] quand le titre ou la carte n'en a pas). */
  zones: readonly CalloutZoneReady[]
  /** Le masque des contours ; `null`/absent = carte sans vue plan, contours entiers. */
  rognage?: RognageDuPlan | null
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
  const { zones, locale, reliefLines } = peinture
  if (reliefLines) drawReliefLinesLayer(ctx, reliefLines, projection)
  peindreLesContours(ctx, peinture, projection)
  if (peinture.grid) peindreLaChaleurLissee(ctx, peinture.grid, vue, peinture.ramp, flouDeLaChaleur(repere.pasM, vue.scale))
  drawCalloutsLabels(ctx, zones, projection, locale)
}

type Projection = NonNullable<ReturnType<typeof projectionDuPlan>>

/**
 * Les contours des zones, rognés à l'image plan quand il y en a une. Le rognage se fait sur une toile à part : il
 * effacerait sinon les traits du relief déjà peints. Les noms, eux, ne sont jamais rognés.
 */
function peindreLesContours(ctx: CanvasRenderingContext2D, peinture: PeintureDuPlan, projection: Projection): void {
  const { zones, encre, locale, rognage } = peinture
  const style = { bigColors: [encre], fineInk: encre, locale }
  const toile = rognage && zones.length > 0 ? document.createElement('canvas') : null
  if (toile) {
    toile.width = ctx.canvas.width
    toile.height = ctx.canvas.height
  }
  const horsEcran = toile?.getContext('2d')
  if (!rognage || !toile || !horsEcran) {
    drawCalloutsShapes(ctx, zones, projection, style)
    return
  }
  drawCalloutsShapes(horsEcran, zones, projection, style)
  rognerAuPlan(horsEcran, () => poserLImagePlan(horsEcran, rognage, projection))
  ctx.drawImage(toile, 0, 0)
}

/** Pose l'image plan sur son calage : ses trois coins projetés donnent la transformation, rotation de la carte comprise. */
function poserLImagePlan(ctx: CanvasRenderingContext2D, { image, cadre }: RognageDuPlan, projection: Projection): void {
  const o = projection({ x: cadre.originX, y: cadre.originY })
  const droite = projection({ x: cadre.originX + cadre.widthM, y: cadre.originY })
  const bas = projection({ x: cadre.originX, y: cadre.originY - cadre.heightM })
  ctx.setTransform(droite.x - o.x, droite.y - o.y, bas.x - o.x, bas.y - o.y, o.x, o.y)
  ctx.drawImage(image, 0, 0, 1, 1)
}
