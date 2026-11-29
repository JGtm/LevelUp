import { describe, expect, it } from 'vitest'

import { recordingContext } from '../test/recordingContext'
import { BATTLE_PAWNS } from '../test/writingsScenarios'
import { markerOuterEdge } from './markerOutline'
import type { NameDraw } from './replayLabels'
import { drawWrittenNames, solveWritings, writingsOf, type BubbleSource, type FocusSource } from './writingBoard'

const FRAME = { width: 600, height: 400, k: 1 }

function setup() {
  const rec = recordingContext({ charWidth: 6 })
  const board = writingsOf(rec.ctx)
  board.begin()
  return { ...rec, board }
}

const name = (key: string, slot: number, x: number, y: number, over: Partial<NameDraw> = {}): NameDraw => ({
  key, slot, x, y, edge: 5.1, text: `Joueur ${key}`, color: 'camp', stroke: 'contour', k: 1, ...over,
})

const bubble = (slot: number, x: number, y: number, over: Partial<BubbleSource> = {}): BubbleSource => ({
  key: `x${slot}`, slot, x, y, color: 'camp', alpha: 1, ageMs: 100, text: 'Je m’en occupe.', voice: false, withIcon: true, ...over,
})

const focusOf = (a: { x: number; y: number; slot: number | null }, b?: { x: number; y: number; slot: number | null }): FocusSource => ({
  weaponSlot: true,
  actors: [
    { id: 'killer', role: 'killer', slot: a.slot, x: a.x, y: a.y, color: 'k', name: 'Tueur' },
    ...(b ? [{ id: 'victim', role: 'victim' as const, slot: b.slot, x: b.x, y: b.y, color: 'v', name: 'Victime' }] : []),
  ],
})

describe('la planche des écrits', () => {
  it('une planche par contexte, la même à chaque appel', () => {
    const { ctx } = setup()
    expect(writingsOf(ctx)).toBe(writingsOf(ctx))
    expect(writingsOf(recordingContext().ctx)).not.toBe(writingsOf(ctx))
  })

  it('une nouvelle image oublie les dépôts mais garde la mémoire des places', () => {
    const { board, ctx } = setup()
    board.markPawn({ slot: 1, x: 100, y: 100, edge: 5.1 })
    board.addName(name('a', 1, 100, 100))
    solveWritings(ctx, board, FRAME, { bubbles: [], focus: null })
    expect(board.memory.size).toBeGreaterThan(0)
    board.begin()
    expect(board.pawns).toHaveLength(0)
    expect(board.names).toHaveLength(0)
    expect(board.layout).toBeNull()
    expect(board.memory.size).toBeGreaterThan(0)
  })

  it('un nom se pose sous son pion et s’écrit à cette place', () => {
    const { board, ctx, ops } = setup()
    board.markPawn({ slot: 1, x: 100, y: 100, edge: 5.1 })
    board.addName(name('a', 1, 100, 100))
    const layout = solveWritings(ctx, board, FRAME, { bubbles: [], focus: null })
    expect(layout.names).toHaveLength(1)
    expect(layout.names[0].rect.y).toBeGreaterThan(100)
    ops.length = 0
    drawWrittenNames(ctx, layout)
    expect(ops.filter((o) => o.op === 'fillText').map((o) => o.args[0])).toEqual(['Joueur a'])
  })

  it('un nom ne recouvre pas le pion voisin : il prend une autre place', () => {
    const { board, ctx } = setup()
    board.markPawn({ slot: 1, x: 100, y: 100, edge: 5.1 })
    board.markPawn({ slot: 2, x: 100, y: 114, edge: 5.1 }) // juste sous le premier
    board.addName(name('a', 1, 100, 100))
    const layout = solveWritings(ctx, board, FRAME, { bubbles: [], focus: null })
    const r = layout.names[0].rect
    const sous = r.y > 100 && r.x < 100 + 7 && r.x + r.w > 100 - 7 && r.y < 114 + 7
    expect(sous).toBe(false)
  })

  it('celui qui parle garde son nom sous lui : la bulle prend le dessus', () => {
    const { board, ctx } = setup()
    board.markPawn({ slot: 1, x: 300, y: 200, edge: 5.1 })
    board.addName(name('a', 1, 300, 200))
    const layout = solveWritings(ctx, board, FRAME, { bubbles: [bubble(1, 300, 200)], focus: null })
    expect(layout.bubbles).toHaveLength(1)
    expect(layout.names[0].rect.y).toBeGreaterThan(200)
    expect(layout.bubbles[0].rect.y + layout.bubbles[0].rect.h).toBeLessThan(200)
  })

  it('en grande bataille des noms n’ont pas de place et disparaissent', () => {
    const { board, ctx } = setup()
    for (const [i, p] of BATTLE_PAWNS.entries()) {
      const x = 184 + (p.x - 369) * 3
      const y = 150 + (p.y - 210) * 3
      board.markPawn({ slot: i, x, y, edge: 5.1 })
      board.addName(name(`b${i}`, i, x, y, { text: p.name }))
    }
    const layout = solveWritings(ctx, board, { width: 368, height: 300, k: 1 }, { bubbles: [], focus: null })
    expect(layout.names.length).toBeLessThan(24)
    expect(layout.names.length).toBeGreaterThan(0)
  })

  it('les équerres suivent le bord réel du pion déposé : un pion à deux étages a de plus grandes équerres', () => {
    const { board, ctx } = setup()
    board.markPawn({ slot: 1, x: 200, y: 200, edge: markerOuterEdge(2) })
    const layout = solveWritings(ctx, board, FRAME, { bubbles: [], focus: focusOf({ slot: 1, x: 200, y: 200 }) })
    expect(layout.brackets[0].half).toBeCloseTo(markerOuterEdge(2) + 3.5, 6)
    expect(layout.focusActive).toBe(true)
  })

  it('un acteur dont le pion n’est pas déposé garde le bord d’un pion au sol', () => {
    const { board, ctx } = setup()
    const layout = solveWritings(ctx, board, FRAME, { bubbles: [], focus: focusOf({ slot: 9, x: 200, y: 200 }) })
    expect(layout.brackets[0].half).toBe(11)
  })

  it('une plaque ne recouvre ni une bulle ni l’autre plaque, et la bulle passe après', () => {
    const { board, ctx } = setup()
    board.markPawn({ slot: 1, x: 300, y: 200, edge: 5.1 })
    board.markPawn({ slot: 2, x: 305, y: 202, edge: 5.1 })
    const layout = solveWritings(ctx, board, FRAME, {
      bubbles: [bubble(3, 303, 201)],
      focus: focusOf({ slot: 1, x: 300, y: 200 }, { slot: 2, x: 305, y: 202 }),
    })
    const boxes = [...layout.plates.map((p) => p.rect), ...layout.bubbles.map((b) => b.rect)]
    for (let i = 0; i < boxes.length; i++) {
      for (let j = i + 1; j < boxes.length; j++) {
        const a = boxes[i]
        const b = boxes[j]
        expect(a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h).toBe(false)
      }
    }
  })
})

describe('le coût de la planche sur 24 pions', () => {
  function bataille(board: ReturnType<typeof setup>['board'], prefix = '') {
    BATTLE_PAWNS.forEach((p, i) => {
      const x = 300 + (p.x - 369) * 5
      const y = 200 + (p.y - 210) * 5
      board.markPawn({ slot: i, x, y, edge: markerOuterEdge(p.fl) })
      board.addName(name(`b${i}`, i, x, y, { text: prefix + p.name, edge: markerOuterEdge(p.fl) }))
    })
  }
  const sources = {
    bubbles: [bubble(2, 300, 200), bubble(9, 320, 210, { ageMs: 700 }), bubble(17, 280, 190, { ageMs: 1500 })],
    focus: focusOf({ slot: 5, x: 290, y: 205 }, { slot: 14, x: 310, y: 195 }),
  }

  it('mesure chaque texte une fois : l’image suivante ne mesure plus rien', () => {
    const { board, ctx, ops } = setup()
    // Des noms jamais vus par les autres tests : le cache de mesure est celui du module.
    bataille(board, 'Zq')
    solveWritings(ctx, board, FRAME, sources)
    expect(ops.filter((o) => o.op === 'measureText').length).toBeGreaterThan(0)
    ops.length = 0
    board.begin()
    bataille(board, 'Zq')
    solveWritings(ctx, board, FRAME, sources)
    expect(ops.filter((o) => o.op === 'measureText')).toHaveLength(0)
  })

  it('résout une grande bataille en quelques millisecondes par image', () => {
    const { board, ctx } = setup()
    bataille(board)
    solveWritings(ctx, board, FRAME, sources)
    const runs = 200
    const t0 = performance.now()
    for (let i = 0; i < runs; i++) {
      board.begin()
      bataille(board)
      solveWritings(ctx, board, FRAME, sources)
    }
    expect((performance.now() - t0) / runs).toBeLessThan(5)
  })
})
