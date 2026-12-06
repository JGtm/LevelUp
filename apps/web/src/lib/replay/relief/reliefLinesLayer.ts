/**
 * reliefLinesLayer — LES TRAITS DU RELIEF, EN VECTEURS PAR-DESSUS LE FOND.
 *
 * Six familles, toutes en pixels du fond (`lib/replay/relief`) : les courbes de niveau sur les
 * pentes, les murs du maillage dans la bande de la coupe (seulement quand une coupe est active), les
 * contremarches des escaliers, les murs des passages couverts (tunnels, dessous de pont : tirets clairs posés sur
 * un liseré sombre), les ruptures de hauteur et le liseré de la zone jouable (anneaux fermés). Le dessin des
 * passages couverts et des contremarches suit OpenSpartan Cartographer (Den, MIT). Chaque famille est UN chemin
 * et un seul `stroke` : une carte en porte des dizaines de milliers de segments.
 *
 * LA PROJECTION EST CELLE DE LA VUE, passée par l'appelant : pixel du fond -> monde (`pixelToWorld`, le
 * pixel a son centre en `(i + 0,5)`) -> toile (`project`, la projection monde -> toile de la vue, rotation par
 * quarts de tour comprise). Ce module ne connaît aucune vue : le rejeu, la Tactique et « Occupation du terrain »
 * lui donnent chacun la leur. Aucune rotation n'est réécrite ici, et l'épaisseur est en
 * pixels d'écran : les traits restent nets à tout zoom.
 *
 * CALQUE STATIQUE : il ne dépend ni de l'image courante ni de la lecture, mais du
 * cadrage, de la coupe et des encres. Le rejeu le cuit hors écran (`useReplayStaticLayers`) et le recopie.
 *
 * Aucune couleur ici : les encres viennent de l'appelant (jeton `map-relief-base` et ses mélanges, filet
 * du cerne des pions pour le liseré).
 */
import { lineCount, pixelToWorld, traceLineSet } from './lineSet'
import type { LineSet, PointXY, ReliefCalibration } from './types'

/** Les quatre encres des traits, en couleurs CSS. */
export interface ReliefLinesInk {
  edge: string
  contour: string
  wall: string
  /** Les tirets des passages couverts. */
  under: string
  /** Le liseré sombre sous les tirets des passages couverts (la bande du cerne des pions). */
  underHalo: string
  tread: string
  outline: string
}

/** Ce que le calque dessine : les traits d'une coupe (ou de « Tout ») et leur calage. */
export interface ReliefLinesInput {
  calibration: ReliefCalibration
  steps: LineSet
  contours: LineSet
  /** Les passages couverts, déjà filtrés par la coupe. */
  under: LineSet
  /** Les contremarches, déjà filtrées par la coupe. */
  treads: LineSet
  /** Les murs de la coupe ; vide sans coupe. */
  walls: LineSet
  /** Le liseré : jamais filtré par la coupe. */
  outline: LineSet
  ink: ReliefLinesInk
}

/** Le style d'une famille de traits : opacité, épaisseur (px d'écran), encre, et fermeture des polylignes. */
interface FamilyStyle {
  alpha: number
  width: number
  ink: string
  closed: boolean
}

/** Opacité et épaisseur de chaque famille : celles de la maquette validée du 2026-11-18. */
const CONTOUR_STYLE = { alpha: 0.35, width: 0.75, closed: false }
const WALL_STYLE = { alpha: 0.85, width: 1.1, closed: false }
const EDGE_STYLE = { alpha: 0.7, width: 1, closed: false }
const OUTLINE_STYLE = { alpha: 1, width: 1.6, closed: true }
const TREAD_STYLE = { alpha: 0.6, width: 0.75, closed: false }
const UNDER_HALO_STYLE = { alpha: 0.55, width: 2.6, closed: false }
const UNDER_STYLE = { alpha: 0.9, width: 1.1, closed: false }
/** Tiret et vide des passages couverts, en pixels d'écran. */
const UNDER_DASH: readonly number[] = [4, 3]

/** Trace une famille en un seul chemin ; ne touche pas au contexte quand elle est vide. */
function strokeFamily(
  ctx: CanvasRenderingContext2D,
  lines: LineSet,
  toScreen: (px: number, py: number) => PointXY,
  style: FamilyStyle,
): void {
  if (lineCount(lines) === 0) return
  ctx.globalAlpha = style.alpha
  ctx.strokeStyle = style.ink
  ctx.lineWidth = style.width
  ctx.beginPath()
  traceLineSet(ctx, lines, toScreen, style.closed)
  ctx.stroke()
}

/**
 * strokeUnderPassages trace les murs des passages couverts : un liseré sombre plein, puis les tirets clairs par-dessus.
 * Le pointillé est remis à plein avant de rendre la main.
 */
function strokeUnderPassages(
  ctx: CanvasRenderingContext2D,
  lines: LineSet,
  toScreen: (px: number, py: number) => PointXY,
  ink: ReliefLinesInk,
): void {
  if (lineCount(lines) === 0) return
  strokeFamily(ctx, lines, toScreen, { ...UNDER_HALO_STYLE, ink: ink.underHalo })
  ctx.setLineDash([...UNDER_DASH])
  strokeFamily(ctx, lines, toScreen, { ...UNDER_STYLE, ink: ink.under })
  ctx.setLineDash([])
}

/**
 * drawReliefLinesLayer trace les traits du relief avec la projection monde -> toile `project`, du plus
 * discret au plus net : courbes, murs de la coupe, ruptures, liseré. Le contexte retrouve son état d'avant.
 */
export function drawReliefLinesLayer(
  ctx: CanvasRenderingContext2D,
  input: ReliefLinesInput,
  project: (world: PointXY) => PointXY,
): void {
  const { calibration, ink } = input
  const toScreen = (px: number, py: number) => project(pixelToWorld(calibration, px, py))
  ctx.save()
  ctx.lineCap = 'butt'
  ctx.lineJoin = 'round'
  strokeFamily(ctx, input.contours, toScreen, { ...CONTOUR_STYLE, ink: ink.contour })
  strokeFamily(ctx, input.walls, toScreen, { ...WALL_STYLE, ink: ink.wall })
  strokeFamily(ctx, input.treads, toScreen, { ...TREAD_STYLE, ink: ink.tread })
  strokeUnderPassages(ctx, input.under, toScreen, ink)
  strokeFamily(ctx, input.steps, toScreen, { ...EDGE_STYLE, ink: ink.edge })
  strokeFamily(ctx, input.outline, toScreen, { ...OUTLINE_STYLE, ink: ink.outline })
  ctx.restore()
}
