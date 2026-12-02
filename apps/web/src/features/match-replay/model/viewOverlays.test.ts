/**
 * Tests — overlaysOfView (ce que la carte pose par-dessus elle, et sa place, selon la vue).
 *
 * La commande de zoom et la probabilité de réapparition sont des cadres de la carte 2D : en vue 3D ils recouvriraient le
 * bas de la scène. La décision se prend ici, une fois ; la 2D garde les deux, n'a pas de mini-carte et ne décale pas le fil.
 */
import { describe, expect, it } from 'vitest'

import { minimapSidePx, planFeedOffsetPx } from './stageOverlayLayout'
import { overlaysOfView } from './viewOverlays'

describe('overlaysOfView', () => {
  it('la 2D garde la commande de zoom et la probabilité de réapparition, sans mini-carte ni décalage du fil', () => {
    for (const h of [360, 720, 1100]) {
      expect(overlaysOfView(false, h)).toEqual({ zoomControl: true, respawnForecast: true, minimapSidePx: null, planFeedOffsetPx: 0 })
    }
  })

  it('la scène 3D à l’écran retire les deux cadres et pose la mini-carte carrée de la règle de place', () => {
    const o = overlaysOfView(true, 450)
    expect(o.zoomControl).toBe(false)
    expect(o.respawnForecast).toBe(false)
    expect(o.minimapSidePx).toBe(minimapSidePx(450))
    expect(o.planFeedOffsetPx).toBe(planFeedOffsetPx(450, minimapSidePx(450)))
  })
})
