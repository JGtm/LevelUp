import { describe, expect, it } from 'vitest'

import { HIGH_DENSITY, MEDIUM_DENSITY, simulate, type SimulationReport, type SimulationShape } from '../test/writingsSimulation'
import { layoutWritings } from './writingsLayout'
import { createPlacementMemory } from './writingsPlacement'

/**
 * LA MISE EN PAGE SUR DES PIONS QUI BOUGENT. 24 joueurs de 1 px par image, plusieurs centaines d'images, trois bulles qui se
 * relaient : ce que l'œil verrait. Un test à entrées identiques ne voit pas ces défauts (une bulle qui saute d'un côté à
 * l'autre, un nom qui clignote en foule dense) ; ils n'apparaissent qu'avec du mouvement.
 *
 * Mesuré avant la règle d'hystérésis, mêmes pions et même tirage : en densité forte 214 changements de place dont 21 pour un seul
 * écrit, 865 clignotements de moins de 10 images et 1 505 passages masqué/affiché ; en densité moyenne 84, 13, 162 et 186.
 * Avec elle : 70 changements (au plus 9 pour un écrit), aucun clignotement de moins de 5 images, une centaine de passages.
 */
function run(shape: SimulationShape, seed = 7): SimulationReport {
  const memory = createPlacementMemory()
  return simulate(shape, (input) => layoutWritings(input, memory), seed)
}

describe('layoutWritings — pions mobiles', () => {
  for (const [label, shape, bounds] of [
    ['densité moyenne', MEDIUM_DENSITY, { changes: 70, worst: 12, transitions: 80 }],
    ['densité forte', HIGH_DENSITY, { changes: 90, worst: 12, transitions: 140 }],
  ] as const) {
    describe(label, () => {
      const r = run(shape)

      it('aucun écrit n’en recouvre un autre ni un pion, sur toutes les images', () => {
        expect(r.collisions).toBe(0)
      })

      it('aucun nom ne clignote : masqué-affiché-masqué ou complet-abrégé-complet en moins de 5 images', () => {
        expect(r.flickers).toBe(0)
        expect(r.shortestSwing).toBeGreaterThanOrEqual(5)
      })

      it('les noms changent d’état rarement : peu de passages masqué/affiché sur toute la simulation', () => {
        expect(r.nameTransitions).toBeLessThanOrEqual(bounds.transitions)
      })

      it('une bulle ne change de place que quand la sienne se ferme : peu de changements par bulle, et au total', () => {
        expect(r.worstPlaceChanges).toBeLessThanOrEqual(bounds.worst)
        expect(r.placeChanges).toBeLessThanOrEqual(bounds.changes)
      })

      it('le coût reste borné : quelques centaines d’essais de place par image, au pire', () => {
        expect(r.worstFrameEvaluated).toBeLessThanOrEqual(400)
        expect(r.evaluated / r.frames).toBeLessThanOrEqual(260)
      })
    })
  }

  it('la simulation est déterministe : deux passes donnent les mêmes compteurs', () => {
    expect(run(MEDIUM_DENSITY)).toEqual(run(MEDIUM_DENSITY))
  })

  it('la règle tient sur d’autres tirages de pions', () => {
    for (const seed of [3, 11, 29]) {
      const r = run(HIGH_DENSITY, seed)
      expect(r.collisions).toBe(0)
      expect(r.flickers).toBe(0)
      expect(r.worstPlaceChanges).toBeLessThanOrEqual(14)
    }
  })
})
