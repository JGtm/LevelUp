/**
 * replayLabels.ts — LE NOM D'UN PION, écrit à la place que la mise en page lui a trouvée.
 *
 * DEMANDE UTILISATEUR DU 2026-08-16, mot pour mot : « ajouter le pseudo en dessous des points
 * (avec une bordure sur les lettres pour faciliter la lecture sur les fonds clairs et
 * foncés) ». La bordure n'est pas un ornement : le fond de carte cuit va du gris très clair
 * (aire jouable) au presque noir (pourtour), et un nom d'une seule couleur y disparaît d'un
 * côté ou de l'autre. C'est la technique du POC — `strokeText` puis `fillText`, contour rond
 * pour que les jonctions de lettres ne fassent pas de pointes.
 *
 * LE CONTOUR EST SOMBRE DANS LES DEUX THÈMES (`--replay-label-stroke`, cf. globals.css) : il
 * cerne des lettres qui portent, elles, la couleur d'ÉQUIPE du joueur. Un contour clair en
 * thème clair rendrait le nom illisible sur l'aire jouable, qui est justement claire.
 *
 * UN NOM NE SE POSE PLUS TOUT SEUL. Le calque d'un pion (ou d'un véhicule) dépose une DEMANDE de nom
 * (`NameDraw`) sur la planche des écrits (`writingBoard`), qui la place avec les bulles et les plaques de
 * frag sans qu'aucun écrit n'en recouvre un autre ; ce module sait mesurer un nom (avec ses titres
 * d'antagoniste) et l'écrire dans la boîte qu'on lui a trouvée. Le texte est centré sur l'encre mesurée
 * (horizontalement) et sur la hauteur des capitales (verticalement) : même langage que les bulles.
 */
import type { PixelRect } from '@/lib/replay/roundedRect'
import { drawTitleRun, titleRunWidth, type LabelTitle } from './antagonistMarks'
import { fontOf, inkBaselineY, inkOf, inkStartX, type FontSpec } from './textInk'

/** Corps de la police, en pixels d'ÉCRAN (comme tout ce qui s'adresse à l'œil ici). */
export const NAME_FONT_PX = 9
/** Graisse : semi-gras — un nom de 9 px en graisse normale se dissout sous son contour. */
export const NAME_WEIGHT = 600
/** Épaisseur du contour de lisibilité, en pixels d'écran. */
export const NAME_STROKE_PX = 2.6
/** Un nom plus long que cela s'abrège quand la place manque. */
const NAME_PLAIN_MAX = 9
const SHORT_HEAD = 4
const SHORT_TAIL = 3

/** Une demande de nom : où est le pion, ce qu'il faut écrire, comment. Les distances sont en pixels de toile. */
export interface NameDraw {
  /** Identifie l'écrit d'une image à l'autre (mémoire de sa place). */
  key: string
  /** Le slot du joueur : un joueur qui parle garde son nom avant sa bulle. */
  slot: number | null
  x: number
  y: number
  /** Distance du centre au bord extérieur de ce que le pion dessine (plus, pour un véhicule, les lignes déjà écrites). */
  edge: number
  text: string
  color: string
  /** Encre du contour des lettres ; vide = le thème ne porte pas la variable : pas de contour. */
  stroke: string
  k: number
  /** Les titres d'antagoniste du joueur, écrits devant le nom ; l'ensemble est centré dans la boîte. */
  titles?: readonly LabelTitle[]
}

export function nameFont(k: number): FontSpec {
  return fontOf(NAME_WEIGHT, NAME_FONT_PX * k)
}

const textsCache = new Map<string, readonly string[]>()
const TEXTS_CACHE_MAX = 512

/**
 * Les textes d'un nom, du complet au plus court : un nom long a une variante abrégée (« Joue…eur »). Le résultat est gardé :
 * la mise en page le relit à chaque image.
 */
export function nameTexts(text: string): readonly string[] {
  let t = textsCache.get(text)
  if (!t) {
    if (textsCache.size >= TEXTS_CACHE_MAX) textsCache.clear()
    // Par points de code : un nom en emoji ou en caractères hors du plan de base ne se coupe pas au milieu d'un caractère.
    const chars = Array.from(text)
    t = chars.length <= NAME_PLAIN_MAX ? [text] : [text, `${chars.slice(0, SHORT_HEAD).join('')}…${chars.slice(-SHORT_TAIL).join('')}`]
    textsCache.set(text, t)
  }
  return t
}

/** La largeur que prend le texte `text` du nom `d`, titres compris (pixels de toile). */
export function nameWidth(ctx: CanvasRenderingContext2D, d: NameDraw, text: string): number {
  const font = nameFont(d.k)
  const ink = inkOf(ctx, font, text).ink
  if (!d.titles?.length) return ink
  ctx.font = font.css
  return ink + titleRunWidth(ctx, d.titles, d.k)
}

/**
 * drawPlacedName écrit `text` (une des variantes de `d.text`) centré dans `rect` : les titres d'abord, puis le nom,
 * l'ensemble centré. Le contour sombre vient avant le remplissage. `alpha` : l'opacité du fondu d'un nom qui apparaît ou
 * disparaît (1 au repos), appliquée aussi aux titres.
 */
export function drawPlacedName(ctx: CanvasRenderingContext2D, d: NameDraw, text: string, rect: PixelRect, alpha = 1): void {
  const font = nameFont(d.k)
  const ink = inkOf(ctx, font, text)
  const cx = rect.x + rect.w / 2
  const cy = rect.y + rect.h / 2
  ctx.globalAlpha = alpha
  let center = cx
  if (d.titles?.length) {
    ctx.font = font.css
    const titles = alpha < 1 ? d.titles.map((t) => ({ ...t, alpha: t.alpha * alpha })) : d.titles
    const left = cx - (titleRunWidth(ctx, titles, d.k) + ink.ink) / 2
    const x = drawTitleRun(ctx, titles, { x: left, y: cy }, { k: d.k, labelStroke: d.stroke }, d.color)
    center = x + ink.ink / 2
    ctx.globalAlpha = alpha
  }
  ctx.font = font.css
  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  ctx.lineJoin = 'round'
  const x = inkStartX(ink, center)
  const y = inkBaselineY(ctx, font, cy)
  if (d.stroke) {
    ctx.lineWidth = NAME_STROKE_PX * d.k
    ctx.strokeStyle = d.stroke
    ctx.strokeText(text, x, y)
  }
  ctx.fillStyle = d.color
  ctx.fillText(text, x, y)
}
