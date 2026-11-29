/**
 * Tests — cardGabarit : les cotes de la fiche en trois formes, valeur pour valeur.
 *
 * Si une cote change, la fixation DOM de la fiche casse — ce test dit LAQUELLE, sans lire le HTML. L'encadré
 * « Éliminé » du bloc « À l'instant » a sa hauteur dans `COTES_BLOC_INSTANT`.
 */
import { describe, expect, it } from 'vitest'

import {
  COTES_BLOC_INSTANT,
  COTES_KIT,
  COTES_RANGEE,
  COTES_RANGEE_GRANDE_EQUIPE,
  GABARIT_FICHE,
  LARGEUR_KIT_PX,
} from './cardGabarit'

describe('cardGabarit', () => {
  it('les trois formes ont la largeur minimale et la hauteur de la maquette : 274 × 47, 128 × 65, 84 × 39', () => {
    expect([GABARIT_FICHE.ligne.minW, GABARIT_FICHE.ligne.heightPx]).toEqual([274, 47])
    expect([GABARIT_FICHE.tuile.minW, GABARIT_FICHE.tuile.heightPx]).toEqual([128, 65])
    expect([GABARIT_FICHE.mini.minW, GABARIT_FICHE.mini.heightPx]).toEqual([84, 39])
  })

  it('les cellules d’équipement tiennent sur 95 px : cinq cellules et quatre écarts de 3', () => {
    expect(LARGEUR_KIT_PX).toBe(95)
    expect(COTES_KIT.mainW).toBe(25)
    expect(COTES_KIT.grenadeW + COTES_KIT.equipementW).toBe(36)
  })

  it('la marge à droite des boutons d’action est celle de la marge à gauche de la fiche, sur les trois formes', () => {
    for (const g of Object.values(GABARIT_FICHE)) {
      expect(g.actionsMarginPx).toBeGreaterThanOrEqual(6)
      expect(g.actionsMarginPx).toBe(g.padLeft)
      expect(g.actionsColW).toBe(g.actionBtnPx + g.actionsMarginPx)
    }
  })

  it('le bouclier est plus épais que la santé, sur les trois formes ; la zone des barres les contient', () => {
    for (const g of Object.values(GABARIT_FICHE)) {
      expect(g.shieldPx).toBeGreaterThan(g.healthPx)
      expect(g.shieldPx + 2 + g.healthPx).toBeLessThanOrEqual(g.barsPx)
    }
  })

  it('la rangée du Cinéma lit les largeurs minimales de la tuile et de la mini', () => {
    expect(COTES_RANGEE.ficheMinW).toBe(GABARIT_FICHE.tuile.minW)
    expect(COTES_RANGEE_GRANDE_EQUIPE.ficheMinW).toBe(GABARIT_FICHE.mini.minW)
  })

  it('l’encadré « Éliminé » du bloc « À l’instant » tient sur un corps de 35, cote propre au bloc', () => {
    expect(COTES_BLOC_INSTANT.corpsEliminePx).toBe(35)
  })

  it('les gabarits et les cotes sont gelés : une cote ne se corrige pas à la volée dans un composant', () => {
    for (const g of Object.values(GABARIT_FICHE)) expect(Object.isFrozen(g)).toBe(true)
    expect(Object.isFrozen(GABARIT_FICHE)).toBe(true)
    expect(Object.isFrozen(COTES_KIT)).toBe(true)
    expect(Object.isFrozen(COTES_BLOC_INSTANT)).toBe(true)
  })
})
