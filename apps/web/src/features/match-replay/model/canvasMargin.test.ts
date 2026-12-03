/**
 * Tests — LA LARGEUR DE LA TOILE : la colonne mesurée contient la zone du plan ET ses deux marges (et le liseré
 * du cadre au Cinéma) ; la toile n'a droit qu'à la largeur de la zone, sans quoi elle dépasse à droite (sous la
 * colonne des équipes).
 */
import { describe, expect, it } from 'vitest'

import { CANVAS_MARGIN_PX, canvasWidthOf } from './canvasMargin'

describe('canvasWidthOf', () => {
  it('Standard : retranche la marge des deux côtés à la largeur mesurée de la colonne', () => {
    expect(CANVAS_MARGIN_PX).toBe(12)
    expect(canvasWidthOf(1009, 'in-block')).toBe(985)
    expect(canvasWidthOf(1200, 'in-block')).toBe(1176)
  })

  it('Cinéma : retranche aussi le liseré du cadre arrondi', () => {
    expect(canvasWidthOf(1406, 'overlay')).toBe(1380)
  })

  it('0 reste 0 (pas encore mesuré) ; une colonne plus étroite que les marges ne donne jamais une largeur négative', () => {
    expect(canvasWidthOf(0, 'in-block')).toBe(0)
    expect(canvasWidthOf(20, 'overlay')).toBe(0)
  })
})
