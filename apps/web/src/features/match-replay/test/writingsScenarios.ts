/**
 * writingsScenarios.ts — LES SCÈNES TYPES DU PLACEMENT DES ÉCRITS, rejouables sans toile : mêlée,
 * bord de carte, deux répliques proches, frag à distance, grande bataille... Chaque scène est donnée en
 * coordonnées du fond (760 x 564) ; `inputOf` la projette (zoom, quarts de tour, taille de toile) et mesure les
 * textes avec une chasse fixe, puis `overlapsOf` compte ce qui se recouvre ou sort du cadre.
 */
import { markerOuterEdge } from '../layers/markerOutline'
import type { Layout, LayoutInput } from '../model/writingsLayout'
import { WRITING_COTES } from '../model/writingsLayout'
import type { Box } from '../model/writingsPlacement'

/** La surface commune de `a` élargi de `m` et de `b` (0 si rien). */
export function overlapArea(a: Box, b: Box, m: number): number {
  const dx = Math.min(a.x + a.w + m, b.x + b.w) - Math.max(a.x - m, b.x)
  const dy = Math.min(a.y + a.h + m, b.y + b.h) - Math.max(a.y - m, b.y)
  return dx > 0 && dy > 0 ? dx * dy : 0
}

export const MAP_W = 760
export const MAP_H = 564

export interface ScenePawn {
  id: string
  name: string
  x: number
  y: number
  fl: number
}
export interface SceneBubble {
  pawn: string
  ageMs: number
  text: string
}
export interface SceneKill {
  killer: string
  victim: string
}
/** Une mort suivie par la probabilité de réapparition : un compte à rebours, ou le point réel avec ses étiquettes de zone. */
export interface SceneDeath {
  x: number
  y: number
  phase: 'countdown' | 'reveal'
  /** Les points d'ancrage (monde) des étiquettes de zone. */
  zones: ReadonlyArray<[number, number]>
}
/** Une flèche de bord : sa place sur la toile (fractions de la largeur et de la hauteur), sa direction et son étiquette. */
export interface SceneEdge {
  fx: number
  fy: number
  /** Angle de la flèche (radians) : l'étiquette se pose à l'opposé. */
  angle: number
  text: string
}
export interface Scene {
  id: string
  focus: [number, number]
  zoom: number
  pawns: ScenePawn[]
  bubbles: SceneBubble[]
  kills: SceneKill[]
  deaths?: SceneDeath[]
  edges?: SceneEdge[]
  /** La légende de la probabilité de réapparition occupe le bas gauche. */
  legend?: boolean
  /** Les deux frags ensemble (essai de contrainte). */
  together?: boolean
}

const P = (id: string, name: string, x: number, y: number, fl = 0): ScenePawn => ({ id, name, x, y, fl })

function battle(): ScenePawn[] {
  const names = 'ABCDEFGHIJKLMNOPQRSTUVWX'.split('').map((c) => `Joueur ${c}`)
  names[7] = 'Joueur Longueur'
  names[16] = 'Joueur Longnom1'
  let seed = 7
  const rnd = () => {
    seed = (seed * 1664525 + 1013904223) % 4294967296
    return seed / 4294967296
  }
  const pts: ScenePawn[] = []
  for (let i = 0; i < 24; i++) {
    const ally = i < 12
    const cx = ally ? 336 : 402
    const cy = ally ? 214 : 206
    let x = cx
    let y = cy
    for (let tries = 0; tries < 400; tries++) {
      x = cx + (rnd() - 0.5) * 120
      y = cy + (rnd() - 0.5) * 70
      if (pts.every((q) => Math.hypot(q.x - x, q.y - y) >= 9)) break
    }
    pts.push(P(`b${i}`, names[i], x, y))
  }
  for (const [i, fl] of [[3, 1], [5, 1], [11, 2], [15, 1], [19, 2]]) pts[i].fl = fl
  return pts
}

export const BATTLE_PAWNS = battle()

export const SCENES: Scene[] = [
  {
    id: 'seule',
    focus: [360, 208],
    zoom: 2,
    pawns: [P('a', 'Joueur A', 360, 208), P('b', 'Joueur B', 371, 197, 1), P('c', 'Joueur C', 340, 220), P('d', 'Joueur Longueur', 392, 214)],
    bubbles: [{ pawn: 'a', ageMs: 300, text: 'Ennemi en vue, côté gauche, attention à vous !' }],
    kills: [],
  },
  {
    id: 'deux',
    focus: [356, 207],
    zoom: 2.6,
    pawns: [P('d', 'Joueur D', 349, 206), P('e', 'Joueur E', 363, 207), P('f', 'Joueur Longnom1', 356, 221), P('g', 'Joueur G', 372, 195)],
    bubbles: [
      { pawn: 'd', ageMs: 250, text: 'Équipier à terre, je le couvre.' },
      { pawn: 'e', ageMs: 700, text: 'Mon bouclier est tombé !' },
    ],
    kills: [],
  },
  {
    id: 'distance',
    focus: [480, 207],
    zoom: 1.7,
    pawns: [P('f', 'Joueur F', 522, 205, 2), P('g', 'Joueur G', 440, 213), P('h', 'Joueur H', 482, 198, 1), P('i', 'Joueur I', 405, 209)],
    bubbles: [],
    kills: [{ killer: 'f', victim: 'g' }],
  },
  {
    id: 'melee',
    focus: [361, 209],
    zoom: 3,
    pawns: [P('a', 'Joueur A', 360, 208), P('d', 'Joueur Longueur', 364.5, 210, 1), P('c', 'Joueur C', 373, 205), P('k', 'Joueur K', 349, 215)],
    bubbles: [],
    kills: [{ killer: 'a', victim: 'd' }],
  },
  {
    id: 'bord',
    focus: [647, 295],
    zoom: 2.2,
    pawns: [P('l', 'Joueur L', 640, 290), P('n', 'Joueur Longnom1', 655, 300, 1), P('m', 'Joueur M', 626, 281)],
    bubbles: [],
    kills: [{ killer: 'l', victim: 'n' }],
  },
  {
    id: 'melee-rep',
    focus: [361, 208],
    zoom: 3,
    pawns: [P('a', 'Joueur A', 360, 208), P('g', 'Joueur G', 363, 206.5, 1), P('c', 'Joueur C', 349, 213), P('k', 'Joueur Longnom1', 376, 213)],
    bubbles: [
      { pawn: 'c', ageMs: 700, text: 'Je m’en occupe.' },
      { pawn: 'a', ageMs: 1400, text: 'Bien joué, on continue comme ça !' },
      { pawn: 'k', ageMs: 2250, text: 'Ils reculent, poussez !' },
    ],
    kills: [{ killer: 'a', victim: 'g' }],
  },
  {
    id: 'deux-frags',
    focus: [362, 205],
    zoom: 2.8,
    together: true,
    pawns: [
      P('a', 'Joueur A', 350, 206),
      P('g', 'Joueur G', 366, 209, 1),
      P('e', 'Joueur E', 386, 212),
      P('c', 'Joueur C', 377, 200, 2),
      P('k', 'Joueur K', 338, 216),
      P('b', 'Joueur B', 360, 192),
    ],
    bubbles: [
      { pawn: 'b', ageMs: 600, text: 'Ennemi en vue, côté gauche !' },
      { pawn: 'k', ageMs: 1500, text: 'Je m’en occupe.' },
    ],
    kills: [
      { killer: 'a', victim: 'g' },
      { killer: 'e', victim: 'c' },
    ],
  },
  {
    id: 'bataille',
    focus: [369, 210],
    zoom: 2,
    pawns: BATTLE_PAWNS,
    bubbles: [
      { pawn: 'b2', ageMs: 500, text: 'Drapeau en vue.' },
      { pawn: 'b9', ageMs: 1200, text: 'Ils arrivent par le haut, attention !' },
      { pawn: 'b17', ageMs: 2000, text: 'On les tient !' },
    ],
    kills: [{ killer: 'b5', victim: 'b14' }],
  },
  {
    id: 'reapparition',
    focus: [362, 208],
    zoom: 2.4,
    legend: true,
    pawns: [P('a', 'Joueur A', 360, 208), P('b', 'Joueur B', 371, 197, 1), P('c', 'Joueur C', 344, 214), P('d', 'Joueur Longueur', 380, 216, 2), P('e', 'Joueur E', 352, 200)],
    bubbles: [
      { pawn: 'a', ageMs: 400, text: 'Je m’en occupe.' },
      { pawn: 'd', ageMs: 900, text: 'Ils reculent, poussez !' },
    ],
    kills: [{ killer: 'a', victim: 'd' }],
    deaths: [
      { x: 350, y: 205, phase: 'countdown', zones: [[346, 196], [372, 224], [398, 204]] },
      { x: 378, y: 213, phase: 'reveal', zones: [[346, 196], [372, 224], [398, 204]] },
    ],
    edges: [
      { fx: 0.02, fy: 0.45, angle: Math.PI, text: 'Joueur Longnom1 · 142 m' },
      { fx: 0.98, fy: 0.3, angle: 0, text: 'Joueur Z · 87 m' },
    ],
  },
]

/** Les paramètres d'une image rejouée. */
export interface SceneShot {
  width: number
  height: number
  zoom: number
  /** Quarts de tour horaires. */
  rot: number
  k: number
  /** Les deux frags ensemble (scène « deux-frags »), sinon le premier seul ou aucun. */
  all: boolean
  /** Aucune plaque ni équerre : la scène sans frag mis en valeur. */
  noFocus?: boolean
}

const FONT_RATIO = 0.55
const inkOf = (text: string, sizePx: number, k: number) => text.length * sizePx * FONT_RATIO * k

function project(s: Scene, shot: SceneShot, x: number, y: number): { x: number; y: number } {
  const fit = Math.min(shot.width / MAP_W, shot.height / MAP_H) * 0.96
  const sc = fit * shot.zoom
  const dx = (x - s.focus[0]) * sc
  const dy = (y - s.focus[1]) * sc
  const c = [1, 0, -1, 0][shot.rot]
  const sn = [0, 1, 0, -1][shot.rot]
  return { x: shot.width / 2 + dx * c - dy * sn, y: shot.height / 2 + dx * sn + dy * c }
}

export interface BuiltScene {
  input: LayoutInput
  /** Id de pion par ligne de `input.pawns` (les pions dans le cadre seulement). */
  pawnIds: string[]
  nameOwners: string[]
}

/** inputOf : l'entrée de `layoutWritings` pour une scène, comme la toile la construirait. */
export function inputOf(s: Scene, shot: SceneShot): BuiltScene {
  const k = shot.k
  const c = WRITING_COTES
  const m = 8
  const pts = new Map<string, { x: number; y: number; edge: number; p: ScenePawn }>()
  const pawnIds: string[] = []
  const input: LayoutInput = { width: shot.width, height: shot.height, k, fixed: [], pawns: [], actors: [], bubbles: [], labels: [], names: [] }
  for (const p of s.pawns) {
    const q = project(s, shot, p.x, p.y)
    if (q.x < m || q.x > shot.width - m || q.y < m || q.y > shot.height - m) continue
    const edge = markerOuterEdge(p.fl) * k
    pts.set(p.id, { ...q, edge, p })
    input.pawns = [...input.pawns, { x: q.x, y: q.y, edge }]
    pawnIds.push(p.id)
  }
  const kills = shot.noFocus ? [] : shot.all ? s.kills : s.kills.slice(0, 1)
  const hidden = new Set<string>()
  for (const kill of kills) {
    for (const [role, id] of [['killer', kill.killer], ['victim', kill.victim]] as const) {
      const q = pts.get(id)
      if (!q) continue
      hidden.add(id)
      const pre = role === 'killer' ? (c.frag.disc + c.frag.glyphGap + c.frag.weaponW + c.frag.glyphGap) * k : (c.frag.cross + c.frag.glyphGap) * k
      input.actors = [
        ...input.actors,
        { id: `${role}:${id}`, role, x: q.x, y: q.y, edge: q.edge, plateW: 2 * c.frag.padX * k + pre + inkOf(q.p.name, 11, k) },
      ]
    }
  }
  s.bubbles.forEach((b) => {
    const q = pts.get(b.pawn)
    if (!q) return
    const maxW = Math.max(100 * k, Math.min(170 * k, shot.width * 0.34)) - (c.bubble.slot + c.bubble.slotGap) * k
    const textW = inkOf(b.text, 12, k)
    const lines = Math.max(1, Math.ceil(textW / maxW))
    const w = 2 * c.bubble.padX * k + Math.min(textW, maxW) + (c.bubble.slot + c.bubble.slotGap) * k
    const h = (lines * c.bubble.lineH + c.bubble.lineExtra) * k
    input.bubbles = [...input.bubbles, { key: b.pawn, slot: s.pawns.findIndex((p) => p.id === b.pawn), x: q.x, y: q.y, edge: q.edge, w, h, ageMs: b.ageMs }]
  })
  addForecast(s, shot, input)
  const nameOwners: string[] = []
  for (const [id, q] of pts) {
    if (hidden.has(id)) continue
    const full = q.p.name
    const widths = [inkOf(full, 9, k)]
    if (full.length > 9) widths.push(inkOf(`${full.slice(0, 4)}…${full.slice(-3)}`, 9, k))
    input.names = [
      ...input.names,
      { key: id, slot: s.pawns.findIndex((p) => p.id === id), x: q.x, y: q.y, gap: q.edge + c.name.gap * k, widths },
    ]
    nameOwners.push(id)
  }
  return { input, pawnIds, nameOwners }
}

/** Les libellés, les repères, les flèches de bord et la légende de la probabilité de réapparition, comme la toile les déposerait. */
function addForecast(s: Scene, shot: SceneShot, input: LayoutInput): void {
  const k = shot.k
  const c = WRITING_COTES
  const fixed: Box[] = [...input.fixed]
  const labels = [...input.labels]
  const square = (x: number, y: number, half: number): Box => ({ x: x - half, y: y - half, w: 2 * half, h: 2 * half })
  const label = (key: string, x: number, y: number, anchor: 'above' | 'below' | 'center', lines: string[], fontPx: number, gap: number, endR: number) => {
    const w = Math.max(...lines.map((t) => inkOf(t, fontPx, k))) + 12 * k
    const h = lines.length * fontPx * 1.25 * k + 6 * k
    labels.push({ key, x, y, w, h, gap: gap * k, anchor, endR: endR * k })
  }
  s.deaths?.forEach((d, i) => {
    const at = project(s, shot, d.x, d.y)
    if (d.phase === 'countdown') {
      fixed.push(square(at.x, at.y, 15.5 * k))
      label(`chip${i}`, at.x, at.y, 'above', ['Joueur A · 3 s'], 10.5, 16, 12)
    } else {
      fixed.push(square(at.x, at.y, 17.8 * k))
      label(`tag${i}`, at.x, at.y, 'below', ['Joueur A apparu en Zone', '1er · 42 %'], 11, 20, 15)
    }
    d.zones.forEach(([zx, zy], j) => {
      const z = project(s, shot, zx, zy)
      label(`zone${i}${j}`, z.x, z.y, 'center', [`${j + 1}  Zone ${j} 35 %`], 10, 0, 0)
    })
  })
  s.edges?.forEach((e) => {
    const at = { x: e.fx * shot.width, y: e.fy * shot.height }
    input.pawns = [...input.pawns, { x: at.x, y: at.y, edge: 12 * k }]
    const gap = 14 * k
    const w = inkOf(e.text, 9, k) + c.name.halo * k
    const h = c.name.height * k
    const cx = at.x - Math.cos(e.angle) * gap
    const cy = at.y - Math.sin(e.angle) * gap
    fixed.push({ x: cx - w / 2, y: cy - h / 2, w, h })
  })
  if (s.legend) {
    const w = 236 * k
    const h = 150 * k
    fixed.push({ x: 10 * k, y: shot.height - 10 * k - h, w, h })
  }
  input.fixed = fixed
  input.labels = labels
}

export interface Overlaps {
  /** Recouvrements écrit contre écrit, pion ou équerre. */
  collisions: number
  /** Écrits hors du cadre. */
  outside: number
}

/** overlapsOf : ce qui se recouvre dans la mise en page d'une scène, sur les mêmes boîtes que le placement. */
export function overlapsOf(built: BuiltScene, layout: Layout): Overlaps {
  const { input } = built
  const k = input.k
  const c = WRITING_COTES
  const writings: { box: Box; ownerPawn: number | null }[] = []
  layout.plates.forEach((p) => p && writings.push({ box: p.rect, ownerPawn: null }))
  layout.bubbles.forEach((p) => p && writings.push({ box: p.rect, ownerPawn: null }))
  layout.labels.forEach((p) => p && writings.push({ box: p.rect, ownerPawn: null }))
  layout.names.forEach((p, i) => {
    if (p) writings.push({ box: p.rect, ownerPawn: built.nameOwners[i] === undefined ? null : built.pawnIds.indexOf(built.nameOwners[i]) })
  })
  const zones: { box: Box; pawn: number | null }[] = input.pawns.map((p, i) => {
    const h = Math.max(c.pawnKeep * k, p.edge + c.pawnPad * k)
    return { box: { x: p.x - h, y: p.y - h, w: 2 * h, h: 2 * h }, pawn: i }
  })
  for (const f of input.fixed) zones.push({ box: f, pawn: null })
  for (const b of layout.brackets) {
    const h = b.half
    zones.push({ box: { x: b.x - h, y: b.y - h, w: 2 * h, h: 2 * h }, pawn: null })
  }
  let collisions = 0
  let outside = 0
  writings.forEach((w, i) => {
    for (let j = i + 1; j < writings.length; j++) if (overlapArea(w.box, writings[j].box, 0) > 0.01) collisions++
    for (const z of zones) {
      if (w.ownerPawn !== null && z.pawn === w.ownerPawn) continue
      if (overlapArea(w.box, z.box, 0) > 0.01) collisions++
    }
    const b = w.box
    if (b.x < -0.01 || b.y < -0.01 || b.x + b.w > input.width + 0.01 || b.y + b.h > input.height + 0.01) outside++
  })
  return { collisions, outside }
}
