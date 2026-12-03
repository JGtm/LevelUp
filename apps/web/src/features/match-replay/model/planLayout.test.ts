/**
 * Tests — LA MISE EN PAGE DU PLAN. La largeur de la toile : la colonne mesurée contient la zone du plan ET ses deux marges (et le
 * liseré du cadre au Cinéma) ; la toile n'a droit qu'à la largeur de la zone, sans quoi elle dépasse à droite (sous la colonne des
 * équipes). Le coin des légendes : en bas par défaut, en haut dès que le bas porte le fil des éliminations ou la barre du Cinéma.
 */
import { describe, expect, it } from 'vitest'

import { CANVAS_MARGIN_PX, canvasWidthOf, forecastLegendOffsetPx, HEAT_LEGEND_BAND_PX, legendCornerOf } from './planLayout'

describe('canvasWidthOf', () => {
  it('Standard : retranche la marge des deux côtés à la largeur mesurée de la colonne', () => {
    expect(CANVAS_MARGIN_PX).toBe(12)
    expect(canvasWidthOf(1009, 'standard')).toBe(985)
    expect(canvasWidthOf(1200, 'standard')).toBe(1176)
  })

  it('Cinéma : retranche aussi le liseré du cadre arrondi', () => {
    expect(canvasWidthOf(1406, 'cinema')).toBe(1380)
  })

  it('0 reste 0 (pas encore mesuré) ; une colonne plus étroite que les marges ne donne jamais une largeur négative', () => {
    expect(canvasWidthOf(0, 'standard')).toBe(0)
    expect(canvasWidthOf(20, 'cinema')).toBe(0)
  })
})

describe('legendCornerOf', () => {
  it('rien dans le coin bas : la légende s’y pose', () => {
    expect(legendCornerOf(false, 'standard')).toBe('bas')
  })

  it('le fil des éliminations posé sur le plan : la légende passe en haut', () => {
    expect(legendCornerOf(true, 'standard')).toBe('haut')
  })

  it('la barre de lecture posée sur le plan (Cinéma) : la légende passe en haut', () => {
    expect(legendCornerOf(false, 'cinema')).toBe('haut')
  })
})

describe('forecastLegendOffsetPx', () => {
  it('la légende de la chaleur est affichée : la probabilité de réapparition s’écarte de sa place ; sinon, aucun écart', () => {
    expect(forecastLegendOffsetPx(true)).toBe(HEAT_LEGEND_BAND_PX)
    expect(forecastLegendOffsetPx(false)).toBe(0)
  })
})
