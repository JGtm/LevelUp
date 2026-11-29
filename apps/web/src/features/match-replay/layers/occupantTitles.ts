/**
 * occupantTitles.ts : LES TITRES D'ANTAGONISTE SUR LE NOM D'UN OCCUPANT DE VÉHICULE.
 *
 * Un joueur embarqué n'a plus de pion : le calque des véhicules écrit son nom, à l'écran (noms empilés) et sur
 * la flèche hors cadre. Ce nom porte les mêmes titres que celui d'un pion, avec la même mise en page
 * (`replayLabels`, `offscreenChevron`) et la même pulsation (`antagonistMarks`) : ce fichier ne fait que choisir
 * l'occupant qui les porte et appeler ces dessins.
 */
import type { XY } from '../../../lib/replay/replayLogic'
import { drawTitlePulse, labelStyleOf, occupantTitleDraw, type AntagonistMarks } from './antagonistMarks'
import { drawOffscreenLabel } from './offscreenChevron'
import { writingsOf } from './writingBoard'
import { WRITING_COTES } from '../model/writingsLayout'

/** Un occupant : son slot, et la clé du film que porte son épisode quand le document la dit. */
export interface Occupant {
  slot: number
  xuid?: string
}

/** Ce que l'étiquette d'un occupant emprunte au calque : densité, contour, image lue, encre et titres. */
export interface OccupantLabel {
  color: string
  k: number
  labelStroke: string
  frame: number
  antagonists?: AntagonistMarks
}

/** Écart entre deux noms empilés sous un véhicule, en pixels d'écran : la hauteur d'une boîte de nom et son jeu. */
const LINE_STEP_PX = WRITING_COTES.name.height + WRITING_COTES.nameSep

/**
 * queueOccupantName demande le nom de l'occupant écrit à la ligne `occupant.line` (0 = conducteur) sous le véhicule —
 * `baseEdge` est le bord du véhicule — à la planche des écrits, qui le place ; ses titres sont devant et leurs anneaux
 * autour du véhicule quand il vient de prendre un titre.
 */
export function queueOccupantName(
  ctx: CanvasRenderingContext2D,
  c: XY,
  baseEdge: number,
  occupant: Occupant & { name: string; line: number },
  label: OccupantLabel,
): void {
  const edge = baseEdge + LINE_STEP_PX * occupant.line * label.k
  const titles = occupantTitleDraw(label.antagonists, occupant, label, label.color)
  drawTitlePulse(ctx, c, titles, edge)
  writingsOf(ctx).addName({
    key: `v${occupant.slot}`, slot: occupant.slot, x: c.x, y: c.y, edge, text: occupant.name, color: label.color,
    stroke: label.labelStroke, k: label.k, titles: titles?.titles,
  })
}

/** queueVehicleLabel demande le libellé `label.text` d'un poste de tir vide (sans titres) à la planche des écrits ; `label.key` identifie l'écrit d'une image à l'autre. */
export function queueVehicleLabel(
  ctx: CanvasRenderingContext2D,
  c: XY,
  edge: number,
  label: Pick<OccupantLabel, 'color' | 'k' | 'labelStroke'> & { text: string; key: string },
): void {
  writingsOf(ctx).addName({ key: label.key, slot: null, x: c.x, y: c.y, edge, text: label.text, color: label.color, stroke: label.labelStroke, k: label.k })
}

/**
 * namedOccupant : l'occupant dont le nom est écrit sur l'étiquette d'un véhicule hors cadre, le seul ou le
 * conducteur (siège 0) ; `undefined` quand aucun nom n'y est écrit (le repli « N joueurs » n'a pas de titres).
 */
export function namedOccupant<R extends Occupant & { seat?: number }>(
  rides: readonly R[],
  nameOf: (ride: R) => string | null,
): R | undefined {
  const named = rides.length === 1 ? rides[0] : rides.find((r) => r.seat === 0)
  return named && nameOf(named) ? named : undefined
}

/** drawOccupantOffscreenLabel écrit l'étiquette de la flèche hors cadre, les titres de `owner` devant le texte. */
export function drawOccupantOffscreenLabel(
  ctx: CanvasRenderingContext2D,
  mark: { at: XY; angle: number },
  text: string,
  owner: Occupant | undefined,
  label: OccupantLabel,
): void {
  const titles = occupantTitleDraw(label.antagonists, owner, label, label.color)
  drawOffscreenLabel(ctx, mark.at, mark.angle, text, labelStyleOf(label, titles), label.color)
}
