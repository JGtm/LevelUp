/**
 * Tests — reliefPlan.logic : ce que la légende du plan dit des calques que la coupe par étage laisse entiers.
 */
import { describe, expect, it } from 'vitest'

import { getTacticalText } from './i18n'
import { calquesSansHauteur, noteSansHauteur } from './reliefPlan.logic'

const TOUT_AFFICHE = { chaleur: true, murs: true, tueurs: true, coequipiers: true }

describe('calquesSansHauteur', () => {
  it('sans coupe (« Tout »), aucun calque n’est à nommer', () => {
    expect(calquesSansHauteur(null, TOUT_AFFICHE)).toEqual([])
  })

  it('avec une coupe, chaque calque affiché qui ne porte pas la hauteur est nommé, dans l’ordre', () => {
    expect(calquesSansHauteur(2.2, TOUT_AFFICHE)).toEqual(['chaleur', 'murs', 'tueurs', 'coequipiers'])
  })

  it('un calque absent de l’écran n’est pas nommé', () => {
    expect(calquesSansHauteur(0, { chaleur: true, murs: false, tueurs: false, coequipiers: false })).toEqual(['chaleur'])
  })

  it('la coupe « Bas » (0) est une coupe : ce n’est pas « Tout »', () => {
    expect(calquesSansHauteur(0, TOUT_AFFICHE)).toHaveLength(4)
  })

  it('rien d’affiché, rien à dire', () => {
    expect(calquesSansHauteur(2.2, { chaleur: false, murs: false, tueurs: false, coequipiers: false })).toEqual([])
  })
})

describe('noteSansHauteur : une seule phrase, les calques en liste', () => {
  it('en français', () => {
    expect(noteSansHauteur(getTacticalText('fr'), ['chaleur', 'tueurs', 'coequipiers'])).toBe(
      'Ces calques ne portent pas la hauteur et restent affichés sur tous les étages : Chaleur, Tueurs et victimes, Coéquipiers et trajets.',
    )
  })

  it('en anglais', () => {
    expect(noteSansHauteur(getTacticalText('en'), ['chaleur'])).toBe(
      'These layers carry no height and stay shown on every floor: Heat.',
    )
  })

  it('aucun calque à nommer : pas d’infobulle', () => {
    expect(noteSansHauteur(getTacticalText('fr'), [])).toBeNull()
  })

  it('chaque calque a son nom, distinct', () => {
    const t = getTacticalText('fr')
    const note = noteSansHauteur(t, ['chaleur', 'murs', 'tueurs', 'coequipiers'])!
    const noms = note.slice(note.indexOf(' : ') + 3, -1).split(', ')
    expect(new Set(noms).size).toBe(4)
  })
})
