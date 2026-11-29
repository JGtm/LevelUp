import { describe, expect, it } from 'vitest'

import { layoutWritings, type LayoutInput } from './writingsLayout'
import {
  createPlacementMemory,
  ORDER_BUBBLE,
  placeSlot,
  CALM_DRAWS,
  MAX_PENALTY,
  RETURN_DRAWS,
  type Box,
  type PlaceState,
  type PlacementMemory,
  type Slot,
} from './writingsPlacement'

/**
 * LA STABILITÉ D'UN ÉCRIT QUI SUIT UN PION : une place libre est gardée à n'importe quel cran, et un retour vers une place
 * meilleure n'a lieu qu'après `RETURN_DRAWS` images consécutives où elle est libre.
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
    for (let i = 0; i < RETURN_DRAWS - 2; i++) expect(frame(memory, [])).toBe(first)
  })

  it('le retour vers la meilleure place se fait après RETURN_DRAWS images consécutives, pas avant', () => {
    const memory = createPlacementMemory()
    const first = frame(memory, RING_ZERO_BLOCKED)
    const seen: (string | null)[] = []
    for (let i = 0; i < RETURN_DRAWS + 2; i++) seen.push(frame(memory, []))
    const back = seen.findIndex((p) => p !== first)
    expect(back).toBe(RETURN_DRAWS - 1)
    expect(seen[back]).toBe('A0')
  })

  it('une meilleure place qui se libère puis se referme ne fait jamais battre l’écrit', () => {
    const memory = createPlacementMemory()
    const first = frame(memory, RING_ZERO_BLOCKED)
    // 20 images libres, une occupée, et ainsi de suite : la série n'atteint jamais RETURN_DRAWS.
    for (let round = 0; round < 6; round++) {
      for (let i = 0; i < RETURN_DRAWS - 10; i++) expect(frame(memory, [])).toBe(first)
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

describe('layoutWritings — l’état d’un nom : dégradation tout de suite, retour après un délai', () => {
  const name = { key: 's1', slot: 1, x: 300, y: 300, gap: 8, widths: [140, 50] }
  /** Un obstacle sous le pion qui interdit la variante complète (large) sans gêner l'abrégée. */
  const NARROW: Box[] = [{ x: 150, y: 290, w: 90, h: 40 }, { x: 360, y: 290, w: 90, h: 40 }, { x: 150, y: 250, w: 300, h: 40 }]
  const input = (fixed: Box[]): LayoutInput => ({
    width: 600, height: 600, k: 1, fixed, pawns: [{ x: 300, y: 300, edge: 5, slot: 1 }], actors: [], bubbles: [], labels: [], names: [name],
  })
  const variantOf = (memory: PlacementMemory, fixed: Box[]) => layoutWritings(input(fixed), memory).names[0]?.variant ?? -1

  /** Après une dégradation de force, le retour attend RETURN_DRAWS de plus par dégradation récente (ici une). */
  const WAIT = 2 * RETURN_DRAWS

  it('un nom qui n’a plus de place s’abrège aussitôt, puis ne revient complet qu’après le délai de retour', () => {
    const memory = createPlacementMemory()
    expect(variantOf(memory, [])).toBe(0)
    expect(variantOf(memory, NARROW)).toBe(1)
    const seen: number[] = []
    for (let i = 0; i < WAIT + 5; i++) seen.push(variantOf(memory, []))
    const back = seen.indexOf(0)
    expect(back).toBe(WAIT - 1)
    expect(seen.slice(0, back).every((v) => v === 1)).toBe(true)
  })

  it('un nom masqué ne revient qu’après le délai, un état à la fois (masqué, abrégé, complet)', () => {
    const memory = createPlacementMemory()
    const BLOCK: Box[] = [{ x: 100, y: 200, w: 400, h: 200 }]
    variantOf(memory, [])
    expect(variantOf(memory, BLOCK)).toBe(-1)
    const states: number[] = []
    for (let i = 0; i < 3 * WAIT; i++) states.push(variantOf(memory, []))
    expect(states.slice(0, WAIT - 1).every((v) => v === -1)).toBe(true)
    expect(states.indexOf(1)).toBe(WAIT - 1)
    expect(states.indexOf(0)).toBeGreaterThanOrEqual(2 * WAIT - 2)
    expect(states[states.length - 1]).toBe(0)
  })

  it('le délai de retour s’allonge à chaque dégradation récente, au plus MAX_PENALTY fois, puis retombe après le calme', () => {
    const memory = createPlacementMemory()
    variantOf(memory, [])
    const wait = () => {
      let n = 0
      while (variantOf(memory, []) !== 0 && n < 10 * RETURN_DRAWS) n++
      return n + 1
    }
    const waits: number[] = []
    for (let round = 0; round < MAX_PENALTY + 2; round++) {
      variantOf(memory, NARROW)
      waits.push(wait())
    }
    waits.forEach((w, i) => expect(w).toBe((1 + Math.min(MAX_PENALTY, i + 1)) * RETURN_DRAWS)) // 60, 90, 90, 90 : plafonné
    // Un long calme (plein état, sans dégradation) ramène le délai de base.
    for (let i = 0; i < CALM_DRAWS * (MAX_PENALTY + 1); i++) variantOf(memory, [])
    variantOf(memory, NARROW)
    expect(wait()).toBe(2 * RETURN_DRAWS)
  })

  it('une place qui clignote (libre une image sur deux) ne fait jamais revenir le nom', () => {
    const memory = createPlacementMemory()
    variantOf(memory, [])
    variantOf(memory, NARROW)
    for (let i = 0; i < 4 * RETURN_DRAWS; i++) {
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
