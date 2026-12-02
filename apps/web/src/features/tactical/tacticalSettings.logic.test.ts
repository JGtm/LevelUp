/**
 * tacticalSettings.logic — la table des douze réglages du plan et ce qui les rend disponibles : rien n'est masqué, chaque réglage sans
 * objet porte UNE raison, et le maître des calques ne compte que les calques que l'écran laisse allumer.
 */
import { describe, expect, it } from 'vitest'

import { getTacticalText } from './i18n'
import {
  availability,
  availableLayers,
  layersMaster,
  optionReason,
  TACTICAL_LAYERS,
  TACTICAL_ROWS,
  TACTICAL_RUBRICS,
  type TacticalPanelContext,
  type TacticalReason,
} from './tacticalSettings.logic'

/** Une carte complète sur un titre complet, lecture de placement, une zone choisie. */
const TOUT: TacticalPanelContext = {
  forecast: true,
  hasZones: true,
  hasMesh: true,
  hasRelief: true,
  reliefFailed: false,
  hasPlan: true,
  squad: true,
  reapparitions: false,
  zoneChosen: true,
}

const sans = (over: Partial<TacticalPanelContext>): TacticalPanelContext => ({ ...TOUT, ...over })

describe('la table des réglages', () => {
  it('douze lignes en trois rubriques, dans l’ordre de la maquette', () => {
    expect(TACTICAL_ROWS.map((r) => r.id)).toEqual([
      'reading', 'held', 'who', 'lives', 'respawn', 'background', 'floor', 'orient', 'heat', 'killers', 'mates', 'zones',
    ])
    expect(TACTICAL_RUBRICS).toEqual(['reading', 'map', 'layers'])
    for (const rubrique of TACTICAL_RUBRICS) expect(TACTICAL_ROWS.some((r) => r.rubric === rubrique)).toBe(true)
  })

  it('deux réglages enfants seulement : la zone tenue et la réapparition', () => {
    expect(TACTICAL_ROWS.filter((r) => r.child).map((r) => r.id)).toEqual(['held', 'respawn'])
  })

  it('les calques sont les quatre derniers, sous le maître de leur rubrique', () => {
    expect(TACTICAL_LAYERS).toEqual(['heat', 'killers', 'mates', 'zones'])
    expect(TACTICAL_ROWS.filter((r) => r.rubric === 'layers').map((r) => r.id)).toEqual([...TACTICAL_LAYERS])
  })
})

describe('la disponibilité : jamais masqué, toujours une raison quand c’est grisé', () => {
  it('carte et titre complets, lecture de placement : tout est disponible, sauf la zone tenue (propre aux réapparitions)', () => {
    for (const row of TACTICAL_ROWS) {
      const a = availability(row.id, TOUT)
      if (row.id === 'held') expect(a).toEqual({ active: false, reason: 'needsReappReading' })
      else expect(a).toEqual({ active: true })
    }
  })

  it.each<[string, Partial<TacticalPanelContext>, Array<[string, TacticalReason]>]>([
    ['pas de maillage : l’étage', { hasMesh: false }, [['floor', 'noMesh']]],
    ['titre sans réapparitions : vies et réapparition', { forecast: false }, [['lives', 'noForecast'], ['respawn', 'noForecast']]],
    ['pas de zones : la zone tenue et les zones nommées', { hasZones: false }, [['held', 'noZones'], ['zones', 'noZones']]],
    ['aucune zone choisie : tueurs et coéquipiers', { zoneChosen: false }, [['killers', 'noZoneChosen'], ['mates', 'noZoneChosen']]],
  ])('%s', (_cas, ctx, attendus) => {
    for (const [id, reason] of attendus) expect(availability(id as never, sans(ctx))).toEqual({ active: false, reason })
  })

  it('la lecture « Réapparitions adverses » grise ce qu’elle n’utilise pas et ouvre la zone tenue', () => {
    const ctx = sans({ reapparitions: true })
    expect(availability('who', ctx).reason).toBe('otherReading')
    expect(availability('lives', ctx).reason).toBe('otherReading')
    expect(availability('respawn', ctx).reason).toBe('otherReading')
    expect(availability('heat', ctx).reason).toBe('readingNoLayer')
    expect(availability('killers', ctx).reason).toBe('readingNoLayer')
    expect(availability('mates', ctx).reason).toBe('readingNoLayer')
    expect(availability('zones', ctx).reason).toBe('readingDrawsZones')
    expect(availability('held', ctx)).toEqual({ active: true })
    // Le fond, l'étage et l'orientation valent pour toutes les lectures.
    for (const id of ['background', 'floor', 'orient', 'reading'] as const) expect(availability(id, ctx).active).toBe(true)
  })

  it('la zone tenue sans zones dit d’abord que la carte n’en a pas', () => {
    expect(availability('held', sans({ hasZones: false, reapparitions: true })).reason).toBe('noZones')
  })

  it('chaque raison a sa phrase, en français et en anglais, d’une seule phrase', () => {
    const raisons: TacticalReason[] = [
      'noMesh', 'noRelief', 'reliefFailed', 'noPlan', 'noZones', 'noForecast', 'noSquad', 'otherReading', 'readingNoLayer', 'readingDrawsZones', 'needsReappReading', 'noZoneChosen',
    ]
    for (const locale of ['fr', 'en'] as const) {
      const t = getTacticalText(locale)
      for (const raison of raisons) {
        const phrase = t.settings.reasons[raison]
        expect(phrase.length).toBeGreaterThan(10)
        // Une phrase : une seule fin de phrase, au bout.
        expect(phrase.replace(/[«»“”]/g, '').slice(0, -1)).not.toMatch(/[.!?]\s/)
      }
    }
  })
})

describe('les options indisponibles d’un choix', () => {
  it('Relief sans relief, Plan sans image de plan, Réapparitions adverses sans titre qui les mesure', () => {
    expect(optionReason('background', 'relief', sans({ hasRelief: false }))).toBe('noRelief')
    expect(optionReason('background', 'plan', sans({ hasPlan: false }))).toBe('noPlan')
    expect(optionReason('reading', 'reapparitions_adverses', sans({ forecast: false }))).toBe('noForecast')
  })

  it('un relief offert mais illisible dit sa vraie raison, pas « pas de relief »', () => {
    expect(optionReason('background', 'relief', sans({ hasRelief: false, reliefFailed: true }))).toBe('reliefFailed')
  })

  it('tout le reste reste choisissable : « Escouade » aussi, le clic ouvre le sélecteur de la barre', () => {
    expect(optionReason('background', 'plan', TOUT)).toBeUndefined()
    expect(optionReason('background', 'rendu', sans({ hasRelief: false, hasPlan: false }))).toBeUndefined()
    expect(optionReason('reading', 'morts', sans({ forecast: false }))).toBeUndefined()
  })
})

describe('le maître des calques', () => {
  const TOUS = { heat: true, killers: true, mates: true, zones: true }

  it('compte les calques disponibles seulement', () => {
    expect(availableLayers(TOUT)).toEqual(['heat', 'killers', 'mates', 'zones'])
    expect(availableLayers(sans({ hasZones: false, zoneChosen: false }))).toEqual(['heat'])
    expect(availableLayers(sans({ reapparitions: true }))).toEqual([])
  })

  it('tout, une partie, rien', () => {
    expect(layersMaster(TOUT, TOUS)).toEqual({ on: 4, total: 4, state: 'all' })
    expect(layersMaster(TOUT, { ...TOUS, heat: false })).toEqual({ on: 3, total: 4, state: 'some' })
    expect(layersMaster(TOUT, { heat: false, killers: false, mates: false, zones: false })).toEqual({ on: 0, total: 4, state: 'none' })
  })

  it('un calque éteint mais indisponible ne compte pas : l’état se lit sur ce que l’écran laisse allumer', () => {
    expect(layersMaster(sans({ hasZones: false }), { ...TOUS, zones: false })).toEqual({ on: 3, total: 3, state: 'all' })
  })

  it('aucun calque disponible : le maître n’a rien à commander', () => {
    expect(layersMaster(sans({ reapparitions: true }), TOUS).total).toBe(0)
  })
})
