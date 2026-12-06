/**
 * settingsMigration.test.ts — LA REPRISE DES PRÉFÉRENCES D'AVANT, ancien état -> nouvel état : valeurs absentes,
 * invalides, clé du préréglage, idempotence. Les clés des réglages ne changent pas de nom : seul ce qui change de
 * sens est repris (les traces des vies que le préréglage allumait d'office, le groupe « Vies » qui ne se replie plus, le filtre
 * unique du fil devenu des cases, les réglages retirés).
 */
import { beforeEach, describe, expect, it } from 'vitest'

import { migrateReplayPreferences, PREFS_VERSION_KEY } from './settingsMigration'
import { persistViewsState, readPinnedSettings, readViewsState, persistPinnedSettings, PINS_KEY, VIEWS_KEY, VIEW_ACTIVE_KEY, VIEW_DEFAULT_KEY } from './settingsStore'
import { EMPTY_VIEWS, saveView, setDefaultView } from './savedViews'
import { DEFAULT_PINS } from './quickAccess'
import { factoryValues } from './settingsTable'
import { snapshotValues } from './viewPresets'

const get = (k: string) => window.localStorage.getItem(k)
const set = (k: string, v: string) => window.localStorage.setItem(k, v)

/** Les treize calques d'avant les vies, à l'état que le préréglage d'avant leur donnait. */
const LAYERS = ['aim', 'trail', 'zones', 'weapon-pads', 'ground-weapons', 'vehicles', 'placements', 'dropped-placements', 'mode-objectives', 'flag-carries', 'vip-crown', 'skull-carrier', 'bomb-carrier']
function layers(on: readonly string[]) {
  for (const l of LAYERS) set(`replay-show-${l}`, String(on.includes(l)))
}
const COMBAT_ON = ['aim', 'trail', 'vehicles', 'mode-objectives', 'flag-carries', 'vip-crown', 'skull-carrier', 'bomb-carrier']

beforeEach(() => window.localStorage.clear())

describe('les traces des vies que le préréglage allumait d’office', () => {
  it('Combat retenu et treize calques encore à Combat : morts et tueurs sont écrits, pas les apparitions', () => {
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBe('true')
    expect(get('replay-show-killers')).toBe('true')
    expect(get('replay-show-spawns')).toBeNull()
  })

  it('Déplacements retenu : les apparitions seules', () => {
    set(VIEW_ACTIVE_KEY, 'deplacements')
    layers(['trail', 'zones'])
    migrateReplayPreferences()
    expect(get('replay-show-spawns')).toBe('true')
    expect(get('replay-show-deaths')).toBeNull()
  })

  it('Complet et Objectif n’allumaient aucune trace : rien n’est écrit', () => {
    set(VIEW_ACTIVE_KEY, 'complet')
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBeNull()
    window.localStorage.clear()
    set(VIEW_ACTIVE_KEY, 'objectif')
    layers(['trail', 'zones', 'mode-objectives', 'flag-carries', 'vip-crown', 'skull-carrier', 'bomb-carrier'])
    migrateReplayPreferences()
    expect(get('replay-show-killers')).toBeNull()
  })

  it('un calque changé depuis le choix du préréglage : la vue n’est plus la sienne, rien n’est écrit', () => {
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    set('replay-show-aim', 'false')
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBeNull()
  })

  it('une trace déjà écrite par le lecteur n’est jamais réécrite', () => {
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    set('replay-show-deaths', 'false')
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBe('false')
    expect(get('replay-show-killers')).toBe('true')
  })

  it('une clé de préréglage absente, inconnue ou « personnalise » : rien n’est écrit', () => {
    for (const raw of [null, 'inconnu', 'personnalise', '']) {
      window.localStorage.clear()
      if (raw !== null) set(VIEW_ACTIVE_KEY, raw)
      layers(COMBAT_ON)
      migrateReplayPreferences()
      expect(get('replay-show-deaths')).toBeNull()
    }
  })

  it('une valeur de calque invalide se lit comme éteinte, comme partout dans les préférences', () => {
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    set('replay-show-vehicles', 'peut-etre')
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBeNull()
  })
})

describe('le groupe « Vies » ne se replie plus', () => {
  it('l’ancienne clé de son état est effacée', () => {
    set('replay-lives-group-open', 'true')
    migrateReplayPreferences()
    expect(get('replay-lives-group-open')).toBeNull()
  })
})

describe('le filtre unique du fil devient des cases à cocher', () => {
  const cases = () => ['kills', 'objectives', 'pickups', 'vehicles', 'medals', 'assists'].map((c) => get(`replay-feed-cat-${c}`))

  it('aucun filtre retenu : rien n’est écrit, toutes les cases restent cochées par défaut', () => {
    migrateReplayPreferences()
    expect(cases()).toEqual([null, null, null, null, null, null])
  })

  it('« Tout » laisse toutes les cases cochées, et l’ancienne clé disparaît', () => {
    set('replay-feed-filter', 'tout')
    migrateReplayPreferences()
    expect(cases()).toEqual(['true', 'true', 'true', 'true', 'true', 'true'])
    expect(get('replay-feed-filter')).toBeNull()
  })

  it.each([
    ['kills', ['true', 'false', 'false', 'false', 'false', 'false']],
    ['objectives', ['false', 'true', 'false', 'false', 'false', 'false']],
    ['pickups', ['false', 'false', 'true', 'false', 'false', 'false']],
    ['vehicles', ['false', 'false', 'false', 'true', 'false', 'false']],
    ['medals', ['false', 'false', 'false', 'false', 'true', 'false']],
    ['assists', ['false', 'false', 'false', 'false', 'false', 'true']],
    ['replies', ['false', 'false', 'false', 'false', 'false', 'false']],
  ])('une famille isolée (%s) ne laisse cochée que sa case, et l’ancienne clé disparaît', (filter, expected) => {
    set('replay-feed-filter', filter)
    migrateReplayPreferences()
    expect(cases()).toEqual(expected)
    expect(get('replay-feed-filter')).toBeNull()
  })

  it('« Répliques » ne touche pas à « Lignes dans le fil », qui est l’autre nom de la case Répliques', () => {
    set('replay-feed-filter', 'replies')
    migrateReplayPreferences()
    expect(get('replay-show-chatter-feed')).toBeNull()
  })

  it('ne réécrit jamais une case déjà posée', () => {
    set('replay-feed-filter', 'kills')
    set('replay-feed-cat-pickups', 'true')
    migrateReplayPreferences()
    expect(get('replay-feed-cat-pickups')).toBe('true')
    expect(get('replay-feed-cat-vehicles')).toBe('false')
  })

  it('une valeur que l’ancien filtre n’a jamais portée est ignorée, et sa clé effacée', () => {
    set('replay-feed-filter', 'inconnu')
    migrateReplayPreferences()
    expect(cases()).toEqual([null, null, null, null, null, null])
    expect(get('replay-feed-filter')).toBeNull()
  })

  it('un navigateur déjà repris par la version 2 est repris aussi, sans rejouer les traces des vies', () => {
    set(PREFS_VERSION_KEY, '2')
    set('replay-feed-filter', 'objectives')
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    migrateReplayPreferences()
    expect(get('replay-feed-cat-objectives')).toBe('true')
    expect(get('replay-feed-cat-kills')).toBe('false')
    expect(get('replay-show-deaths')).toBeNull()
    expect(get(PREFS_VERSION_KEY)).toBe('4')
  })
})

describe('les réglages retirés', () => {
  it('perdent leur clé : familles de répliques, fréquence et objets non identifiés', () => {
    for (const key of [
      'replay-chatter-family-enemy', 'replay-chatter-family-shields', 'replay-chatter-family-squad-down',
      'replay-chatter-family-praise', 'replay-chatter-family-other', 'replay-chatter-frequency', 'replay-show-unnamed-placements',
    ]) set(key, 'false')
    set('replay-show-aim', 'false')
    migrateReplayPreferences()
    expect(window.localStorage.length).toBe(2)
    expect(get('replay-show-aim')).toBe('false')
    expect(get(PREFS_VERSION_KEY)).toBe('4')
  })

  it('une vue enregistrée qui les porte est lue sans erreur : le réglage retiré est ignoré, l’ancien filtre se lit en cases', () => {
    set(VIEWS_KEY, JSON.stringify([{
      id: 'v1', name: 'Ancienne', mode: null,
      values: { aim: false, famEnemy: false, chatterFreq: 'rare', placeUnnamed: true, volume: 0.3, feedFilter: 'medals' },
    }]))
    const [view] = readViewsState().views
    expect(view.name).toBe('Ancienne')
    expect(view.values).toEqual({
      aim: false, feedKills: false, feedObjectives: false, feedPickups: false, feedVehicles: false, feedMedals: true, feedAssists: false,
    })
  })

  it('une vue enregistrée qui ne porte que des réglages retirés reste une vue valide', () => {
    set(VIEWS_KEY, JSON.stringify([{ id: 'v2', name: 'Vide', mode: null, values: { famEnemy: false, volume: 1, thinBar: true } }]))
    expect(readViewsState().views).toEqual([{ id: 'v2', name: 'Vide', mode: null, values: {} }])
  })

  it('une épingle qui porte un réglage retiré est écartée, sans erreur', () => {
    set(PINS_KEY, JSON.stringify(['aim', 'famEnemy', 'placeUnnamed', 'volume', 'feedFilter', 'chatterFreq', 'zones']))
    expect(readPinnedSettings()).toEqual(['aim', 'zones'])
  })
})

describe('les clés sans lecteur', () => {
  it('sont effacées : traits du relief par fond, plan des murs, barre fine', () => {
    set('replay-relief-lines.plan', 'true')
    set('replay-relief-lines.relief', 'false')
    set('replay-show-wall-plan', 'false')
    set('replay-thin-bar-full-frame', 'false')
    set('replay-show-aim', 'false')
    migrateReplayPreferences()
    expect(window.localStorage.length).toBe(2)
    expect(get('replay-show-aim')).toBe('false')
  })

  it('un navigateur déjà repris par la version 3 les perd aussi, sans rejouer les traces des vies', () => {
    set(PREFS_VERSION_KEY, '3')
    set('replay-relief-lines.plan', 'true')
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    migrateReplayPreferences()
    expect(get('replay-relief-lines.plan')).toBeNull()
    expect(get('replay-show-deaths')).toBeNull()
    expect(get(PREFS_VERSION_KEY)).toBe('4')
  })
})

describe('la reprise est idempotente', () => {
  it('écrit sa marque de version, et ne touche plus à rien ensuite', () => {
    set(VIEW_ACTIVE_KEY, 'combat')
    layers(COMBAT_ON)
    migrateReplayPreferences()
    expect(get(PREFS_VERSION_KEY)).toBe('4')
    // Le lecteur éteint les morts : un second passage ne les rallume pas.
    set('replay-show-deaths', 'false')
    set('replay-lives-group-open', 'true')
    migrateReplayPreferences()
    expect(get('replay-show-deaths')).toBe('false')
    expect(get('replay-lives-group-open')).toBe('true')
  })

  it('sur un navigateur neuf : ne crée que sa marque', () => {
    migrateReplayPreferences()
    expect(window.localStorage.length).toBe(1)
    expect(get(PREFS_VERSION_KEY)).toBe('4')
  })

  it('la clé du préréglage reste lue telle quelle par la mémoire des vues', () => {
    set(VIEW_ACTIVE_KEY, 'objectif')
    migrateReplayPreferences()
    expect(readViewsState().activeId).toBe('objectif')
  })
})

describe('la mémoire des vues', () => {
  it('relit ce qu’elle a retenu : vues, vue d’ouverture, vue active', () => {
    const r = saveView(EMPTY_VIEWS, 'Ma vue', snapshotValues(factoryValues()), 'v1')
    if (!r.ok) throw new Error('attendu : ok')
    persistViewsState(setDefaultView(r.state, 'v1'))
    const back = readViewsState()
    expect(back.views.map((v) => v.name)).toEqual(['Ma vue'])
    expect(back.defaultId).toBe('v1')
    expect(back.activeId).toBe('v1')
  })

  it('une vue active ou d’ouverture qui n’existe plus retombe sur Complet et sur « dernière vue »', () => {
    set(VIEW_ACTIVE_KEY, 'v-disparue')
    set(VIEW_DEFAULT_KEY, 'v-disparue')
    expect(readViewsState()).toEqual({ views: [], defaultId: null, activeId: 'complet' })
  })

  it('un JSON illisible ou étranger donne aucune vue', () => {
    set(VIEWS_KEY, '{pas du json')
    expect(readViewsState().views).toEqual([])
    set(VIEWS_KEY, '{"a":1}')
    expect(readViewsState().views).toEqual([])
  })

  it('les épingles : usine sans choix, relues et validées avec un choix, un JSON illisible donne l’usine', () => {
    expect(readPinnedSettings()).toEqual(DEFAULT_PINS)
    persistPinnedSettings(['zones', 'vehicles'])
    expect(readPinnedSettings()).toEqual(['zones', 'vehicles'])
    persistPinnedSettings([])
    expect(readPinnedSettings()).toEqual([])
    set(PINS_KEY, '[[')
    expect(readPinnedSettings()).toEqual(DEFAULT_PINS)
  })
})
