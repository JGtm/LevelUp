/**
 * settingsModel.test.ts — LA TABLE DES RÉGLAGES et ce qu'on en déduit : sa cohérence, ce qui est proposé ou
 * grisé selon le match, les interrupteurs maîtres, les préréglages souples (« modifié » déduit sur les seuls
 * réglages proposés) et l'accès rapide. Logique pure, sans rendu.
 */
import { describe, expect, it } from 'vitest'

import { FULL_FILM, makeSettingsContext, SLAYER_FILM } from '../test/settingsContextFixtures'
import {
  availability, isProposed, masterState, masterWrites, matchModeKey, optionsOf, pinStatus,
} from './settingsAvailability'
import {
  defOf, defsOfRubric, factoryValues, PRESET_COVERED, RUBRIC_IDS, SETTING_DEFS, SETTING_IDS,
  type SettingValues,
} from './settingsTable'
import { changedFrom, PRESET_IDS, presetValues, snapshotValues, writesToReach } from './viewPresets'
import { DEFAULT_PINS, PIN_MAX, readPins, togglePin } from './quickAccess'

const FACTORY = factoryValues()
const with_ = (over: Partial<Record<string, unknown>>): SettingValues => ({ ...FACTORY, ...over }) as SettingValues
const FEED_CASES = ['feedKills', 'feedObjectives', 'feedPickups', 'feedVehicles', 'feedMedals', 'feedAssists'] as const

describe('la table des réglages', () => {
  it('porte une ligne par identifiant, sans doublon', () => {
    expect(SETTING_DEFS.map((d) => d.id).sort()).toEqual([...SETTING_IDS].sort())
  })

  it('range chaque réglage dans une rubrique connue, sauf les six cases du fil, que le panneau ne montre pas', () => {
    for (const d of SETTING_DEFS) if (d.rubric !== null) expect(RUBRIC_IDS).toContain(d.rubric)
    expect(SETTING_DEFS.filter((d) => d.rubric === null).map((d) => d.id)).toEqual([...FEED_CASES])
  })

  it('ne rattache une fille qu’à une mère de la table, qui la précède', () => {
    for (const d of SETTING_DEFS) {
      if (!d.parent) continue
      const parent = SETTING_DEFS.findIndex((p) => p.id === d.parent)
      expect(parent).toBeGreaterThanOrEqual(0)
      expect(parent).toBeLessThan(SETTING_DEFS.indexOf(d))
    }
  })

  it('ne propose en choix que des défauts qui sont dans ses options', () => {
    for (const d of SETTING_DEFS) if (d.options) expect(d.options).toContain(d.default)
  })

  it('les interrupteurs hors préréglage, hors maître ou hors accès rapide sont ceux que la maquette désigne', () => {
    const off = (key: 'preset' | 'master' | 'pinnable') => SETTING_DEFS.filter((d) => d.control === 'toggle' && !d[key]).map((d) => d.id)
    expect(off('preset')).toEqual(['floorFollow', 'scoreBar', 'sound'])
    expect(off('master')).toEqual(['floorFollow', 'scoreBar', ...FEED_CASES])
    expect(off('pinnable')).toEqual([
      'floorFollow', 'scoreBar', 'groundSpecial', 'groundStarting', 'placeDropped', 'vip', 'skull', 'bomb',
      'catWeapon', 'catGrenade', 'catMelee', 'catEquip', ...FEED_CASES,
    ])
  })

  it('les préréglages couvrent 37 réglages : les interrupteurs de rubrique sauf l’étage, le son et les réglages partagés, plus les six cases du fil', () => {
    expect(PRESET_COVERED).toHaveLength(37)
    for (const id of FEED_CASES) expect(PRESET_COVERED).toContain(id)
    for (const hors of ['bg', 'orientation', 'floor', 'floorFollow', 'sound', 'colors', 'heatMode', 'heatSpan', 'livesWho', 'livesWhen', 'forecastDraw'] as const) {
      expect(PRESET_COVERED).not.toContain(hors)
    }
  })

  it('les valeurs d’usine sont exactement le préréglage Complet (l’état d’ouverture)', () => {
    expect(changedFrom(presetValues('complet'), FACTORY, makeSettingsContext())).toEqual([])
  })

  it('le panneau compte quarante-trois réglages, onze d’entre eux enfants', () => {
    const shown = SETTING_DEFS.filter((d) => d.rubric !== null)
    expect(shown).toHaveLength(43)
    expect(shown.filter((d) => d.parent !== undefined)).toHaveLength(11)
  })

  it('les réglages retirés ne sont plus dans la table', () => {
    const ids: readonly string[] = SETTING_IDS
    for (const retired of ['feedFilter', 'volume', 'thinBar', 'placeUnnamed', 'reliefLines', 'wallPlan']) expect(ids).not.toContain(retired)
  })
})

describe('ce que le match propose', () => {
  it('un Assassin ne propose ni zones, ni objets, ni objectifs, ni vies ; la visée et la traînée restent', () => {
    const c = makeSettingsContext({ film: SLAYER_FILM })
    for (const id of ['zones', 'weaponPads', 'groundWeapons', 'groundSpecial', 'vehicles', 'placements', 'objectives', 'flags', 'spawns', 'forecast'] as const) {
      expect(isProposed(id, c)).toBe(false)
    }
    expect(isProposed('aim', c)).toBe(true)
    expect(isProposed('trail', c)).toBe(true)
    expect(isProposed('heatmap', c)).toBe(true)
  })

  it('le fil posé sur le plan n’est proposé que là où le cadre le pose', () => {
    expect(isProposed('planFeed', makeSettingsContext({ planFeedAvailable: false }))).toBe(false)
    expect(isProposed('planFeed', makeSettingsContext({ planFeedAvailable: true }))).toBe(true)
    // La barre de score n'existe que dans la scène 3D : grisée en 2D, avec sa phrase.
    expect(isProposed('scoreBar', makeSettingsContext({ scene3dShown: true }))).toBe(true)
    expect(availability('scoreBar', makeSettingsContext({ scene3dShown: false }), factoryValues())).toEqual({ active: false, reason: { code: 'scene3d' } })
  })

  it('le fond ne se propose que s’il y a un choix, l’étage que sur une carte à maillage, le son que si la piste en porte', () => {
    const c = makeSettingsContext({ backgroundOptions: [], floor: 'none', soundAvailable: false, orientationAvailable: false })
    for (const id of ['bg', 'floor', 'floorFollow', 'orientation', 'sound', 'catWeapon'] as const) expect(isProposed(id, c)).toBe(false)
    expect(isProposed('floor', makeSettingsContext({ floor: 'noMesh' }))).toBe(true)
    expect(isProposed('floorFollow', makeSettingsContext({ floor: 'noMesh' }))).toBe(false)
  })

  it('la case « Objectifs » du fil n’est proposée que si le fil porte une ligne d’objectif', () => {
    expect(isProposed('feedObjectives', makeSettingsContext({ feedObjectives: false }))).toBe(false)
    expect(isProposed('feedObjectives', makeSettingsContext())).toBe(true)
    expect(isProposed('feedKills', makeSettingsContext({ feedObjectives: false }))).toBe(true)
  })

  it('les options d’un choix se réduisent : pas d’« éliminations » sans mort localisable, pas de « point de vue » sans joueur suivi', () => {
    expect(optionsOf('heatMode', makeSettingsContext({ heatKillsAvailable: false }))).toEqual(['presence'])
    expect(optionsOf('livesWho', makeSettingsContext({ film: { ...FULL_FILM, lives: { ...FULL_FILM.lives, followedKnown: false } } }))).toEqual(['all', 'team'])
    expect(optionsOf('bg', makeSettingsContext({ backgroundOptions: ['plan', 'rendu'] }))).toEqual(['plan', 'rendu'])
  })
})

describe('ce que le panneau grise, sans rien masquer', () => {
  it('une fille dont la mère est éteinte reste à sa place, grisée, avec la mère à allumer — drapeaux compris', () => {
    const c = makeSettingsContext()
    const off = with_({ groundWeapons: false, placements: false, heatmap: false, forecast: false, objectives: false })
    expect(availability('groundSpecial', c, off)).toEqual({ active: false, reason: { code: 'parent', parent: 'groundWeapons' } })
    expect(availability('placeDropped', c, off).reason).toEqual({ code: 'parent', parent: 'placements' })
    expect(availability('heatSpan', c, off).reason).toEqual({ code: 'parent', parent: 'heatmap' })
    expect(availability('forecastDraw', c, off).reason).toEqual({ code: 'parent', parent: 'forecast' })
    expect(availability('flags', c, off).reason).toEqual({ code: 'parent', parent: 'objectives' })
    expect(availability('groundSpecial', c, FACTORY).active).toBe(true)
  })

  it('un réglage que le match ne porte pas est grisé avec sa cause propre, avant toute dépendance', () => {
    const slayer = makeSettingsContext({ film: SLAYER_FILM, planFeedAvailable: false, floor: 'noMesh' })
    expect(availability('zones', slayer, FACTORY).reason).toEqual({ code: 'zones' })
    expect(availability('objectives', slayer, FACTORY).reason).toEqual({ code: 'objectives' })
    expect(availability('planFeed', slayer, FACTORY).reason).toEqual({ code: 'frame' })
    expect(availability('floor', slayer, FACTORY).reason).toEqual({ code: 'mesh' })
    const capture = makeSettingsContext()
    expect(availability('vip', capture, FACTORY).reason).toEqual({ code: 'vip' })
    expect(availability('skull', capture, FACTORY).reason).toEqual({ code: 'skull' })
    expect(availability('bomb', capture, FACTORY).reason).toEqual({ code: 'bomb' })
  })

  it('le curseur d’étage reste là, et « Étage de la fiche ouverte » attend une fiche ouverte', () => {
    expect(availability('floor', makeSettingsContext(), FACTORY).active).toBe(true)
    expect(availability('floorFollow', makeSettingsContext({ floorFollowReady: false }), FACTORY)).toEqual({ active: false, reason: { code: 'sheet' } })
    expect(availability('floorFollow', makeSettingsContext(), FACTORY).active).toBe(true)
  })

  it('« qui » et « quand » des vies attendent une trace allumée', () => {
    const c = makeSettingsContext()
    expect(availability('livesWho', c, FACTORY).reason).toEqual({ code: 'livesTrace' })
    expect(availability('livesWho', c, with_({ deaths: true })).active).toBe(true)
    expect(availability('livesWhen', c, with_({ spawns: true })).active).toBe(true)
    // Une trace allumée mais sans marque sur ce match n’y compte pas.
    const sansMorts = makeSettingsContext({ film: { ...FULL_FILM, lives: { ...FULL_FILM.lives, deaths: false } } })
    expect(availability('livesWho', sansMorts, with_({ deaths: true })).active).toBe(false)
  })

  it('les cinq rubriques et toutes leurs lignes restent à leur place', () => {
    expect(RUBRIC_IDS).toEqual(['joueurs', 'carte', 'objets', 'repliques', 'son'])
    expect(defsOfRubric('joueurs').map((d) => d.id)).toEqual([
      'aim', 'trail', 'colors', 'shotFx', 'killFx', 'spawns', 'deaths', 'killers', 'livesWho', 'livesWhen', 'forecast', 'forecastDraw',
    ])
    expect(defsOfRubric('carte').map((d) => d.id)).toEqual([
      'bg', 'floor', 'floorFollow', 'orientation', 'zones', 'planFeed', 'scoreBar', 'heatmap', 'heatMode', 'heatSpan',
    ])
    expect(defsOfRubric('objets')).toHaveLength(12)
    expect(defsOfRubric('repliques')).toHaveLength(4)
    expect(defsOfRubric('son').map((d) => d.sub)).toEqual([undefined, 'categories', 'categories', 'categories', 'categories'])
  })
})

describe('l’interrupteur maître d’une rubrique', () => {
  it('compte « N sur M » les interrupteurs utilisables, et dit tout, une partie ou rien', () => {
    const c = makeSettingsContext()
    const objets = masterState('objets', c, FACTORY)
    // Deux filles (armes spéciales, armes de départ) sont éteintes d'usine ; VIP, crâne et bombe, grisés, ne comptent pas.
    expect(objets).toEqual({ on: 7, total: 9, state: 'some' })
    expect(masterState('objets', c, with_(Object.fromEntries(masterWrites('objets', c, true)))).state).toBe('all')
    expect(masterState('objets', c, with_({ vehicles: false })).state).toBe('some')
    const tout = Object.fromEntries(masterWrites('objets', c, false)) as Record<string, boolean>
    expect(masterState('objets', c, with_(tout)).state).toBe('none')
  })

  it('n’écrit que des interrupteurs proposés par le match', () => {
    const slayer = makeSettingsContext({ film: SLAYER_FILM })
    expect(masterWrites('objets', slayer, true)).toEqual([])
    expect(masterWrites('joueurs', slayer, true).map(([id]) => id)).toEqual(['aim', 'trail', 'shotFx', 'killFx'])
  })

  it('un interrupteur grisé par sa mère ne compte pas, mais le maître l’écrit avec elle', () => {
    const c = makeSettingsContext()
    expect(masterState('objets', c, with_({ groundWeapons: false })).total).toBe(7)
    expect(masterWrites('objets', c, true).map(([id]) => id)).toContain('groundSpecial')
  })

  it('le maître du son compte l’interrupteur du son et les quatre catégories', () => {
    expect(masterState('son', makeSettingsContext(), FACTORY).total).toBe(5)
    expect(masterWrites('son', makeSettingsContext(), true).map(([id]) => id)).toEqual(['sound', 'catWeapon', 'catGrenade', 'catMelee', 'catEquip'])
  })
})

describe('les préréglages souples', () => {
  it('Complet à l’état d’usine : rien n’est modifié ; chaque réglage changé le devient', () => {
    const c = makeSettingsContext()
    expect(changedFrom(presetValues('complet'), FACTORY, c)).toEqual([])
    expect(changedFrom(presetValues('complet'), with_({ aim: false, heatmap: true }), c)).toEqual(['aim', 'heatmap'])
  })

  it('un réglage sans objet sur ce match ne rend pas la vue modifiée, et l’application ne le touche pas', () => {
    const c = makeSettingsContext({ film: SLAYER_FILM })
    // Combat éteint les zones : sans zone sur ce match, ni écriture ni écart.
    const writes = writesToReach(presetValues('combat'), FACTORY, c).map(([id]) => id)
    expect(writes).not.toContain('zones')
    expect(changedFrom(presetValues('combat'), with_({ zones: true }), c)).not.toContain('zones')
  })

  it('appliquer Combat écrit les seuls réglages qui diffèrent, cases du fil comprises', () => {
    const c = makeSettingsContext()
    const writes = Object.fromEntries(writesToReach(presetValues('combat'), FACTORY, c))
    expect(writes).toMatchObject({
      deaths: true, killers: true, zones: false, forecast: false,
      feedObjectives: false, feedPickups: false, feedVehicles: false, feedMedals: false, feedAssists: false,
    })
    expect(writes).not.toHaveProperty('feedKills')
    expect(writes).not.toHaveProperty('aim')
    expect(writes).not.toHaveProperty('sound')
    expect(writes).not.toHaveProperty('bg')
    expect(writes).not.toHaveProperty('orientation')
  })

  it('la case « objectifs » du fil d’Objectif ne se vise pas sur un match qui n’a aucune ligne d’objectif', () => {
    const values = with_({ feedObjectives: false })
    const sans = makeSettingsContext({ feedObjectives: false })
    expect(writesToReach(presetValues('objectif'), values, sans).map(([id]) => id)).not.toContain('feedObjectives')
    expect(writesToReach(presetValues('objectif'), values, makeSettingsContext()).map(([id]) => id)).toContain('feedObjectives')
  })

  it('une vue enregistrée qui ne dit rien d’un réglage ne le compare ni ne l’écrit', () => {
    const c = makeSettingsContext()
    const view = snapshotValues(FACTORY)
    const sans = { ...view } as Record<string, unknown>
    delete sans.heatmap
    expect(changedFrom(sans, with_({ heatmap: true }), c)).toEqual([])
  })

  it('les quatre préréglages ont tous les réglages couverts, vip, crâne et bombe suivant les drapeaux', () => {
    for (const id of PRESET_IDS) {
      const t = presetValues(id)
      expect(Object.keys(t).sort()).toEqual([...PRESET_COVERED].sort())
      for (const porte of ['vip', 'skull', 'bomb'] as const) expect(t[porte]).toBe(t.flags)
    }
  })

  it('Déplacements allume la chaleur et les apparitions, Objectif ne laisse cochée que la case des objectifs du fil', () => {
    expect(presetValues('deplacements')).toMatchObject({ heatmap: true, spawns: true, trail: true, aim: false, feedKills: true, feedPickups: true })
    expect(presetValues('objectif')).toMatchObject({ feedObjectives: true, feedKills: false, feedPickups: false, objectives: true, aim: false })
    expect(presetValues('combat')).toMatchObject({ feedKills: true, feedObjectives: false })
  })
})

describe('le mode de jeu lu du film', () => {
  it('l’enjeu porté décide, dans l’ordre drapeau, crâne, VIP, bombe, zones, sinon aucun', () => {
    expect(matchModeKey(FULL_FILM)).toBe('flag')
    expect(matchModeKey({ ...FULL_FILM, flagCarries: false })).toBe('zones')
    expect(matchModeKey({ ...FULL_FILM, flagCarries: false, skullCarrier: true })).toBe('skull')
    expect(matchModeKey({ ...FULL_FILM, flagCarries: false, vipCrown: true })).toBe('vip')
    expect(matchModeKey({ ...FULL_FILM, flagCarries: false, bombCarrier: true })).toBe('bomb')
    expect(matchModeKey(SLAYER_FILM)).toBe('open')
  })
})

describe('l’accès rapide', () => {
  it('épingle jusqu’à cinq réglages et dit quand il n’y a plus de place', () => {
    let pins = DEFAULT_PINS
    pins = togglePin(pins, 'zones').pins
    expect(pins).toHaveLength(PIN_MAX)
    const full = togglePin(pins, 'vehicles')
    expect(full).toEqual({ pins, full: true })
    expect(togglePin(pins, 'zones').pins).not.toContain('zones')
  })

  it('refuse d’épingler ce qui ne s’épingle pas', () => {
    expect(togglePin(['aim'], 'groundSpecial')).toEqual({ pins: ['aim'], full: false })
    expect(togglePin(['aim'], 'bg').pins).toEqual(['aim'])
    expect(togglePin(['aim'], 'feedKills').pins).toEqual(['aim'])
  })

  it('relit les épingles du stockage en écartant l’inconnu, l’inépinglable, le retiré et les doublons', () => {
    expect(readPins(['aim', 'aim', 'nimporte', 'groundSpecial', 'zones'])).toEqual(['aim', 'zones'])
    expect(readPins(['aim', 'famEnemy', 'placeUnnamed', 'volume', 'chatterFreq', 'feedFilter'])).toEqual(['aim'])
    expect(readPins(undefined)).toEqual(DEFAULT_PINS)
    expect(readPins(['aim', 'trail', 'zones', 'heatmap', 'vehicles', 'planFeed'])).toHaveLength(PIN_MAX)
    expect(readPins([])).toEqual([])
  })

  it('un réglage épinglé sans objet reste affiché, grisé, avec la raison', () => {
    expect(pinStatus('planFeed', makeSettingsContext({ planFeedAvailable: false }))).toEqual({ enabled: false, reason: 'frame' })
    expect(pinStatus('zones', makeSettingsContext({ film: SLAYER_FILM }))).toEqual({ enabled: false, reason: 'match' })
    expect(pinStatus('aim', makeSettingsContext())).toEqual({ enabled: true, reason: null })
    expect(defOf('aim').pinnable).toBe(true)
  })
})
