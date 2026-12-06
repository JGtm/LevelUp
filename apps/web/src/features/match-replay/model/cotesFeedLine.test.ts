/**
 * Tests — les cotes de la ligne du fil : le gabarit de colonnes en découle, et les classes de rangée
 * (`feedRow.ts`, écrites en valeurs arbitraires) disent la même hauteur et le même écart.
 */
import { describe, expect, it } from 'vitest'

import { armeColumnPx, COTES_LIGNE_FIL, medailleColumnPx } from './cotesFeedLine'
import { FEED_GRID_BUTTON, FEED_GRID_ROW, FEED_ROW } from './feedRow'

describe('armeColumnPx et medailleColumnPx', () => {
  it('la colonne de l’arme grandit d’une marque (pictogramme et écart) à la fois', () => {
    const { arme, medailles } = COTES_LIGNE_FIL
    expect(armeColumnPx(0)).toBe(arme.largeurPx)
    expect(armeColumnPx(2)).toBe(arme.largeurPx + 2 * (arme.marquesEcartPx + medailles.pictoPx))
  })

  it('la colonne des médailles : deux pictogrammes au plus, puis la place du « +N »', () => {
    const m = COTES_LIGNE_FIL.medailles
    expect(medailleColumnPx(1)).toBe(m.pictoPx)
    expect(medailleColumnPx(2)).toBe(2 * m.pictoPx + m.ecartPx)
    expect(medailleColumnPx(5)).toBe(2 * m.pictoPx + m.ecartPx + m.ecartPx + m.resteLargeurPx)
  })

  it('la colonne des médailles loge la pastille de texte d’une médaille sans visuel, et un « +N » à deux chiffres', () => {
    const m = COTES_LIGNE_FIL.medailles
    expect(medailleColumnPx(1, true)).toBe(m.texteMaxPx + m.textePastillePx)
    expect(medailleColumnPx(12, true)).toBe(2 * (m.texteMaxPx + m.textePastillePx) + 2 * m.ecartPx + m.resteLargeurPx)
    // Deux chiffres au corps du « +N » : environ 0,6 corps par signe ou chiffre.
    expect(m.resteLargeurPx).toBeGreaterThanOrEqual(Math.ceil(3 * 0.6 * m.tailleResteDemiPx))
  })
})

describe('les classes de rangée disent les cotes', () => {
  const { hauteurPx, ecartPx } = COTES_LIGNE_FIL

  it.each([
    ['FEED_ROW', FEED_ROW, `gap-[${ecartPx}px]`],
    ['FEED_GRID_ROW', FEED_GRID_ROW, `gap-x-[${ecartPx}px]`],
    ['FEED_GRID_BUTTON', FEED_GRID_BUTTON, `gap-x-[${ecartPx}px]`],
  ])('%s : hauteur et écart', (_nom, classes, ecart) => {
    expect(classes.split(' ')).toContain(`h-[${hauteurPx}px]`)
    expect(classes.split(' ')).toContain(ecart)
  })

  it('aucune rangée ne porte de bordure ni de fond au repos', () => {
    for (const classes of [FEED_ROW, FEED_GRID_ROW]) {
      expect(classes).not.toMatch(/\bborder|\bbg-|replay-feed-row/)
    }
  })
})
