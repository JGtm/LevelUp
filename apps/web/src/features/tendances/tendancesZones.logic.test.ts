import { describe, expect, it } from 'vitest'

import { MONTHS } from './tendances.fixture'
import {
  buildZonesGrid,
  precisionRowOfWeapon,
  weaponOfPrecisionRow,
  zonesCardShown,
  zonesWeaponIsStale,
  zonesWeaponOf,
  zonesWeaponOptions,
} from './tendancesZones.logic'
import { buildWeaponGrids, formatWeaponTooltip, WEAPON_GAP_X } from './tendancesWeaponPrecision.logic'
import { weaponRows } from './tendancesWeaponPrecision.fixture'
import { weaponZones, zoneRows } from './tendancesZones.fixture'

const NBSP = '\u00a0'

type Locale = 'fr' | 'en'
function grid(locale: Locale, zones = weaponZones()) {
  const g = buildZonesGrid(zones, MONTHS, locale)
  if (!g) throw new Error('grille absente')
  return g
}
function cell(locale: Locale, y: string, x: string, zones = weaponZones()) {
  const p = grid(locale, zones).series[0].datapoints.find((d) => d.y === y && d.x === x)
  if (!p) throw new Error(`case introuvable ${y} ${x}`)
  return p
}
const tip = (p: ReturnType<typeof cell>) =>
  formatWeaponTooltip(p).replace(/<\/?b>/g, '').split('<br/>').join('|')

describe('buildZonesGrid : raison d une case vide', () => {
  // Zones connues sur le périmètre mais aucune case renseignée : les matchs du mois n'ont pas leurs zones.
  const noCell = weaponZones({ rows: zoneRows(false) })
  const gridWithPrecision = (zones = noCell) => {
    const g = buildZonesGrid(zones, MONTHS, 'fr', { rows: weaponRows() })
    if (!g) throw new Error('grille absente')
    return g
  }
  const reason = (zones: ReturnType<typeof weaponZones>, x: string) => {
    const p = gridWithPrecision(zones).series[0].datapoints.find((d) => d.y === 'Tête' && d.x === x)
    if (!p) throw new Error(`case introuvable ${x}`)
    return tip(p).split('|')[1]
  }

  it('l arme a servi ce mois-là : « Zones inconnues : film sans zone », pas « Arme non utilisée »', () => {
    // « Toutes armes » a 20 matchs en octobre 2025 et en septembre 2026 dans la carte du dessus.
    expect(reason(noCell, 'oct.')).toBe('Zones inconnues : film sans zone')
    expect(reason(noCell, 'sept.')).toBe('Zones inconnues : film sans zone')
  })

  it('l arme n a aucun match dans la case : « Arme non utilisée »', () => {
    expect(reason(noCell, 'déc.')).toBe('Arme non utilisée')
  })

  it('arme choisie : la ligne de la carte de précision est celle de cette arme', () => {
    // Le BR75 n'a de matchs qu'en octobre 2025 (20) et en novembre 2025 (3) ; « Toutes armes » en a aussi en septembre 2026.
    const br75 = weaponZones({ selected_weapon_id: 'br75', rows: zoneRows(false) })
    expect(reason(br75, 'oct.')).toBe('Zones inconnues : film sans zone')
    expect(reason(br75, 'sept.')).toBe('Arme non utilisée')
  })
})

describe('buildZonesGrid : structure (Z24)', () => {
  it('huit lignes, dans l ordre du contrat, avec les libellés de la langue', () => {
    expect(grid('fr').labels).toEqual([
      'Tête', 'Torse', 'Bassin', 'Bras gauche', 'Bras droit', 'Jambe gauche', 'Jambe droite', 'Sans zone',
    ])
    expect(grid('en').labels).toEqual([
      'Head', 'Torso', 'Pelvis', 'Left arm', 'Right arm', 'Left leg', 'Right leg', 'No zone',
    ])
    expect(grid('fr').rows).toBe(8)
  })

  it('colonnes : 12 mois, un espace, puis 365, 90, 30 et 7 j', () => {
    const xs = [...new Set(grid('fr').series[0].datapoints.map((d) => d.x))]
    expect(xs).toHaveLength(17)
    expect(xs[12]).toBe(WEAPON_GAP_X)
    expect(xs.slice(13)).toEqual(['365 j', '90 j', '30 j', '7 j'])
  })

  it('le nombre est la part en pourcentage entier, la couleur le z borné', () => {
    const p = cell('fr', 'Tête', 'oct.')
    expect(p.detail?.count).toBe(`34${NBSP}%`)
    expect(p.value).toBe(-1)
    expect(cell('fr', 'Tête', 'sept.').value).toBe(2)
  })

  it('infobulle d une case : zone et mois, part et touches ; horizon comparé : ligne Avant', () => {
    expect(tip(cell('fr', 'Tête', 'oct.'))).toBe(`Tête · oct. 2025|34${NBSP}% des touches (412 touches)`)
    expect(tip(cell('en', 'Head', 'Oct'))).toBe(`Head · Oct 2025|34% of hits (412 hits)`)
    const horizon = tip(cell('fr', 'Tête', '90 j'))
    expect(horizon).toContain(`37${NBSP}% des touches`)
    expect(horizon).toContain(`Avant : 31${NBSP}%`)
    expect(tip(cell('fr', 'Tête', '365 j'))).not.toContain('Avant')
  })
})

describe('buildZonesGrid : cases vides et leurs raisons (Z25)', () => {
  it('arme non utilisée : mois sans match', () => {
    const p = cell('fr', 'Torse', 'déc.')
    expect(p.value).toBeNull()
    expect(tip(p)).toBe('Torse · déc. 2025|Arme non utilisée')
    expect(tip(cell('en', 'Torso', 'Dec'))).toContain('Weapon not used')
  })

  it('pas assez de matchs : mois sous le seuil de 5', () => {
    expect(tip(cell('fr', 'Torse', 'nov.'))).toBe('Torse · nov. 2025|Pas assez de matchs (3 sur 5)')
    expect(tip(cell('en', 'Torso', 'Nov'))).toContain('Not enough matches (3 of 5)')
  })

  it('zones inconnues : toutes les cases le disent, dans la langue', () => {
    const inconnu = weaponZones({ state: 'unknown', rows: zoneRows(false) })
    const g = grid('fr', inconnu)
    const vides = g.series[0].datapoints.filter((d) => !('spacer' in d && d.spacer))
    expect(vides.every((d) => d.value === null)).toBe(true)
    expect(tip(cell('fr', 'Tête', 'oct.', inconnu))).toBe('Tête · oct. 2025|Zones inconnues : film sans zone')
    expect(tip(cell('en', 'Head', 'Oct', inconnu))).toContain('Zones unknown: film without zone data')
  })

  it('une case vide n est jamais écrite 0 : valeur null', () => {
    expect(cell('fr', 'Tête', 'déc.').value).toBeNull()
  })
})

describe('carte absente (Z23, Z26)', () => {
  it('titre sans zones, réponse sans weapon_zones, sans ligne : aucune grille', () => {
    expect(buildZonesGrid(weaponZones({ state: 'unavailable' }), MONTHS, 'fr')).toBeNull()
    expect(buildZonesGrid(undefined, MONTHS, 'fr')).toBeNull()
    expect(buildZonesGrid(null, MONTHS, 'fr')).toBeNull()
    expect(buildZonesGrid(weaponZones({ rows: [] }), MONTHS, 'fr')).toBeNull()
    expect(zonesCardShown(weaponZones())).toBe(true)
    expect(zonesCardShown(undefined)).toBe(false)
  })
})

describe('choix de l arme', () => {
  it('la liste est celle du serveur, « Toutes armes » en tête', () => {
    expect(zonesWeaponOptions(weaponZones())).toEqual([
      { value: '', label: 'Toutes armes' },
      { value: 'br75', label: 'BR75' },
      { value: 'disrupteur', label: 'Disrupteur' },
    ])
  })

  it('l arme affichée : la demandée si la liste la porte, sinon celle que le serveur a servie', () => {
    const zones = weaponZones({ selected_weapon_id: '' })
    expect(zonesWeaponOf(zones, 'br75')).toBe('br75')
    expect(zonesWeaponOf(zones, 'disparue')).toBe('')
  })

  it('arme absente de la liste, valeur recopiée par le serveur : « Toutes armes »', () => {
    const recopiee = weaponZones({ selected_weapon_id: 'disparue' })
    expect(zonesWeaponOf(recopiee, 'disparue')).toBe('')
  })

  it('arme périmée : demandée, recopiée par le serveur et absente de la liste', () => {
    expect(zonesWeaponIsStale(weaponZones({ selected_weapon_id: 'disparue' }), 'disparue')).toBe(true)
    expect(zonesWeaponIsStale(weaponZones({ selected_weapon_id: 'br75' }), 'br75')).toBe(false)
    expect(zonesWeaponIsStale(weaponZones({ selected_weapon_id: '' }), '')).toBe(false)
    // réponse d'une requête précédente (placeholder) : pas encore celle de l'arme choisie
    expect(zonesWeaponIsStale(weaponZones({ selected_weapon_id: 'br75' }), 'disparue')).toBe(false)
    expect(zonesWeaponIsStale(undefined, 'disparue')).toBe(false)
  })

  it('deux armes de même libellé : le clic retrouve la bonne par son identifiant', () => {
    const [toutes, br75] = weaponRows()
    const precision = {
      rows: [toutes, { ...br75, weapon_id: '0xAAAA1111', label: 'BR' }, { ...br75, weapon_id: '0xBBBB2222', label: 'BR' }],
    }
    expect(precisionRowOfWeapon(precision, '0xBBBB2222')).toBe('BR (2222)')
    expect(weaponOfPrecisionRow(precision, 'BR (1111)')).toBe('0xAAAA1111')
    expect(weaponOfPrecisionRow(precision, 'BR (2222)')).toBe('0xBBBB2222')
    expect(weaponOfPrecisionRow(precision, 'BR')).toBeUndefined()
    expect(buildWeaponGrids(precision, MONTHS, 'fr')[0].labels).toEqual(['Toutes armes', 'BR (1111)', 'BR (2222)'])
  })

  it('ligne de « Précision par arme » <-> identifiant d arme', () => {
    const precision = { rows: weaponRows() }
    expect(precisionRowOfWeapon(precision, '')).toBe('Toutes armes')
    expect(precisionRowOfWeapon(precision, 'br75')).toBe('BR75')
    expect(precisionRowOfWeapon(precision, 'inconnue')).toBeUndefined()
    expect(weaponOfPrecisionRow(precision, 'Toutes armes')).toBe('')
    expect(weaponOfPrecisionRow(precision, 'BR75')).toBe('br75')
    expect(weaponOfPrecisionRow(precision, 'Autre')).toBeUndefined()
  })
})
