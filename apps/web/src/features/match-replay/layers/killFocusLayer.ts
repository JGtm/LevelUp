/**
 * killFocusLayer.ts — LA MISE EN VALEUR D'UNE ÉLIMINATION SUR LA CARTE : le voile, les équerres fines qui se
 * verrouillent sur le tueur et sur la victime, et leurs deux plaques de nom.
 *
 * DEUX PEINTRES, DEUX PLACES DANS L'ORDRE DE LA SCÈNE (`replayCompose`). Le voile et les équerres se posent AU-DESSUS
 * des pions, des événements et des bulles de réplique (celles-ci passent en retrait, sous le voile) ; les plaques
 * viennent après, par-dessus tout : un nom de tueur ne doit jamais passer sous une équerre ou sous le voile. Le nom normal
 * du pion est retiré par le calque des joueurs (`MarkerStyle.nameHiddenAtSlot`) pendant la mise en valeur : la plaque
 * REMPLACE le nom, elle n'en est pas un second affichage.
 *
 * LES PLAQUES SE PLACENT AVEC LES AUTRES ÉCRITS (`writingBoard`) : sous le pion, sur le côté quand la place manque, sans
 * queue, jamais sur un autre écrit, un pion ou une équerre. Même langage que la bulle de réplique (`writingPaint`) — le fond
 * de la carte, un filet à l'encre du thème, un texte centré sur son encre — mais coins presque droits (rayon 2) et plus basse :
 * on les distingue au premier coup d'oeil. Tueur : pastille de camp, arme monochrome à l'encre du texte, nom. Victime : croix
 * fine, nom atténué.
 *
 * AUCUN CERCLE AUTOUR DES ACTEURS : les cercles autour d'un pion disent l'étage (anneaux d'étage). Les acteurs se désignent
 * par quatre ÉQUERRES d'un pixel, à la couleur du camp, posées au-delà du dernier anneau d'étage sans le toucher.
 *
 * RIEN N'EST DESSINÉ À UNE POSITION INVENTÉE. Un acteur absent (non résolu) n'a ni équerre ni plaque ; un acteur HORS CADRE
 * non plus — son pion est alors une flèche à la marge, qu'une équerre hors de la toile ne désignerait pas. Le temps écoulé
 * arrive en argument : ces gestes suivent le temps RÉEL (la lecture est en pause), pas l'image du rejeu.
 *
 * Tailles en pixels d'ÉCRAN, multipliées par la densité `k` comme tous les calques. Aucune couleur écrite ici : les encres
 * arrivent du hook.
 */
import type { XY } from '../../../lib/replay/replayLogic'
import { edgeMarkFor, OFFSCREEN_MARGIN_PX } from '../model/edgeClamp'
import type { ResolvedKillFocus } from '../model/killFocusLogic'
import { fadeOpacity, lockPose, popPose, type MotionPose } from '../model/killFocusMotion'
import { projectTo, type CanvasView } from '../model/replayView'
import { WRITING_COTES } from '../model/writingsLayout'
import type { BoardLayout, FocusSource, PlacedBracket, PlacedPlate } from './writingBoard'
import { drawCenteredText, drawLeader, drawPlateRect, fillCircle, type PlateInk } from './writingPaint'

/** Force du voile : le reste de la carte s'assombrit à peine. */
export const VEIL_ALPHA = 0.1
/** Rayon du trou du voile autour d'un joueur. */
export const VEIL_HOLE_RADIUS_PX = 34

const BRACKET_WIDTH_PX = 1
const BRACKET_CASING_PX = 2.6
const BRACKET_CASING_ALPHA = 0.4
const PLATE_RADIUS_PX = 2
const WEAPON_ICON_W_PX = 17
const WEAPON_ICON_H_PX = 8
const WEAPON_ALPHA = 0.8
const CROSS_WIDTH_PX = 1.2
const VICTIM_PLATE_ALPHA = 0.8
const VICTIM_TEXT_ALPHA = 0.62

/** Les encres du calque : le voile, et celles des plaques (fond, texte, contour sombre). */
export interface KillFocusInk {
  veil: string
  plate: PlateInk
}

/** Ce que les deux peintres reçoivent. */
export interface KillFocusPaint {
  /** Densité du canevas. */
  k: number
  /** Temps RÉEL écoulé depuis le clic ; `FOCUS_MOTION_MS` ou plus = poses d'arrivée. */
  elapsedMs: number
  ink: KillFocusInk
  /** La taille de la toile : le voile la couvre. */
  width: number
  height: number
}

/** Les plaques portent en plus l'icône de l'arme du tueur. */
export interface KillFocusPlatePaint extends KillFocusPaint {
  /** Déjà teintée à l'encre du texte ; `null` = pas d'icône (arme non identifiée, pas chargée). */
  weaponIcon: (CanvasImageSource & { width: number; height: number }) | null
}

/**
 * focusSource : les acteurs de la mise en valeur que la carte montre — résolus ET dans le cadre —, projetés sur la toile ;
 * `null` quand il n'y en a aucun. La plaque du tueur réserve la place de l'arme quand le fil en nomme une.
 */
export function focusSource(focus: ResolvedKillFocus | null, view: CanvasView, k: number): FocusSource | null {
  if (!focus) return null
  const actors: FocusSource['actors'][number][] = []
  for (const [role, actor] of [['killer', focus.killer], ['victim', focus.victim]] as const) {
    if (!actor || edgeMarkFor(actor.pos, view, OFFSCREEN_MARGIN_PX, k)) continue
    const at = projectTo(view, actor.pos)
    actors.push({ id: role, role, slot: actor.slot, x: at.x, y: at.y, color: actor.color, name: actor.name })
  }
  return actors.length === 0 ? null : { actors, weaponSlot: focus.weapon.imageUrl !== '' }
}

/** Pose le repère d'un élément animé : centré en `c`, tourné et mis à l'échelle autour de lui. */
function applyPose(ctx: CanvasRenderingContext2D, c: XY, pose: MotionPose): void {
  ctx.translate(c.x, c.y)
  ctx.rotate((pose.rotationDeg * Math.PI) / 180)
  ctx.scale(pose.scale, pose.scale)
  ctx.translate(-c.x, -c.y)
  ctx.globalAlpha = pose.opacity
}

/** Un chemin : la toile entière, percée d'un rond de rayon `r` en (x, y) (règle pair-impair). */
function rectWithHole(ctx: CanvasRenderingContext2D, o: KillFocusPaint, hole: XY, r: number): void {
  ctx.beginPath()
  ctx.rect(0, 0, o.width, o.height)
  ctx.moveTo(hole.x + r, hole.y)
  ctx.arc(hole.x, hole.y, r, 0, Math.PI * 2)
}

/**
 * LE VOILE : tout sauf l'UNION des trous. Chaque trou sauf le dernier rogne le tracé (le rognage s'intersecte), le dernier
 * est percé dans le remplissage : la région voilée est dehors de tous les trous, et la zone que deux trous se partagent
 * n'est pas voilée de nouveau (un seul remplissage pair-impair l'aurait revoilée).
 */
function drawVeil(ctx: CanvasRenderingContext2D, brackets: readonly PlacedBracket[], o: KillFocusPaint): void {
  const r = VEIL_HOLE_RADIUS_PX * o.k
  ctx.save()
  for (let i = 0; i < brackets.length - 1; i++) {
    rectWithHole(ctx, o, brackets[i], r)
    ctx.clip('evenodd')
  }
  rectWithHole(ctx, o, brackets[brackets.length - 1], r)
  ctx.fillStyle = o.ink.veil
  ctx.globalAlpha = VEIL_ALPHA * fadeOpacity(o.elapsedMs)
  ctx.fill('evenodd')
  ctx.restore()
}

type Corner = [XY, XY, XY]

/**
 * bracketsPath : les quatre angles ouverts d'un carré de demi-côté `half` centré en (x, y), chacun une polyligne de trois
 * points — branche, sommet, branche. Le milieu de chaque côté reste vide : ce sont des ÉQUERRES, pas un cadre.
 */
export function bracketsPath(x: number, y: number, half: number, arm: number): Corner[] {
  return [
    [{ x: x - half, y: y - half + arm }, { x: x - half, y: y - half }, { x: x - half + arm, y: y - half }],
    [{ x: x + half - arm, y: y - half }, { x: x + half, y: y - half }, { x: x + half, y: y - half + arm }],
    [{ x: x + half, y: y + half - arm }, { x: x + half, y: y + half }, { x: x + half - arm, y: y + half }],
    [{ x: x - half + arm, y: y + half }, { x: x - half, y: y + half }, { x: x - half, y: y + half - arm }],
  ]
}

/** Les équerres fines d'un acteur : un trait d'un pixel à la couleur du camp sur un filet sombre discret ; jamais un cercle. */
function drawBracket(ctx: CanvasRenderingContext2D, b: PlacedBracket, o: KillFocusPaint, pose: MotionPose): void {
  ctx.save()
  applyPose(ctx, b, pose)
  ctx.lineJoin = 'miter'
  ctx.lineCap = 'butt'
  ctx.beginPath()
  for (const [a, corner, c] of bracketsPath(b.x, b.y, b.half, WRITING_COTES.bracket.arm * o.k)) {
    ctx.moveTo(a.x, a.y)
    ctx.lineTo(corner.x, corner.y)
    ctx.lineTo(c.x, c.y)
  }
  const a0 = ctx.globalAlpha
  ctx.globalAlpha = a0 * BRACKET_CASING_ALPHA
  ctx.lineWidth = BRACKET_CASING_PX * o.k
  ctx.strokeStyle = o.ink.plate.casing
  ctx.stroke()
  ctx.globalAlpha = a0
  ctx.lineWidth = BRACKET_WIDTH_PX * o.k
  ctx.strokeStyle = b.color
  ctx.stroke()
  ctx.restore()
}

/**
 * drawKillFocusVeil : le voile (trous autour des joueurs, par union) puis les équerres, à chacun sa couleur. Rien quand aucun
 * acteur n'est mis en valeur à l'image.
 */
export function drawKillFocusVeil(ctx: CanvasRenderingContext2D, layout: BoardLayout | null, o: KillFocusPaint): void {
  if (!layout || layout.brackets.length === 0) return
  drawVeil(ctx, layout.brackets, o)
  const pose = lockPose(o.elapsedMs)
  for (const b of layout.brackets) drawBracket(ctx, b, o, pose)
}

/** La croix de la victime, centrée en (cx, cy). */
function drawCross(ctx: CanvasRenderingContext2D, c: XY, size: number, color: string, width: number): void {
  const r = size / 2 - 0.5
  ctx.beginPath()
  ctx.moveTo(c.x - r, c.y - r)
  ctx.lineTo(c.x + r, c.y + r)
  ctx.moveTo(c.x + r, c.y - r)
  ctx.lineTo(c.x - r, c.y + r)
  ctx.lineCap = 'round'
  ctx.lineWidth = width
  ctx.strokeStyle = color
  ctx.stroke()
}

/** L'icône de l'arme, inscrite sans déformation dans son gabarit 17 x 8, centrée sur `midY`. */
function drawWeaponIcon(
  ctx: CanvasRenderingContext2D,
  icon: NonNullable<KillFocusPlatePaint['weaponIcon']>,
  x: number,
  midY: number,
  k: number,
): void {
  const boxW = WEAPON_ICON_W_PX * k
  const boxH = WEAPON_ICON_H_PX * k
  const ratio = icon.width > 0 && icon.height > 0 ? icon.width / icon.height : boxW / boxH
  const w = Math.min(boxW, boxH * ratio)
  const h = w / ratio
  ctx.drawImage(icon, x + (boxW - w) / 2, midY - h / 2, w, h)
}

/** Une plaque : celle du tueur (pastille, arme, nom) ou de la victime (croix, nom atténué), arrivée par la pose `pop`. */
function drawPlate(ctx: CanvasRenderingContext2D, p: PlacedPlate, o: KillFocusPlatePaint): void {
  const { rect: r, actor } = p
  const c = WRITING_COTES.frag
  const k = o.k
  const cy = r.y + r.h / 2
  const killer = actor.role === 'killer'
  const left = r.x + c.padX * k
  ctx.save()
  applyPose(ctx, { x: r.x + r.w / 2, y: cy }, popPose(o.elapsedMs))
  if (p.leader) drawLeader(ctx, p.leader, actor.color, { ink: o.ink.plate, k, bold: false })
  drawPlateRect(ctx, r, PLATE_RADIUS_PX * k, { ink: o.ink.plate, k, alpha: killer ? 1 : VICTIM_PLATE_ALPHA })
  const a0 = ctx.globalAlpha
  if (killer) {
    fillCircle(ctx, left + (c.disc * k) / 2, cy, (c.disc * k) / 2, actor.color)
    if (o.weaponIcon) {
      ctx.globalAlpha = a0 * WEAPON_ALPHA
      drawWeaponIcon(ctx, o.weaponIcon, left + (c.disc + c.glyphGap) * k, cy, k)
      ctx.globalAlpha = a0
    }
  } else {
    drawCross(ctx, { x: left + (c.cross * k) / 2, y: cy }, c.cross * k, actor.color, CROSS_WIDTH_PX * k)
  }
  ctx.globalAlpha = killer ? a0 : a0 * VICTIM_TEXT_ALPHA
  ctx.fillStyle = o.ink.plate.text
  drawCenteredText(ctx, p.font, actor.name ?? '', left + p.pre + p.ink.ink / 2, cy)
  ctx.restore()
}

/** drawKillFocusPlates : la plaque du tueur et celle de la victime, chacune à la place que la mise en page lui a trouvée. */
export function drawKillFocusPlates(ctx: CanvasRenderingContext2D, layout: BoardLayout | null, o: KillFocusPlatePaint): void {
  if (!layout) return
  for (const p of layout.plates) drawPlate(ctx, p, o)
}
