import { describe, expect, it } from 'vitest'

import { inputOf, overlapsOf, SCENES, type Scene } from '../test/writingsScenarios'
import { layoutWritings } from './writingsLayout'
import { createPlacementMemory, type PlacementMemory } from './writingsPlacement'

/**
 * LE COÛT DU PLACEMENT, BORNÉ. Il tourne à chaque image dessinée : sur une grande bataille (24 pions, trois bulles,
 * un frag mis en valeur) il doit rester un petit nombre d'essais, et chaque essai ne doit allouer aucun objet.
 *
 * Le décompte d'essais est la borne qui ne dépend pas de la machine ; le temps moyen n'est qu'un garde-fou large.
 */
const bataille = SCENES.find((s) => s.id === 'bataille') as Scene

describe('layoutWritings — le coût sur 24 pions', () => {
  const built = inputOf(bataille, { width: 900, height: 560, zoom: 2, rot: 0, k: 1, all: false })

  it('la grande bataille porte bien 24 pions, 3 bulles, 2 plaques et 22 noms', () => {
    expect(built.input.pawns).toHaveLength(24)
    expect(built.input.bubbles).toHaveLength(3)
    expect(built.input.actors).toHaveLength(2)
    expect(built.input.names).toHaveLength(22)
  })

  it('essaie au plus quelques centaines de places à froid, et moins avec la mémoire des places', () => {
    const memory: PlacementMemory = createPlacementMemory()
    const cold = layoutWritings(built.input, memory).evaluated
    const warm = layoutWritings(built.input, memory).evaluated
    // 2 plaques x 25 places, 3 bulles x 25, 22 noms x 2 variantes x 9 : le pire cas, avant toute mémoire.
    expect(cold).toBeLessThanOrEqual(2 * 25 + 3 * 25 + 22 * 2 * 9)
    expect(warm).toBeLessThanOrEqual(cold)
  })

  it('une réapparition en cours (puce, étiquette, trois zones) et deux flèches de bord ne changent pas l’ordre de grandeur', () => {
    const repa = SCENES.find((s) => s.id === 'reapparition') as Scene
    const dense = { ...repa, pawns: [...repa.pawns, ...bataille.pawns.slice(0, 18).map((p) => ({ ...p, id: `x${p.id}`, x: p.x - 8, y: p.y + 2 }))] }
    const b = inputOf(dense, { width: 900, height: 560, zoom: 2, rot: 0, k: 1, all: false })
    const memory: PlacementMemory = createPlacementMemory()
    const cold = layoutWritings(b.input, memory).evaluated
    const warm = layoutWritings(b.input, memory).evaluated
    // 2 plaques et 8 libellés à 3 crans de 9 places, 23 noms de 2 variantes, 2 bulles : bornés par essai, jamais par image.
    expect(cold).toBeLessThanOrEqual(2 * 25 + 8 * 25 + 2 * 25 + 23 * 2 * 9)
    expect(warm).toBeLessThanOrEqual(cold)
    const runs = 300
    const t0 = performance.now()
    for (let i = 0; i < runs; i++) layoutWritings(b.input, memory)
    expect((performance.now() - t0) / runs).toBeLessThan(5)
    expect(overlapsOf(b, layoutWritings(b.input, memory)).collisions).toBe(0)
  })

  it('reste sous quelques millisecondes par image en moyenne', () => {
    const memory: PlacementMemory = createPlacementMemory()
    layoutWritings(built.input, memory)
    const runs = 300
    const t0 = performance.now()
    for (let i = 0; i < runs; i++) layoutWritings(built.input, memory)
    const perFrameMs = (performance.now() - t0) / runs
    expect(perFrameMs).toBeLessThan(5)
  })

  it('la mémoire des places reste bornée même sur des milliers de clés', () => {
    const memory: PlacementMemory = createPlacementMemory()
    for (let i = 0; i < 2000; i++) {
      const input = { ...built.input, names: built.input.names.map((n) => ({ ...n, key: `${n.key}:${i}` })) }
      layoutWritings({ ...input, bubbles: [], actors: [] }, memory)
    }
    expect(memory.spots.size).toBeLessThanOrEqual(512)
    expect(memory.names.size).toBeLessThanOrEqual(512)
  })
})
