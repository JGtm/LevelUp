/**
 * chatterSettings.test.ts — LES RÉGLAGES DES RÉPLIQUES dans la table des réglages : où ils sont rangés, ce qu'ils valent à
 * l'ouverture, ce que les préréglages en font, quand le match les propose (ou les grise), et le lien à leur état. Quatre
 * interrupteurs : bulles, icône de voix, lignes dans le fil, voix. Ni choix de familles ni fréquence. Logique pure.
 */
import { describe, expect, it, vi } from 'vitest'

import { CHATTER_FILM, CHATTER_FILM_SILENT, FULL_FILM, makeSettingsContext } from '../test/settingsContextFixtures'
import { availability, isProposed, masterState, pinStatus } from './settingsAvailability'
import { bindSettings, type BindingInput } from './settingsBinding'
import { settingText } from './settingsText'
import { DEFAULT_PINS, isPinnable } from './quickAccess'
import { defsOfRubric, factoryValues, PRESET_COVERED, SETTING_IDS, type SettingId } from './settingsTable'
import { changedFrom, presetValues, writesToReach } from './viewPresets'

const CHATTER_IDS = ['chatterBubbles', 'chatterIcon', 'chatterFeed', 'chatterVoice'] as const

describe('les réglages des répliques dans la table', () => {
  it('forment une rubrique à part de quatre interrupteurs, dans l’ordre de la maquette', () => {
    expect(defsOfRubric('repliques').map((d) => d.id)).toEqual([...CHATTER_IDS])
    expect(defsOfRubric('joueurs').some((d) => d.id.startsWith('chatter'))).toBe(false)
    expect(defsOfRubric('son').some((d) => d.id.startsWith('chatter'))).toBe(false)
  })

  it('ne portent ni choix de familles ni fréquence : ces réglages n’existent plus', () => {
    for (const retired of ['famEnemy', 'famShields', 'famSquadDown', 'famPraise', 'famOther', 'chatterFreq']) {
      expect(SETTING_IDS as readonly string[]).not.toContain(retired)
    }
  })

  it('sont tous allumés à l’ouverture, et tous épinglables', () => {
    const v = factoryValues()
    for (const id of CHATTER_IDS) {
      expect(v[id]).toBe(true)
      expect(isPinnable(id)).toBe(true)
    }
  })

  it('les bulles de répliques sont épinglées d’usine', () => {
    expect(DEFAULT_PINS).toEqual(['aim', 'trail', 'heatmap', 'planFeed', 'chatterBubbles'])
  })

  it('un libellé fr et en pour chaque réglage', () => {
    for (const locale of ['fr', 'en'] as const) {
      for (const id of CHATTER_IDS) expect(settingText(locale, id).label).not.toBe('')
    }
  })
})

describe('ce que le match propose', () => {
  it('un film sans réplique n’en propose aucun réglage', () => {
    const c = makeSettingsContext({ film: FULL_FILM })
    for (const id of CHATTER_IDS) expect(isProposed(id, c)).toBe(false)
  })

  it('un film avec des répliques propose les quatre ; l’icône et la voix demandent une voix', () => {
    const c = makeSettingsContext({ film: CHATTER_FILM })
    for (const id of CHATTER_IDS) expect(isProposed(id, c)).toBe(true)
  })

  it('sans voix dans la langue, ni l’icône ni la voix ne se proposent : les bulles et le fil restent proposés', () => {
    const c = makeSettingsContext({ film: CHATTER_FILM_SILENT })
    expect(isProposed('chatterIcon', c)).toBe(false)
    expect(isProposed('chatterVoice', c)).toBe(false)
    for (const id of ['chatterBubbles', 'chatterFeed'] as const) expect(isProposed(id, c)).toBe(true)
  })

  it('la voix demande aussi un son à régler', () => {
    const c = makeSettingsContext({ film: CHATTER_FILM, soundAvailable: false })
    expect(isProposed('chatterVoice', c)).toBe(false)
  })

  it('un réglage sans objet reste à sa place, grisé, avec sa raison', () => {
    const sans = makeSettingsContext({ film: FULL_FILM })
    expect(availability('chatterBubbles', sans, factoryValues())).toEqual({ active: false, reason: { code: 'chatter' } })
    expect(availability('chatterIcon', sans, factoryValues()).reason?.code).toBe('chatter')
    const muet = makeSettingsContext({ film: CHATTER_FILM_SILENT })
    expect(availability('chatterVoice', muet, factoryValues()).reason?.code).toBe('voice')
    const sansSon = makeSettingsContext({ film: CHATTER_FILM, soundAvailable: false })
    expect(availability('chatterVoice', sansSon, factoryValues()).reason?.code).toBe('sound')
  })

  it('la ligne épinglée d’un match sans réplique reste atteignable mais grisée, avec sa raison', () => {
    const c = makeSettingsContext({ film: FULL_FILM })
    expect(pinStatus('chatterBubbles', c)).toEqual({ enabled: false, reason: 'match' })
  })

  it('compte les répliques dans le « N sur M » de leur rubrique, et les grisées n’y comptent pas', () => {
    const plein = masterState('repliques', makeSettingsContext({ film: CHATTER_FILM }), factoryValues())
    expect(plein).toEqual({ on: 4, total: 4, state: 'all' })
    const muet = masterState('repliques', makeSettingsContext({ film: CHATTER_FILM_SILENT }), factoryValues())
    expect(muet.total).toBe(2)
    expect(masterState('repliques', makeSettingsContext({ film: FULL_FILM }), factoryValues()).total).toBe(0)
  })
})

describe('les préréglages et les répliques', () => {
  const c = makeSettingsContext({ film: CHATTER_FILM })

  it('les quatre interrupteurs de répliques sont couverts par les préréglages', () => {
    for (const id of CHATTER_IDS) expect(PRESET_COVERED).toContain(id)
  })

  it('Complet allume tout, comme l’état d’ouverture', () => {
    expect(changedFrom(presetValues('complet'), factoryValues(), c)).toEqual([])
  })

  it('Combat, Déplacements : aucune réplique (ni bulle, ni icône, ni fil, ni voix)', () => {
    for (const preset of ['combat', 'deplacements'] as const) {
      const p = presetValues(preset)
      for (const id of CHATTER_IDS) expect(p[id]).toBe(false)
    }
  })

  it('Objectif montre les répliques : bulles, icône, lignes du fil et voix', () => {
    const p = presetValues('objectif')
    for (const id of CHATTER_IDS) expect(p[id]).toBe(true)
  })

  it('un préréglage n’écrit pas un réglage que le match ne propose pas (film sans réplique)', () => {
    const sans = makeSettingsContext({ film: FULL_FILM })
    const ecrits = writesToReach(presetValues('combat'), factoryValues(), sans).map(([id]) => id)
    for (const id of CHATTER_IDS) expect(ecrits).not.toContain(id)
  })
})

describe('le lien aux états des réglages', () => {
  function binding() {
    const toggleCategory = vi.fn()
    const toggleBubbles = vi.fn()
    const toggleFeed = vi.fn()
    const input = {
      settings: {
        showBubbles: true, toggleBubbles, showIcon: false, toggleIcon: vi.fn(), showFeed: true, toggleFeed,
      },
      relief: { selected: 'plan', lines: { show: true, onToggle: vi.fn() }, floor: { cut: null, follow: { on: false, onToggle: vi.fn() }, selectAll: vi.fn(), setHeight: vi.fn() } },
      orientation: { retained: null, setTurns: vi.fn() },
      sound: { on: false, volume: 0.7, toggle: vi.fn(), setVolume: vi.fn(), categories: { weapon: true, grenade: true, melee: true, equipment: true, objective: true, voice: false }, toggleCategory },
      feedCats: { cats: { kills: true, objectives: true, pickups: true, vehicles: true, medals: true, assists: true, replies: true }, toggle: vi.fn(), setMany: vi.fn() },
      heatMode: 'presence',
      followedKnown: true,
    } as unknown as BindingInput
    return { b: bindSettings(input), toggleBubbles, toggleFeed, toggleCategory }
  }

  it('lit chaque réglage dans son état', () => {
    const { b } = binding()
    expect(b.values).toMatchObject({ chatterBubbles: true, chatterIcon: false, chatterFeed: true, chatterVoice: false })
  })

  it('n’écrit un interrupteur que si la valeur voulue diffère', () => {
    const { b, toggleBubbles } = binding()
    b.set('chatterBubbles', true)
    expect(toggleBubbles).not.toHaveBeenCalled()
    b.set('chatterBubbles', false)
    expect(toggleBubbles).toHaveBeenCalledTimes(1)
  })

  it('écrit les lignes du fil par la même case que « Répliques » du fil, et la voix par la catégorie « voix » du son', () => {
    const { b, toggleFeed, toggleCategory } = binding()
    b.set('chatterFeed', false)
    expect(toggleFeed).toHaveBeenCalledTimes(1)
    b.set('chatterVoice', true)
    expect(toggleCategory).toHaveBeenCalledWith('voice')
  })

  it('aucun réglage de répliques hors de ces quatre n’est lu', () => {
    const { b } = binding()
    const ids = (Object.keys(b.values) as SettingId[]).filter((id) => id.toLowerCase().includes('chatter'))
    expect(ids.sort()).toEqual([...CHATTER_IDS].sort())
  })
})
