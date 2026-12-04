/**
 * padCapabilityNames.test.ts — le nom du grappin, du répulseur et du propulseur dans le fil « Armes et bonus » et l'infobulle des
 * socles, quand le rejeu n'a pas le bloc des noms d'équipement (`abilityLabels`).
 */
import { describe, expect, it } from 'vitest'

import { REPLAY_TEXT } from '../i18n/i18n'
import { padNameFor } from './useReplayWeaponPads'

describe('padNameFor — le grappin, le répulseur et le propulseur', () => {
  it('se nomment dans chaque langue même sans le bloc des noms d’équipement', () => {
    expect(padNameFor('grapple', undefined, REPLAY_TEXT.fr, 'fr')).toBe('Grappin')
    expect(padNameFor('repulsor', undefined, REPLAY_TEXT.fr, 'fr')).toBe('Répulseur')
    expect(padNameFor('grapple', undefined, REPLAY_TEXT.en, 'en')).toBe('Grappleshot')
    expect(padNameFor('repulsor', undefined, REPLAY_TEXT.en, 'en')).toBe('Repulsor')
  })

  it('le propulseur se nomme aussi, avec le nom du manifeste du titre', () => {
    expect(padNameFor('thruster', undefined, REPLAY_TEXT.fr, 'fr')).toBe('Propulseur')
    expect(padNameFor('thruster', undefined, REPLAY_TEXT.en, 'en')).toBe('Thruster')
  })

  it('le nom du document prime sur le repli quand le bloc existe', () => {
    const abilityLabels = { '6': { fr: 'répulseur du film', en: 'film repulsor', family: 'repulsor' } }
    expect(padNameFor('repulsor', undefined, REPLAY_TEXT.fr, 'fr', abilityLabels as never)).toBe('répulseur du film')
  })

  it('le grappin porte le nom que la colonne des tractions lui donne déjà', () => {
    for (const locale of ['fr', 'en'] as const) {
      expect(padNameFor('grapple', undefined, REPLAY_TEXT[locale], locale)).toBe(REPLAY_TEXT[locale].equipmentUsage.groupGrapple)
    }
  })

  it('une famille qu’aucune table ne nomme garde son identifiant', () => {
    expect(padNameFor('famille_inconnue', undefined, REPLAY_TEXT.fr, 'fr')).toBe('famille_inconnue')
  })
})
