/**
 * Tests — LE COIN DES LÉGENDES POSÉES SUR LE PLAN : en bas par défaut, en haut dès que le bas porte le fil des éliminations
 * ou la barre de lecture du Cinéma.
 */
import { describe, expect, it } from 'vitest'

import { forecastLegendOffsetPx, HEAT_LEGEND_BAND_PX, legendCornerOf } from './legendCorner'

describe('legendCornerOf', () => {
  it('rien dans le coin bas : la légende s’y pose', () => {
    expect(legendCornerOf({ planFeedShown: false, barOverlay: false })).toBe('bas')
  })

  it('le fil des éliminations posé sur le plan : la légende passe en haut', () => {
    expect(legendCornerOf({ planFeedShown: true, barOverlay: false })).toBe('haut')
  })

  it('la barre de lecture posée sur le plan (Cinéma) : la légende passe en haut', () => {
    expect(legendCornerOf({ planFeedShown: false, barOverlay: true })).toBe('haut')
  })
})

describe('forecastLegendOffsetPx', () => {
  it('la légende de la chaleur est affichée : la probabilité de réapparition s’écarte de sa place ; sinon, aucun écart', () => {
    expect(forecastLegendOffsetPx(true)).toBe(HEAT_LEGEND_BAND_PX)
    expect(forecastLegendOffsetPx(false)).toBe(0)
  })
})
