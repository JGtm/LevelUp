/**
 * Tests — overlaysOfView (ce que la carte pose par-dessus elle, et sa place, selon la vue).
 *
 * La commande de zoom et la probabilité de réapparition sont des cadres de la carte 2D : en vue 3D ils recouvriraient le
 * bas de la scène. La décision se prend ici, une fois ; la 2D garde les deux, n'a pas de mini-carte et ne décale pas le fil.
 */
import { describe, expect, it } from 'vitest'

import { COTES_MINIMAP, minimapSidePx, planFeedOffsetPx } from './stageOverlayLayout'
import { overlaysOfView } from './viewOverlays'

describe('overlaysOfView', () => {
  it('la 2D garde la commande de zoom et la probabilité de réapparition, sans mini-carte ni décalage du fil', () => {
    for (const h of [360, 720, 1100]) {
      expect(overlaysOfView(false, h)).toEqual({ zoomControl: true, respawnForecast: true, minimapSidePx: null, minimapBottomPx: COTES_MINIMAP.margePx, planFeedOffsetPx: 0 })
    }
  })

  it('la scène 3D à l’écran retire les deux cadres et pose la mini-carte carrée de la règle de place', () => {
    const o = overlaysOfView(true, 450)
    expect(o.zoomControl).toBe(false)
    expect(o.respawnForecast).toBe(false)
    expect(o.minimapSidePx).toBe(minimapSidePx(450))
    expect(o.planFeedOffsetPx).toBe(planFeedOffsetPx(450, minimapSidePx(450)))
  })

  it('une grande boîte (plein écran) pose la mini-carte au plafond, une petite au plancher', () => {
    expect(overlaysOfView(true, 1080, 57).minimapSidePx).toBe(COTES_MINIMAP.maxPx)
    expect(overlaysOfView(true, 340).minimapSidePx).toBe(COTES_MINIMAP.minPx)
  })

  it('la barre de lecture posée sur le bas (Cinéma) relève la mini-carte de sa hauteur, sans changer son côté', () => {
    const sansBarre = overlaysOfView(true, 1024)
    const avecBarre = overlaysOfView(true, 1024, 57)
    expect(avecBarre.minimapSidePx).toBe(sansBarre.minimapSidePx)
    expect(avecBarre.minimapBottomPx).toBe(COTES_MINIMAP.margePx + 57)
    expect(sansBarre.minimapBottomPx).toBe(COTES_MINIMAP.margePx)
  })

  it('la barre de lecture décale le fil en 2D quand la boîte est trop basse pour qu il la dégage', () => {
    expect(overlaysOfView(false, 220, 77).planFeedOffsetPx).toBeLessThan(0)
    expect(overlaysOfView(false, 900, 77).planFeedOffsetPx).toBe(0)
  })
})
