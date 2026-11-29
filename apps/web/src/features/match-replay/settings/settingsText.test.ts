/**
 * settingsText.test.ts — LES TEXTES DES RÉGLAGES : chaque infobulle tient en UNE phrase courte, dans chaque langue, pour un
 * réglage comme pour chaque option d'un choix ; chaque raison d'un réglage grisé aussi ; aucun réglage sans libellé. Logique
 * pure.
 */
import { describe, expect, it } from 'vitest'

import { REPLAY_TEXT } from '../i18n/i18n'
import { makeSettingsContext } from '../test/settingsContextFixtures'
import type { ReasonCode } from './settingsAvailability'
import { choiceText, reasonText, settingText } from './settingsText'
import { SETTING_DEFS } from './settingsTable'

const LOCALES = ['fr', 'en'] as const
/** La longueur au-delà de laquelle une phrase n'est plus « courte » : celle de la plus longue qu'on s'autorise. */
const MAX_LENGTH = 110

/** Une phrase : un seul point final, aucun autre point suivi d'une espace ni retour à la ligne. */
function isOneSentence(text: string): boolean {
  return text.length > 0 && text.length <= MAX_LENGTH && !/[.!?…]\s/.test(text) && !text.includes('\n')
}

describe('les infobulles des réglages', () => {
  it.each(LOCALES)('(%s) chaque réglage a un libellé, et son infobulle, quand il en a une, tient en une phrase courte', (locale) => {
    for (const def of SETTING_DEFS) {
      const { label, hint } = settingText(locale, def.id)
      expect(label, def.id).not.toBe('')
      if (hint !== '') expect(isOneSentence(hint), `${def.id} : « ${hint} »`).toBe(true)
    }
  })

  it.each(LOCALES)('(%s) chaque option d’un choix tient en une phrase courte, le fond Relief avec la part du maillage compris', (locale) => {
    for (const def of SETTING_DEFS) {
      for (const option of def.options ?? []) {
        const { label, hint } = choiceText(locale, def.id, option, 46)
        expect(label, `${def.id}/${option}`).not.toBe('')
        if (hint !== '') expect(isOneSentence(hint), `${def.id}/${option} : « ${hint} »`).toBe(true)
      }
    }
  })

  it('l’infobulle du Relief dit la part du maillage en une phrase, ou la phrase simple quand elle est inconnue', () => {
    expect(choiceText('fr', 'bg', 'relief', 46).hint).toContain('46 % tiré du maillage')
    expect(choiceText('fr', 'bg', 'relief', null).hint).toBe('Le terrain vu de dessus, ombré depuis le haut à gauche de l’écran.')
    expect(choiceText('en', 'bg', 'relief', 46).hint).toContain('46% taken from the navigation mesh')
  })

  it('aucune des anciennes infobulles à rallonge ne subsiste : visée, équipements posés, véhicules', () => {
    expect(settingText('fr', 'aim').hint).toBe('Le cône de regard de chaque joueur.')
    expect(settingText('fr', 'placements').hint.length).toBeLessThanOrEqual(MAX_LENGTH)
    expect(settingText('fr', 'vehicles').hint).toBe('Les véhicules, leur trajet et leur occupant.')
    expect(settingText('en', 'shotFx').hint).toBe('A muzzle flash on every shot that lands.')
  })
})

describe('les raisons d’un réglage grisé', () => {
  const CODES = Object.keys(REPLAY_TEXT.fr.settings.reasons).filter((k) => k !== 'parentFmt') as Exclude<ReasonCode, 'parent'>[]

  it.each(LOCALES)('(%s) chaque raison tient en une phrase courte, et les deux langues portent les mêmes raisons', (locale) => {
    const reasons = REPLAY_TEXT[locale].settings.reasons
    for (const code of CODES) expect(isOneSentence(reasons[code]), `${code} : « ${reasons[code]} »`).toBe(true)
    expect(Object.keys(reasons).sort()).toEqual(Object.keys(REPLAY_TEXT.fr.settings.reasons).sort())
  })

  it('une mère éteinte se nomme avec son libellé, dans la langue de la page', () => {
    const c = makeSettingsContext()
    expect(reasonText('fr', { code: 'parent', parent: 'heatmap' }, c)).toBe('Allumez « Carte de chaleur » d’abord.')
    expect(reasonText('en', { code: 'parent', parent: 'heatmap' }, c)).toBe('Turn on “Heat map” first.')
  })

  it('la probabilité refusée dit la phrase du serveur quand il en donne une, la phrase générale sinon', () => {
    const refus = makeSettingsContext({ film: { ...makeSettingsContext().film, respawnForecast: false, respawnForecastRefusal: 'Pas assez de matchs.' } })
    expect(reasonText('fr', { code: 'forecast' }, refus)).toBe('Pas assez de matchs.')
    expect(reasonText('fr', { code: 'forecast' }, makeSettingsContext())).toBe('Pas de probabilité de réapparition pour ce match.')
  })
})
