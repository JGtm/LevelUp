/**
 * textInk.ts — LA MESURE DU TEXTE POSÉ SUR LA CARTE : l'étendue réelle de l'encre, pas la chasse.
 *
 * Un texte centré par sa chasse (`measureText().width`) paraît décalé : les espaces et les approches de
 * lettres débordent d'un côté. La mise en page des écrits (noms, bulles, plaques) centre donc l'ENCRE
 * (`actualBoundingBoxLeft` / `Right`) horizontalement et la hauteur des CAPITALES verticalement, pour que les
 * marges d'une plaque soient régulières quel que soit le texte.
 *
 * Le placement tourne à chaque image : toute mesure est mise en cache par police et par texte, et ne se
 * refait qu'à la première apparition d'un texte. Les caches sont ceux DU CONTEXTE de la toile (une toile mesure
 * avec sa propre police, et deux toiles ne se partagent rien) et sont bornés (vidés au-delà de `CACHE_MAX`).
 */
import { CANVAS_FONT_FAMILY } from '@/lib/replay/canvasFont'

/** Une police prête : sa déclaration CSS et son corps en pixels de toile. */
export interface FontSpec {
  css: string
  size: number
}

/** L'étendue d'un texte posé en `textAlign: left` : sa chasse, et l'encre de part et d'autre de l'abscisse de départ. */
export interface Ink {
  w: number
  l: number
  r: number
  /** Largeur de l'encre. */
  ink: number
}

/** Une ligne d'un texte coupé : le texte et sa mesure. */
export interface InkLine extends Ink {
  t: string
}

const CACHE_MAX = 1024
/** Chasse de repli quand le contexte ne sait pas mesurer (hors navigateur) : part du corps par caractère. */
const FALLBACK_CHAR_RATIO = 0.55
/** Hauteur des capitales de repli, en part du corps. */
const FALLBACK_CAP_RATIO = 0.72
const MAX_LINES = 3
const BALANCE_STEPS = 12
const ELLIPSIS = '…'

const fonts = new Map<number, FontSpec>()

/** Ce qu'une toile a déjà mesuré : l'encre des textes, la hauteur des capitales et les textes coupés, par police. */
interface InkCaches {
  inks: WeakMap<FontSpec, Map<string, Ink>>
  caps: WeakMap<FontSpec, number>
  wraps: WeakMap<FontSpec, Map<string, InkLine[]>>
  /** Les largeurs des coupes d'essai de l'équilibrage des lignes : un cache à part, son vidage ne touche pas `inks` (noms, plaques). */
  cuts: WeakMap<FontSpec, Map<string, number>>
}

const cachesOf = new WeakMap<object, InkCaches>()

function caches(ctx: object): InkCaches {
  let c = cachesOf.get(ctx)
  if (!c) {
    c = { inks: new WeakMap(), caps: new WeakMap(), wraps: new WeakMap(), cuts: new WeakMap() }
    cachesOf.set(ctx, c)
  }
  return c
}

/** fontOf : la police du texte à la graisse et au corps donnés (pixels de toile) ; le même objet à chaque appel. */
export function fontOf(weight: number, sizePx: number): FontSpec {
  const key = weight * 100000 + Math.round(sizePx * 100)
  let f = fonts.get(key)
  if (!f) {
    if (fonts.size >= CACHE_MAX) fonts.clear()
    f = { css: `${weight} ${sizePx}px ${CANVAS_FONT_FAMILY}`, size: sizePx }
    fonts.set(key, f)
  }
  return f
}

/**
 * Mesure `text` dans `font` avec un alignement explicite (`left`, ligne de base alphabétique) : `actualBoundingBoxLeft` et
 * `Right` se lisent depuis l'alignement posé, qu'un autre calque a pu laisser autrement. Le contexte est restitué.
 */
function metricsOf(ctx: CanvasRenderingContext2D, font: FontSpec, text: string): TextMetrics | undefined {
  ctx.save()
  ctx.font = font.css
  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  const m = ctx.measureText(text) as TextMetrics | undefined
  ctx.restore()
  return m
}

function measure(ctx: CanvasRenderingContext2D, font: FontSpec, text: string): Ink {
  const m = metricsOf(ctx, font, text)
  const w = typeof m?.width === 'number' ? m.width : text.length * font.size * FALLBACK_CHAR_RATIO
  let l = m?.actualBoundingBoxLeft ?? 0
  let r = m?.actualBoundingBoxRight ?? 0
  if (!(l + r > 0)) {
    l = 0
    r = w
  }
  return { w, l, r, ink: l + r }
}

/** inkOf : la mesure du texte dans la police, calculée une fois. */
export function inkOf(ctx: CanvasRenderingContext2D, font: FontSpec, text: string): Ink {
  const { inks } = caches(ctx)
  let perFont = inks.get(font)
  if (!perFont) {
    perFont = new Map()
    inks.set(font, perFont)
  }
  let c = perFont.get(text)
  if (!c) {
    if (perFont.size >= CACHE_MAX) perFont.clear()
    c = measure(ctx, font, text)
    perFont.set(text, c)
  }
  return c
}

/** capHeightOf : la hauteur des capitales de la police, sur laquelle un texte se centre verticalement. */
export function capHeightOf(ctx: CanvasRenderingContext2D, font: FontSpec): number {
  const { caps } = caches(ctx)
  let c = caps.get(font)
  if (c === undefined) {
    const asc = metricsOf(ctx, font, 'H')?.actualBoundingBoxAscent ?? 0
    c = asc > 0 ? asc : font.size * FALLBACK_CAP_RATIO
    caps.set(font, c)
  }
  return c
}

/** L'abscisse de départ (`textAlign: left`) qui centre l'ENCRE du texte sur `cx`. */
export function inkStartX(ink: Ink, cx: number): number {
  return cx - (ink.r - ink.l) / 2
}

/** L'ordonnée de la ligne de base (`textBaseline: alphabetic`) qui centre les capitales sur `cy`. */
export function inkBaselineY(ctx: CanvasRenderingContext2D, font: FontSpec, cy: number): number {
  return cy + capHeightOf(ctx, font) / 2
}

function wrapGreedy(widthOf: (t: string) => number, text: string, maxW: number): string[] {
  const lines: string[] = []
  let line = ''
  for (const word of text.split(' ')) {
    if (word === '') continue
    const next = line ? `${line} ${word}` : word
    if (!line || widthOf(next) <= maxW) line = next
    else {
      lines.push(line)
      line = word
    }
  }
  if (line) lines.push(line)
  return lines
}

/** La largeur d'encre d'une coupe d'essai, dans le cache des coupes (pas celui des textes écrits). */
function cutWidth(ctx: CanvasRenderingContext2D, font: FontSpec, text: string): number {
  const { cuts } = caches(ctx)
  let perFont = cuts.get(font)
  if (!perFont) {
    perFont = new Map()
    cuts.set(font, perFont)
  }
  let w = perFont.get(text)
  if (w === undefined) {
    if (perFont.size >= CACHE_MAX) perFont.clear()
    w = measure(ctx, font, text).ink
    perFont.set(text, w)
  }
  return w
}

/**
 * wrapInk coupe `text` en lignes d'au plus `maxW` pixels d'encre, trois au plus (la dernière finit par une
 * ellipse). `balance` resserre la largeur tant que le nombre de lignes ne change pas, pour des lignes égales.
 * Le résultat est mis en cache par police, largeur et texte : une bulle qui vit plusieurs secondes se coupe une fois.
 */
export function wrapInk(
  ctx: CanvasRenderingContext2D,
  font: FontSpec,
  text: string,
  maxW: number,
  balance: boolean,
): InkLine[] {
  const { wraps } = caches(ctx)
  let perFont = wraps.get(font)
  if (!perFont) {
    perFont = new Map()
    wraps.set(font, perFont)
  }
  const key = `${Math.round(maxW)}|${balance ? 1 : 0}|${text}`
  const cached = perFont.get(key)
  if (cached) return cached
  const widthOf = (t: string) => cutWidth(ctx, font, t)
  let lines = wrapGreedy(widthOf, text, maxW)
  const n = lines.length
  if (n > MAX_LINES) {
    lines = lines.slice(0, MAX_LINES)
    lines[MAX_LINES - 1] = `${lines[MAX_LINES - 1].replace(/\s*\S*$/, '')}${ELLIPSIS}`
  } else if (balance && n > 1) {
    let lo = 0
    let hi = maxW
    let best = lines
    for (let i = 0; i < BALANCE_STEPS; i++) {
      const mid = (lo + hi) / 2
      const trial = wrapGreedy(widthOf, text, mid)
      if (trial.length <= n) {
        hi = mid
        best = trial
      } else lo = mid
    }
    lines = best
  }
  const out = lines.map((t) => ({ t, ...inkOf(ctx, font, t) }))
  if (perFont.size >= CACHE_MAX) perFont.clear()
  perFont.set(key, out)
  return out
}
