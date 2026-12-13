import { describe, expect, it } from 'vitest'

import { MONTHS } from './tendances.fixture'
import {
  buildWeaponGrids,
  formatWeaponTooltip,
  WEAPON_GAP_X,
} from './tendancesWeaponPrecision.logic'
import { weaponRows, weaponRowsNoHeads } from './tendancesWeaponPrecision.fixture'

const NBSP = ' '

function grids(locale: 'fr' | 'en', rows = weaponRows()) {
  return buildWeaponGrids({ rows }, MONTHS, locale)
}
function cell(locale: 'fr' | 'en', metric: 'accuracy' | 'heads', y: string, x: string) {
  const g = grids(locale).find((gr) => gr.metric === metric)
  const p = g?.series[0].datapoints.find((d) => d.y === y && d.x === x)
  if (!p) throw new Error(`case introuvable ${y} ${x}`)
  return p
}
const tip = (p: ReturnType<typeof cell>) =>
  formatWeaponTooltip(p).replace(/<\/?b>/g, '').split('<br/>').join('|')

describe('buildWeaponGrids : structure', () => {
  it('deux grilles, Précision puis Têtes, avec les mêmes lignes dans le même ordre', () => {
    const g = grids('fr')
    expect(g.map((x) => x.metric)).toEqual(['accuracy', 'heads'])
    expect(g[0].labels).toEqual(['Toutes armes', 'BR75', 'Disrupteur', 'Sentinelle'])
    expect(g[1].labels).toEqual(g[0].labels)
    expect(g[0].rows).toBe(4)
  })

  it('colonnes : 12 mois, une colonne d espacement, puis 365, 90, 30 et 7 j', () => {
    const xs = [...new Set(grids('fr')[0].series[0].datapoints.map((d) => d.x))]
    expect(xs).toHaveLength(12 + 1 + 4)
    expect(xs[12]).toBe(WEAPON_GAP_X)
    expect(xs.slice(13)).toEqual(['365 j', '90 j', '30 j', '7 j'])
  })

  it('la ligne Toutes armes (sans weapon_id) est la seule en gras', () => {
    expect(grids('fr')[0].boldRows).toEqual(['Toutes armes'])
  })

  it('Halo 5 : une seule grille, aucune tête', () => {
    const g = grids('fr', weaponRowsNoHeads())
    expect(g.map((x) => x.metric)).toEqual(['accuracy'])
  })

  it('sans ligne ou sans donnée : aucune grille', () => {
    expect(buildWeaponGrids(undefined, MONTHS, 'fr')).toEqual([])
    expect(buildWeaponGrids({ rows: [] }, MONTHS, 'fr')).toEqual([])
    expect(buildWeaponGrids({ rows: null }, MONTHS, 'fr')).toEqual([])
  })
})

describe('buildWeaponGrids : couleur et nombre', () => {
  it('la couleur est le z borné à 2,5, le nombre un pourcentage entier', () => {
    const horizon = cell('fr', 'accuracy', 'Toutes armes', '7 j')
    expect(horizon.value).toBe(2.5)
    expect(horizon.detail?.count).toBe(`46${NBSP}%`)
    expect(cell('fr', 'accuracy', 'BR75', 'oct.').value).toBe(-1)
  })

  it('une valeur sans z prend 0 (case neutre)', () => {
    const p = cell('fr', 'accuracy', 'Disrupteur', '90 j')
    expect(p.value).toBeNull()
    const noZ = weaponRows()
    noZ[1].accuracy.horizons![0].z = undefined
    const g = buildWeaponGrids({ rows: noZ }, MONTHS, 'fr')[0]
    expect(g.series[0].datapoints.find((d) => d.y === 'BR75' && d.x === '365 j')?.value).toBe(0)
  })

  it('les cases d espacement sont marquées', () => {
    const sp = grids('fr')[0].series[0].datapoints.filter((d) => d.x === WEAPON_GAP_X)
    expect(sp).toHaveLength(4)
    expect(sp.every((d) => d.spacer === true)).toBe(true)
  })
})

describe('C10 : infobulles', () => {
  it('Précision, mois (fr)', () => {
    expect(tip(cell('fr', 'accuracy', 'BR75', 'oct.'))).toBe(
      `BR75 · oct. 2025|Précision 42,9${NBSP}% · 212 tirs`,
    )
  })

  it('Têtes, mois (fr)', () => {
    expect(tip(cell('fr', 'heads', 'BR75', 'oct.'))).toBe(
      `BR75 · oct. 2025|Têtes 29${NBSP}% des touches · 91 touches`,
    )
  })

  it('Précision et Têtes en anglais américain', () => {
    expect(tip(cell('en', 'accuracy', 'BR75', 'Oct'))).toBe(
      'BR75 · Oct 2025|Accuracy 42.9% · 212 shots',
    )
    expect(tip(cell('en', 'heads', 'BR75', 'Oct'))).toBe(
      'BR75 · Oct 2025|Heads 29% of hits · 91 hits',
    )
  })

  it('horizon comparé : une ligne Avant en plus', () => {
    expect(tip(cell('fr', 'accuracy', 'BR75', '7 j'))).toBe(
      `BR75 · 7 derniers jours|Précision 42,9${NBSP}% · 212 tirs|Avant : 40,1${NBSP}%`,
    )
    expect(tip(cell('en', 'accuracy', 'BR75', '7 d'))).toContain('Before: 40.1%')
  })

  it('horizon sans comparaison : pas de ligne Avant', () => {
    expect(tip(cell('fr', 'accuracy', 'BR75', '365 j'))).not.toContain('Avant')
  })

  it('case vide : arme non utilisée', () => {
    expect(tip(cell('fr', 'accuracy', 'Sentinelle', 'oct.'))).toBe(
      'Sentinelle · oct. 2025|Arme non utilisée',
    )
    expect(tip(cell('en', 'accuracy', 'Sentinelle', 'Oct'))).toContain('Weapon not used')
  })

  it('aucune ligne absente pour « arme sans tête » : une arme de l ancienne liste a sa part de têtes', () => {
    const p = cell('fr', 'heads', 'Disrupteur', 'oct.')
    expect(p.detail?.count).toBe(`9${NBSP}%`)
    expect(tip(p)).not.toContain('sans tir')
    expect(JSON.stringify(grids('fr'))).not.toContain('sans tir à la tête')
  })

  it('case vide : pas assez de matchs (3 sur 5)', () => {
    expect(tip(cell('fr', 'accuracy', 'BR75', 'nov.'))).toBe(
      'BR75 · nov. 2025|Pas assez de matchs (3 sur 5)',
    )
    expect(tip(cell('en', 'accuracy', 'BR75', 'Nov'))).toContain('Not enough matches (3 of 5)')
  })

  it('une case d espacement n a aucune infobulle', () => {
    const sp = grids('fr')[0].series[0].datapoints.find((d) => d.x === WEAPON_GAP_X)!
    expect(formatWeaponTooltip(sp)).toBe('')
  })
})
