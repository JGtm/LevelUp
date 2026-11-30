/**
 * killFocusLayer.test.ts — LE DESSIN DE LA MISE EN VALEUR, au contexte enregistreur.
 *
 * Ce qu'ils protègent : (1) le voile ne couvre la carte qu'à 10 % et laisse un trou autour des deux joueurs, par UNION
 * des trous (la zone commune de deux trous proches n'est pas voilée de nouveau) ; (2) les acteurs se désignent par quatre
 * ÉQUERRES fines d'un pixel, à la couleur de leur joueur, jamais par un cercle (les cercles disent l'étage) ; (3) un acteur
 * non résolu ou hors cadre n'a ni équerre ni plaque — jamais de dessin à une position inventée ; (4) la plaque du tueur
 * porte une pastille de camp, l'arme et le nom, celle de la victime une croix et le nom atténué, toutes deux sous le pion,
 * sans queue ; (5) `prefers-reduced-motion` : la pose d'arrivée, tout de suite ; (6) aucune couleur écrite en dur : tout
 * vient des encres passées.
 */
import { describe, expect, it } from 'vitest'

import type { CanvasView } from '../model/replayView'
import type { FocusActor, ResolvedKillFocus } from '../model/killFocusLogic'
import { FOCUS_MOTION_MS } from '../model/killFocusMotion'
import { recordingContext, type CanvasOp } from '../test/recordingContext'
import {
  VEIL_ALPHA,
  VEIL_HOLE_RADIUS_PX,
  bracketsPath,
  drawKillFocusPlates,
  drawKillFocusVeil,
  focusSource,
  type KillFocusInk,
  type KillFocusPlatePaint,
} from './killFocusLayer'
import { solveWritings, writingsOf } from './writingBoard'

const VIEW: CanvasView = {
  bounds: { minX: 0, maxX: 100, minY: 0, maxY: 100 } as CanvasView['bounds'],
  width: 400,
  height: 400,
  pad: 0,
}

const INK: KillFocusInk = { veil: 'veil-ink', plate: { fill: 'plate-fill', text: 'plate-text', casing: 'casing-ink' } }

function actor(over: Partial<FocusActor> = {}): FocusActor {
  return { xuid: 'a', pos: { x: 50, y: 50 }, color: 'team-color', name: 'Nom', slot: 1, ...over }
}

function focus(over: Partial<ResolvedKillFocus> = {}): ResolvedKillFocus {
  return {
    token: 1,
    frame: 10,
    killer: actor({ xuid: 'k', color: 'killer-color', name: 'Tueur', pos: { x: 25, y: 75 } }),
    victim: actor({ xuid: 'v', color: 'victim-color', name: 'Victime', pos: { x: 75, y: 25 } }),
    weapon: { imageUrl: '/w.png', tinted: true },
    ...over,
  }
}

const ICON = { width: 44, height: 20 } as unknown as CanvasImageSource & { width: number; height: number }

/** La mise en page résolue pour `f`, puis les opérations de DESSIN seules (celles de la mesure sont écartées). */
function laid(f: ResolvedKillFocus | null, k = 1) {
  const rec = recordingContext({ charWidth: 8 })
  const board = writingsOf(rec.ctx)
  board.begin()
  const layout = solveWritings(rec.ctx, board, { width: VIEW.width, height: VIEW.height, k }, { bubbles: [], focus: focusSource(f, VIEW, k) })
  rec.ops.length = 0
  return { ...rec, layout }
}

function paintOpts(over: Partial<KillFocusPlatePaint> = {}): KillFocusPlatePaint {
  return { k: 1, elapsedMs: FOCUS_MOTION_MS, ink: INK, width: VIEW.width, height: VIEW.height, weaponIcon: ICON, ...over }
}

const ops = (all: CanvasOp[], name: string) => all.filter((o) => o.op === name)
const setOf = (all: CanvasOp[], prop: string) => all.filter((o) => o.op === `set ${prop}`).map((o) => o.args[0])

function veil(f: ResolvedKillFocus | null, over: Partial<KillFocusPlatePaint> = {}) {
  const r = laid(f, over.k ?? 1)
  drawKillFocusVeil(r.ctx, r.layout, paintOpts(over))
  return r
}

function plates(f: ResolvedKillFocus | null, over: Partial<KillFocusPlatePaint> = {}) {
  const r = laid(f, over.k ?? 1)
  drawKillFocusPlates(r.ctx, r.layout, paintOpts(over))
  return r
}

describe('bracketsPath — des angles ouverts, pas un carré', () => {
  it('quatre coins de deux branches : aucun côté entier', () => {
    const d = bracketsPath(100, 100, 11, 5)
    expect(d).toHaveLength(4)
    for (const corner of d) expect(corner).toHaveLength(3)
  })

  it('chaque coin est à la demi-taille du centre, sur ses deux axes', () => {
    const [haut, , bas] = bracketsPath(100, 100, 11, 5)
    expect(haut[1]).toEqual({ x: 89, y: 89 })
    expect(bas[1]).toEqual({ x: 111, y: 111 })
  })

  it('les branches font la longueur de bras', () => {
    for (const [a, c, b] of bracketsPath(0, 0, 22, 8)) {
      expect(Math.hypot(a.x - c.x, a.y - c.y)).toBeCloseTo(8)
      expect(Math.hypot(b.x - c.x, b.y - c.y)).toBeCloseTo(8)
    }
  })
})

describe('le voile', () => {
  it('couvre la carte à 10 % seulement, de l’encre de voile, avec un trou par joueur', () => {
    const { ops: all } = veil(focus())
    expect(VEIL_ALPHA).toBe(0.1)
    expect(setOf(all, 'fillStyle')).toContain('veil-ink')
    expect(ops(all, 'rect')[0].args).toEqual([0, 0, VIEW.width, VIEW.height])
    const trous = ops(all, 'arc')
    expect(trous).toHaveLength(2)
    for (const t of trous) expect(t.args[2]).toBe(VEIL_HOLE_RADIUS_PX)
    expect(ops(all, 'fill').some((f) => f.args[0] === 'evenodd')).toBe(true)
  })

  it('perce l’UNION des trous : chaque trou sauf le dernier rogne le tracé, le dernier perce le remplissage', () => {
    const deux = veil(focus()).ops
    expect(ops(deux, 'clip').map((c) => c.args[0])).toEqual(['evenodd'])
    expect(ops(deux, 'fill')).toHaveLength(1)
    const un = veil(focus({ victim: null })).ops
    expect(ops(un, 'clip')).toHaveLength(0)
    expect(ops(un, 'fill')).toHaveLength(1)
  })

  it('deux acteurs tout proches : la zone commune des deux trous n’est pas voilée une seconde fois', () => {
    // Deux trous qui se recouvrent : le voile est rogné hors du premier puis rempli hors du second. Un seul remplissage
    // pair-impair des deux ronds aurait revoilé leur zone commune.
    const proche = focus({ killer: actor({ color: 'killer-color', name: 'Tueur', pos: { x: 50, y: 50 } }), victim: actor({ color: 'victim-color', name: 'Victime', pos: { x: 55, y: 50 } }) })
    const { ops: all } = veil(proche)
    const arcs = ops(all, 'arc')
    expect(arcs).toHaveLength(2)
    const [a, b] = arcs.map((o) => o.args as number[])
    expect(Math.hypot(a[0] - b[0], a[1] - b[1])).toBeLessThan(2 * VEIL_HOLE_RADIUS_PX)
    expect(ops(all, 'clip')).toHaveLength(1)
    // Les deux trous se rognent AVANT le remplissage : le rognage précède le `fill`.
    const iClip = all.findIndex((o) => o.op === 'clip')
    const iFill = all.findIndex((o) => o.op === 'fill')
    expect(iClip).toBeLessThan(iFill)
  })

  it('le voile se fond avec le temps : sa force part de 0 ; à pleine opacité elle vaut 10 %', () => {
    const debut = setOf(veil(focus(), { elapsedMs: 0 }).ops, 'globalAlpha') as number[]
    expect(debut[0]).toBe(0)
    const fin = setOf(veil(focus()).ops, 'globalAlpha') as number[]
    expect(fin[0]).toBeCloseTo(VEIL_ALPHA)
  })
})

describe('les équerres', () => {
  it('une par acteur, à la couleur de SON joueur, sur un filet sombre : deux tracés par acteur', () => {
    const { ops: all } = veil(focus())
    const traits = setOf(all, 'strokeStyle')
    expect(traits).toContain('killer-color')
    expect(traits).toContain('victim-color')
    expect(traits.filter((t) => t === 'casing-ink')).toHaveLength(2)
    expect(ops(all, 'stroke')).toHaveLength(4)
  })

  it('sont FINES : un pixel de trait (le filet sombre fait 2,6), jamais un cercle', () => {
    const { ops: all } = veil(focus())
    expect(setOf(all, 'lineWidth')).toEqual([2.6, 1, 2.6, 1])
    // Les seuls arcs du calque sont les trous du voile : les équerres sont des coins carrés.
    expect(ops(all, 'arc')).toHaveLength(2)
  })

  it('se posent AU-DELÀ du pion : demi-côté de 11 pixels au sol, de 5 pixels de bras', () => {
    const { layout } = laid(focus())
    for (const b of layout.brackets) expect(b.half).toBe(11)
  })

  it('sont CENTRÉES sur le pion : translation vers lui, rotation et échelle autour de lui', () => {
    const { ops: all } = veil(focus(), { elapsedMs: 0 })
    // Tueur en (25, 75) du monde = (100, 100) sur la toile de 400 px (y inversé).
    const t = ops(all, 'translate').map((o) => o.args)
    expect(t).toContainEqual([100, 100])
    expect(t).toContainEqual([-100, -100])
    expect(ops(all, 'rotate').length).toBeGreaterThan(0)
    expect(ops(all, 'scale').length).toBeGreaterThan(0)
  })

  it('au départ elles sont invisibles et larges ; à la fin posées et opaques', () => {
    const debut = veil(focus(), { elapsedMs: 0 })
    const fin = veil(focus())
    const alphaDebut = setOf(debut.ops, 'globalAlpha') as number[]
    const alphaFin = setOf(fin.ops, 'globalAlpha') as number[]
    // Voile puis équerres : la dernière opacité posée est celle des équerres (leur filet pose 0,4 du sien).
    expect(alphaDebut[alphaDebut.length - 1]).toBe(0)
    expect(alphaFin[alphaFin.length - 1]).toBe(1)
    const echelleFin = ops(fin.ops, 'scale').map((o) => o.args)
    expect(echelleFin.every(([sx, sy]) => sx === 1 && sy === 1)).toBe(true)
  })

  it('un acteur hors cadre n’a pas d’équerre : le pion est alors une flèche à la marge', () => {
    const { ops: all } = veil(focus({ victim: actor({ pos: { x: 5_000, y: 5_000 } }) }))
    expect(ops(all, 'stroke')).toHaveLength(2)
    expect(ops(all, 'arc')).toHaveLength(1)
  })

  it('l’épaisseur du trait et la taille suivent la densité du canevas', () => {
    const { ops: all } = veil(focus(), { k: 2 })
    expect(setOf(all, 'lineWidth')).toContain(2)
    expect(setOf(all, 'lineWidth')).toContain(5.2)
  })

  it('en mêlée, les équerres se resserrent sans toucher le dernier anneau d’étage', () => {
    const melee = focus({ victim: actor({ pos: { x: 26, y: 75 } }) })
    const { layout } = laid(melee)
    const [a, b] = layout.brackets
    const d = Math.hypot(a.x - b.x, a.y - b.y)
    expect(a.half).toBeLessThan(11)
    expect(a.half).toBeLessThanOrEqual(Math.max(5.1 + 2.5, d / 2 - 1.5) + 1e-9)
    expect(a.half).toBeGreaterThanOrEqual(5.1 + 2.5 - 1e-9)
  })
})

describe('les plaques', () => {
  it('portent le nom du tueur et de la victime, écrits une fois', () => {
    const { ops: all } = plates(focus())
    expect(ops(all, 'fillText').map((o) => o.args[0])).toEqual(['Tueur', 'Victime'])
  })

  it('une plaque est un fond de carte bordé d’un filet à l’encre du texte, sans queue ni couleur pleine du camp', () => {
    const { ops: all } = plates(focus({ victim: null }))
    const fills = setOf(all, 'fillStyle')
    expect(fills[0]).toBe('plate-fill')
    expect(setOf(all, 'strokeStyle')).toContain('plate-text')
    // Le camp tient dans la pastille, jamais dans le fond de la plaque.
    expect(fills.indexOf('killer-color')).toBeGreaterThan(0)
  })

  it('le tueur : pastille de camp, icône de l’arme (déjà teintée), nom ; sans icône chargée, pas d’image', () => {
    const avec = plates(focus({ victim: null }))
    const images = ops(avec.ops, 'drawImage')
    expect(images).toHaveLength(1)
    expect(images[0].args[0]).toBe(ICON)
    expect(setOf(avec.ops, 'fillStyle')).toContain('killer-color')
    const sans = plates(focus({ victim: null }), { weaponIcon: null })
    expect(ops(sans.ops, 'drawImage')).toHaveLength(0)
  })

  it('la victime : croix fine à la couleur de son camp et nom atténué, sans arme', () => {
    const { ops: all } = plates(focus({ killer: null }))
    expect(setOf(all, 'strokeStyle')).toContain('victim-color')
    expect(setOf(all, 'lineWidth')).toContain(1.2)
    expect(ops(all, 'drawImage')).toHaveLength(0)
    const alphas = setOf(all, 'globalAlpha') as number[]
    expect(alphas).toContain(0.62)
    // La plaque de la victime est à 80 % (fond à 97 % de cela).
    expect(alphas.some((a) => Math.abs(a - 0.8 * 0.97) < 1e-9)).toBe(true)
  })

  it('se posent SOUS le pion (le texte descend) et restent presque droites (rayon 2)', () => {
    const { layout } = laid(focus({ victim: null }))
    const [p] = layout.plates
    expect(p.rect.y).toBeGreaterThan(100) // le tueur est à y = 100 sur la toile
    expect(p.rect.h).toBe(18)
    const { ops: all } = plates(focus({ victim: null }))
    // Le tracé d'une plaque : un rectangle de rayon 2 (roundRect ou quatre arcs).
    const tracé = ops(all, 'roundRect').length > 0 ? ops(all, 'roundRect')[0].args[4] : null
    if (tracé !== null) expect(tracé).toBe(2)
  })

  it('un acteur sans nom n’a pas de plaque (aucun nom inventé)', () => {
    const { ops: all } = plates(focus({ killer: actor({ name: null }), victim: null }))
    expect(ops(all, 'fillText')).toHaveLength(0)
    expect(ops(all, 'drawImage')).toHaveLength(0)
  })

  it('un acteur hors cadre n’a pas de plaque', () => {
    const { ops: all } = plates(focus({ killer: actor({ pos: { x: 9_999, y: 0 } }), victim: null }))
    expect(ops(all, 'fillText')).toHaveLength(0)
  })

  it('apparaît par une échelle qui part de 0,6 (invisible) et finit à 1', () => {
    const debut = plates(focus({ victim: null }), { elapsedMs: 0 })
    const fin = plates(focus({ victim: null }))
    expect((setOf(debut.ops, 'globalAlpha') as number[])[0]).toBe(0)
    expect((setOf(fin.ops, 'globalAlpha') as number[])[0]).toBe(1)
    expect(ops(debut.ops, 'scale')[0].args).toEqual([0.6, 0.6])
    expect(ops(fin.ops, 'scale')[0].args).toEqual([1, 1])
  })

  it('un contexte reste propre : état restitué', () => {
    const r = plates(focus())
    expect(ops(r.ops, 'save').length).toBe(ops(r.ops, 'restore').length)
  })

  it('les deux plaques ne se recouvrent pas, même pour deux acteurs superposés', () => {
    const empile = focus({ killer: actor({ name: 'Tueur', pos: { x: 50, y: 50 } }), victim: actor({ name: 'Victime', pos: { x: 50, y: 50 } }) })
    const { layout } = laid(empile)
    const [a, b] = layout.plates.map((p) => p.rect)
    const overlap = a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
    expect(overlap).toBe(false)
  })
})

describe('focusSource', () => {
  it('rend les acteurs de la carte, et réserve la place de l’arme quand le fil en nomme une', () => {
    const src = focusSource(focus(), VIEW, 1)
    expect(src?.actors.map((a) => a.role)).toEqual(['killer', 'victim'])
    expect(src?.weaponSlot).toBe(true)
    expect(focusSource(focus({ weapon: { imageUrl: '', tinted: false } }), VIEW, 1)?.weaponSlot).toBe(false)
  })

  it('rend null sans mise en valeur ou sans acteur dans le cadre', () => {
    expect(focusSource(null, VIEW, 1)).toBeNull()
    expect(focusSource(focus({ killer: null, victim: actor({ pos: { x: 9_999, y: 0 } }) }), VIEW, 1)).toBeNull()
  })
})

describe('sans mise en valeur', () => {
  it('rien ne se peint', () => {
    const a = veil(null)
    expect(a.ops).toHaveLength(0)
    const b = plates(null)
    expect(b.ops).toHaveLength(0)
  })
})
