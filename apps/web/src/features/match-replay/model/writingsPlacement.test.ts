import { describe, expect, it } from 'vitest'

import { layoutWritings, type LayoutInput } from './writingsLayout'
import {
  createPlacementMemory,
  ORDER_BUBBLE,
  placeSlot,
  RETURN_FRAMES,
  type Box,
  type PlaceState,
  type PlacementMemory,
  type Slot,
} from './writingsPlacement'

/**
 * LA STABILITÉ D'UN ÉCRIT QUI SUIT UN PION : une place libre est gardée à n'importe quel cran, et un retour vers une place
 * meilleure n'a lieu qu'après `RETURN_FRAMES` images consécutives où elle est libre.
 */
const SLOT: Slot = {
  key: 'b:x', ax: 300, ay: 300, w: 80, h: 22, gap: 12, diagMin: 8, margin: 6, sep: 3, canOmit: true, maxShift: Infinity,
  order: ORDER_BUBBLE, rings: 3,
}

/** Une image : la mémoire avance d'un cran, l'écrit se place contre ces zones interdites. */
function frame(memory: PlacementMemory, obstacles: Box[], slot: Slot = SLOT) {
  memory.tick++
  const st: PlaceState = { width: 600, height: 600, k: 1, placed: [], obstacles, memory, evaluated: 0 }
  const res = placeSlot(slot, st)
  return res ? `${res.dir}${res.ring}` : null
}

/** Un mur qui interdit tout le premier cran autour de l'ancre : l'écrit doit aller plus loin. */
const RING_ZERO_BLOCKED: Box[] = [{ x: 200, y: 262, w: 200, h: 76 }]

describe('placeSlot — une place libre est gardée à n’importe quel cran', () => {
  it('une place du cran 1 est reprise d’une image à l’autre, même quand une meilleure se libère', () => {
    const memory = createPlacementMemory()
    const first = frame(memory, RING_ZERO_BLOCKED)
    expect(first).not.toBeNull()
    expect(Number(first?.slice(-1))).toBeGreaterThanOrEqual(1)
    // Le mur disparaît : la place du cran 0 est libre, mais la place retenue l'est aussi.
    for (let i = 0; i < RETURN_FRAMES - 2; i++) expect(frame(memory, [])).toBe(first)
  })

  it('le retour vers la meilleure place se fait après RETURN_FRAMES images consécutives, pas avant', () => {
    const memory = createPlacementMemory()
    const first = frame(memory, RING_ZERO_BLOCKED)
    const seen: (string | null)[] = []
    for (let i = 0; i < RETURN_FRAMES + 2; i++) seen.push(frame(memory, []))
    const back = seen.findIndex((p) => p !== first)
    expect(back).toBe(RETURN_FRAMES - 1)
    expect(seen[back]).toBe('A0')
  })

  it('une meilleure place qui se libère puis se referme ne fait jamais battre l’écrit', () => {
    const memory = createPlacementMemory()
    const first = frame(memory, RING_ZERO_BLOCKED)
    // 20 images libres, une occupée, et ainsi de suite : la série n'atteint jamais RETURN_FRAMES.
    for (let round = 0; round < 6; round++) {
      for (let i = 0; i < RETURN_FRAMES - 10; i++) expect(frame(memory, [])).toBe(first)
      expect(frame(memory, RING_ZERO_BLOCKED)).toBe(first)
    }
  })

  it('la place retenue qui se ferme est quittée tout de suite, vers la première place libre', () => {
    const memory = createPlacementMemory()
    expect(frame(memory, [])).toBe('A0')
    // Le pion croise un voisin : la place du dessus est prise, l'écrit passe dessous sans attendre.
    const above: Box[] = [{ x: 260, y: 250, w: 100, h: 40 }]
    expect(frame(memory, above)).toBe('B0')
  })

  it('une mémoire périmée (écrit absent depuis longtemps) est oubliée', () => {
    const memory = createPlacementMemory()
    frame(memory, RING_ZERO_BLOCKED)
    memory.tick += 40 // le joueur est mort, l'écrit a disparu
    expect(frame(memory, [])).toBe('A0')
  })

  it('un essai à blanc (`probe`) ne lit ni n’écrit la mémoire', () => {
    const memory = createPlacementMemory()
    const st: PlaceState = { width: 600, height: 600, k: 1, placed: [], obstacles: [], memory, evaluated: 0 }
    expect(placeSlot(SLOT, st, true)).not.toBeNull()
    expect(memory.spots.size).toBe(0)
  })
})

describe('layoutWritings — l’état d’un nom : dégradation tout de suite, retour après RETURN_FRAMES images', () => {
  const name = { key: 's1', slot: 1, x: 300, y: 300, gap: 8, widths: [140, 50] }
  /** Un obstacle sous le pion qui interdit la variante complète (large) sans gêner l'abrégée. */
  const NARROW: Box[] = [{ x: 150, y: 290, w: 90, h: 40 }, { x: 360, y: 290, w: 90, h: 40 }, { x: 150, y: 250, w: 300, h: 40 }]
  const input = (fixed: Box[]): LayoutInput => ({
    width: 600, height: 600, k: 1, fixed, pawns: [{ x: 300, y: 300, edge: 5, slot: 1 }], actors: [], bubbles: [], labels: [], names: [name],
  })
  const variantOf = (memory: PlacementMemory, fixed: Box[]) => layoutWritings(input(fixed), memory).names[0]?.variant ?? -1

  it('un nom qui n’a plus de place s’abrège aussitôt, puis ne revient complet qu’après RETURN_FRAMES images', () => {
    const memory = createPlacementMemory()
    expect(variantOf(memory, [])).toBe(0)
    expect(variantOf(memory, NARROW)).toBe(1)
    const seen: number[] = []
    for (let i = 0; i < RETURN_FRAMES + 2; i++) seen.push(variantOf(memory, []))
    const back = seen.indexOf(0)
    expect(back).toBeGreaterThanOrEqual(RETURN_FRAMES - 1)
    expect(seen.slice(0, back).every((v) => v === 1)).toBe(true)
  })

  it('un nom masqué ne revient qu’après RETURN_FRAMES images, un état à la fois (masqué, abrégé, complet)', () => {
    const memory = createPlacementMemory()
    const BLOCK: Box[] = [{ x: 100, y: 200, w: 400, h: 200 }]
    variantOf(memory, [])
    expect(variantOf(memory, BLOCK)).toBe(-1)
    const states: number[] = []
    for (let i = 0; i < 3 * RETURN_FRAMES; i++) states.push(variantOf(memory, []))
    expect(states[0]).toBe(-1)
    expect(states[RETURN_FRAMES - 2]).toBe(-1)
    expect(states.indexOf(1)).toBeGreaterThanOrEqual(RETURN_FRAMES - 1)
    expect(states.indexOf(0)).toBeGreaterThanOrEqual(2 * RETURN_FRAMES - 2)
    expect(states[states.length - 1]).toBe(0)
  })

  it('une place qui clignote (libre une image sur deux) ne fait jamais revenir le nom', () => {
    const memory = createPlacementMemory()
    variantOf(memory, [])
    variantOf(memory, NARROW)
    for (let i = 0; i < 4 * RETURN_FRAMES; i++) {
      expect(variantOf(memory, i % 2 === 0 ? [] : NARROW)).toBe(1)
    }
  })

  it('un nom qu’on ne revoit pas depuis longtemps repart de l’état complet', () => {
    const memory = createPlacementMemory()
    variantOf(memory, [])
    variantOf(memory, NARROW)
    memory.tick += 40
    expect(variantOf(memory, [])).toBe(0)
  })
})
