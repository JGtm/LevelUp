import { describe, expect, it } from 'vitest'

import { precisionRowsFromBlock, DEFAULT_PRECISION_SORT, precisionOffRow } from './precisionBlock.logic'
import {
  blockKeyOf,
  cardKeyOf,
  selectedLine,
  selectedZones,
  showsZonesCard,
  zoneLinkWeapons,
} from './precisionZoneLink.logic'
import { NO_ZONES_BLOCK, ZONED_BLOCK } from './precisionZones.testutil'

const view = precisionRowsFromBlock(ZONED_BLOCK, DEFAULT_PRECISION_SORT, 'fr')

describe('lien bloc / silhouette', () => {
  it('la carte existe quand le titre a les zones, jamais sans (Halo 5)', () => {
    expect(showsZonesCard(ZONED_BLOCK)).toBe(true)
    expect(showsZonesCard(NO_ZONES_BLOCK)).toBe(false)
  })

  it('« Toutes armes » : clé du bloc `total`, clé de la carte vide, dans les deux sens', () => {
    expect(cardKeyOf('total', 'total')).toBe('')
    expect(cardKeyOf('br75', 'total')).toBe('br75')
    expect(blockKeyOf('', 'total')).toBe('total')
    expect(blockKeyOf('br75', 'total')).toBe('br75')
  })

  it('la liste de la carte reprend les lignes à barre du bloc dans son ordre, sans les lignes grisées', () => {
    const rows = [...view.rows, precisionOffRow('gone', 'Absente', 'weapon_unused')]
    expect(zoneLinkWeapons({ total: view.total, rows })).toEqual([
      { key: 'br75', label: 'BR75' },
      { key: 'needler', label: 'Needler' },
      { key: 'mk50', label: 'MK50' },
    ])
  })

  it('les zones suivent la ligne choisie ; une clé disparue retombe sur « Toutes armes »', () => {
    expect(selectedZones(view, 'needler').head).toBe(6)
    expect(selectedZones(view, 'total').head).toBe(60)
    expect(selectedLine(view, 'disparue').key).toBe('total')
  })
})
