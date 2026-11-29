/**
 * writingsSimulation.ts — LA MISE EN PAGE DES ÉCRITS SUR DES PIONS QUI BOUGENT : des joueurs qui se déplacent d'environ
 * un pixel par image pendant plusieurs centaines d'images, avec leurs noms (complet et abrégé) et quelques bulles. La
 * simulation est déterministe (générateur congruentiel) et mesure ce que l'œil verrait : combien de fois un écrit change de
 * place, combien de fois un nom clignote (masqué-affiché-masqué, complet-abrégé-complet), combien d'écrits se recouvrent.
 *
 * Le test d'une mise en page à entrées identiques ne voit pas ces défauts : une place qui bascule quand un pion frôle une autre
 * ne se produit qu'avec du mouvement.
 */
import { markerOuterEdge } from '../layers/markerOutline'
import type { Layout, LayoutInput, LayoutName } from '../model/writingsLayout'
import { WRITING_COTES } from '../model/writingsLayout'
import type { Box } from '../model/writingsPlacement'
import { overlapArea } from './writingsScenarios'

/** Un pion mobile : sa position de toile, sa vitesse (pixels par image) et sa hauteur d'étage. */
interface Walker {
  x: number
  y: number
  vx: number
  vy: number
  fl: number
}

/** Un nombre d'images, et la densité : l'aire où les 24 pions se promènent. */
export interface SimulationShape {
  frames: number
  /** Largeur et hauteur de la zone de promenade (pixels de toile). */
  area: { w: number; h: number }
  /** Pions mobiles. */
  pawns: number
  /** Bulles vivantes en même temps. */
  bubbles: number
}

export const MEDIUM_DENSITY: SimulationShape = { frames: 600, area: { w: 420, h: 260 }, pawns: 24, bubbles: 3 }
export const HIGH_DENSITY: SimulationShape = { frames: 900, area: { w: 170, h: 110 }, pawns: 24, bubbles: 3 }

export const CANVAS = { width: 900, height: 560 }

const SPEED = 1
const BUBBLE_LIFE = 160
const FONT_RATIO = 0.55

function rng(seed: number): () => number {
  let s = seed
  return () => {
    s = (s * 1664525 + 1013904223) % 4294967296
    return s / 4294967296
  }
}

/** Les compteurs d'une simulation. */
export interface SimulationReport {
  frames: number
  /** Changements de place (direction ou cran) d'une bulle ou d'un nom d'une image à la suivante, hors apparition/disparition. */
  placeChanges: number
  /** Le plus grand nombre de changements de place d'un seul écrit. */
  worstPlaceChanges: number
  /** Masqué-affiché-masqué, ou complet-abrégé-complet, en moins de `FLICKER_FRAMES` images. */
  flickers: number
  /** La plus courte durée (en images) de l'état intermédiaire d'un X-Y-X ; `Infinity` quand il n'y en a pas. */
  shortestSwing: number
  /** Passages d'un nom de masqué à affiché (ou l'inverse), tous confondus. */
  nameTransitions: number
  /** Recouvrements (écrit contre écrit, pion, zone fixe) sur toutes les images. */
  collisions: number
  /** Essais de place cumulés sur toutes les images. */
  evaluated: number
  /** Le plus grand nombre d'essais d'une seule image. */
  worstFrameEvaluated: number
}

/**
 * Un état qui dure moins que cela entre deux retours à l'état d'avant est un clignotement : moins de 5 images, c'est-à-dire moins
 * d'un dixième de seconde. Une place qui se referme de force juste après un retour reste possible (deux pions qui se croisent à
 * deux pixels par image) ; la règle la rend rare et jamais d'une image.
 */
export const FLICKER_FRAMES = 5

function bubbleText(i: number): string {
  return ['Ennemi en vue !', 'Je m’en occupe.', 'Ils reculent, poussez !', 'On les tient !'][i % 4]
}

/** Les durées de l'état intermédiaire de chaque X, Y, X d'une suite d'états. */
function swingsOf(states: readonly number[]): number[] {
  const runs: { v: number; n: number }[] = []
  for (const v of states) {
    const last = runs[runs.length - 1]
    if (last && last.v === v) last.n++
    else runs.push({ v, n: 1 })
  }
  const swings: number[] = []
  for (let i = 1; i < runs.length - 1; i++) if (runs[i - 1].v === runs[i + 1].v) swings.push(runs[i].n)
  return swings
}

/**
 * simulate rejoue `shape.frames` images : `layout` est la mise en page, avec sa mémoire dans sa fermeture. Les pions partent
 * d'une position tirée au hasard, avancent d'environ un pixel par image, changent doucement de cap et rebondissent sur
 * les bords de leur zone.
 */
export function simulate(shape: SimulationShape, layout: (input: LayoutInput) => Layout, seed = 7): SimulationReport {
  const rnd = rng(seed)
  const k = 1
  const c = WRITING_COTES
  const ox = (CANVAS.width - shape.area.w) / 2
  const oy = (CANVAS.height - shape.area.h) / 2
  const walkers: Walker[] = Array.from({ length: shape.pawns }, (_, i) => {
    const a = rnd() * Math.PI * 2
    return { x: rnd() * shape.area.w, y: rnd() * shape.area.h, vx: Math.cos(a) * SPEED, vy: Math.sin(a) * SPEED, fl: i % 7 === 0 ? 1 : 0 }
  })
  const nameStates = new Map<string, number[]>()
  const spots = new Map<string, string[]>()
  const report: SimulationReport = {
    frames: shape.frames, placeChanges: 0, worstPlaceChanges: 0, flickers: 0, shortestSwing: Infinity, nameTransitions: 0, collisions: 0, evaluated: 0, worstFrameEvaluated: 0,
  }
  const text = (i: number) => `Joueur-${String(i).padStart(2, '0')}-long`
  for (let frame = 0; frame < shape.frames; frame++) {
    for (const w of walkers) {
      const turn = (rnd() - 0.5) * 0.12
      const cos = Math.cos(turn)
      const sin = Math.sin(turn)
      const vx = w.vx * cos - w.vy * sin
      w.vy = w.vx * sin + w.vy * cos
      w.vx = vx
      w.x += w.vx
      w.y += w.vy
      if (w.x < 0 || w.x > shape.area.w) w.vx = -w.vx
      if (w.y < 0 || w.y > shape.area.h) w.vy = -w.vy
      w.x = Math.min(shape.area.w, Math.max(0, w.x))
      w.y = Math.min(shape.area.h, Math.max(0, w.y))
    }
    const input: LayoutInput = { width: CANVAS.width, height: CANVAS.height, k, fixed: [], pawns: [], actors: [], bubbles: [], labels: [], names: [] }
    walkers.forEach((w, i) => {
      const edge = markerOuterEdge(w.fl) * k
      const x = ox + w.x
      const y = oy + w.y
      input.pawns = [...input.pawns, { x, y, edge, slot: i }]
      const full = text(i)
      const widths = [full.length * 9 * FONT_RATIO * k, 8 * 9 * FONT_RATIO * k]
      const name: LayoutName = { key: `s${i}`, slot: i, x, y, gap: edge + c.name.gap * k, widths }
      input.names = [...input.names, name]
    })
    const epochs: number[] = []
    for (let b = 0; b < shape.bubbles; b++) {
      const t = frame + b * 53
      const age = t % BUBBLE_LIFE
      const epoch = Math.floor(t / BUBBLE_LIFE)
      epochs.push(epoch)
      if (age > BUBBLE_LIFE - 20) continue
      const owner = (b * 5 + epoch * 3) % shape.pawns
      const p = input.pawns[owner]
      const textW = bubbleText(b + epoch).length * 12 * FONT_RATIO * k
      input.bubbles = [
        ...input.bubbles,
        {
          key: `x${b}`, slot: owner, x: p.x, y: p.y, edge: p.edge,
          w: 2 * c.bubble.padX * k + textW + (c.bubble.slot + c.bubble.slotGap) * k, h: (c.bubble.lineH + c.bubble.lineExtra) * k, ageMs: age,
        },
      ]
    }
    const out = layout(input)
    report.evaluated += out.evaluated
    report.worstFrameEvaluated = Math.max(report.worstFrameEvaluated, out.evaluated)
    out.names.forEach((n, i) => {
      const list = nameStates.get(input.names[i].key) ?? []
      list.push(n ? n.variant : -1)
      nameStates.set(input.names[i].key, list)
    })
    out.bubbles.forEach((b, i) => {
      const index = Number(input.bubbles[i].key.slice(1))
      const key = `${input.bubbles[i].key}:${epochs[index]}`
      const list = spots.get(key) ?? []
      list.push(b ? `${b.dir}${b.ring}` : '-')
      spots.set(key, list)
    })
    report.collisions += collisionsOf(input, out)
  }
  for (const states of nameStates.values()) {
    for (const n of swingsOf(states)) {
      if (n < FLICKER_FRAMES) report.flickers++
      report.shortestSwing = Math.min(report.shortestSwing, n)
    }
    for (let i = 1; i < states.length; i++) if ((states[i] === -1) !== (states[i - 1] === -1)) report.nameTransitions++
  }
  for (const list of spots.values()) {
    let changes = 0
    for (let i = 1; i < list.length; i++) if (list[i] !== '-' && list[i - 1] !== '-' && list[i] !== list[i - 1]) changes++
    report.placeChanges += changes
    report.worstPlaceChanges = Math.max(report.worstPlaceChanges, changes)
  }
  return report
}

/** Recouvrements d'une image : écrit contre écrit, écrit contre pion (sauf le sien). */
function collisionsOf(input: LayoutInput, out: Layout): number {
  const k = input.k
  const c = WRITING_COTES
  const writings: { box: Box; slot: number | null }[] = []
  out.names.forEach((n, i) => n && writings.push({ box: n.rect, slot: input.names[i].slot }))
  out.bubbles.forEach((b) => b && writings.push({ box: b.rect, slot: null }))
  const zones = input.pawns.map((p, i) => {
    const h = Math.max(c.pawnKeep * k, p.edge + c.pawnPad * k)
    return { box: { x: p.x - h, y: p.y - h, w: 2 * h, h: 2 * h } as Box, slot: i }
  })
  let n = 0
  writings.forEach((w, i) => {
    for (let j = i + 1; j < writings.length; j++) if (overlapArea(w.box, writings[j].box, 0) > 0.01) n++
    for (const z of zones) if (z.slot !== w.slot && overlapArea(w.box, z.box, 0) > 0.01) n++
  })
  return n
}
