/**
 * Tests — overlaysOfView (les cadres que la carte pose par-dessus elle, selon la vue).
 *
 * La commande de zoom et la probabilité de réapparition sont des cadres de la carte 2D : en vue 3D ils recouvriraient le
 * bas de la scène. La décision se prend ici, une fois ; la 2D garde les deux.
 */
import { describe, expect, it } from 'vitest'

import { overlaysOfView } from './viewOverlays'

describe('overlaysOfView', () => {
  it('la 2D garde la commande de zoom et la probabilité de réapparition', () => {
    expect(overlaysOfView(false)).toEqual({ zoomControl: true, respawnForecast: true })
  })

  it('la scène 3D à l’écran retire les deux', () => {
    expect(overlaysOfView(true)).toEqual({ zoomControl: false, respawnForecast: false })
  })
})
