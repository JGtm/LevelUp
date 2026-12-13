// @vitest-environment node
/**
 * Z1 : les sept tracés et la visière sont ceux de la maquette validée, dans l'ordre de dessin. L'empreinte
 * est celle des chaînes de tracé de la maquette (clés du contrat), calculée une fois à la recopie.
 */
import { createHash } from 'node:crypto'
import { describe, expect, it } from 'vitest'

import { FIGURE_MARGIN, HIT_ZONE_KEYS, LB, LEADER_X, ONZ, ORDER, SHAPE, VIEW_BOX, VIEW_SIZE, VISOR } from './spartanShape'

const SHAPE_FINGERPRINT = 'f5df8b3e015b1b67b7c026d323aa91ff3855f2c7dddfbb0505e1fa62d8682887'

describe('spartanShape (Z1)', () => {
  it('garde les tracés et la visière de la maquette, octet pour octet', () => {
    const text = ORDER.map((k) => `${k}:${SHAPE[k]}`).join('|') + `|visor:${VISOR}`
    expect(createHash('sha256').update(text).digest('hex')).toBe(SHAPE_FINGERPRINT)
  })

  it('dessine les jambes d’abord et la tête en dernier', () => {
    expect(ORDER).toEqual(['right_leg', 'left_leg', 'chest', 'pelvis', 'right_arm', 'left_arm', 'head'])
    expect([...ORDER].sort()).toEqual([...HIT_ZONE_KEYS].sort())
    for (const key of HIT_ZONE_KEYS) expect(SHAPE[key].startsWith('M')).toBe(true)
  })

  it('place cinq libellés à filet (côtés de l’écran) et deux libellés posés', () => {
    expect(Object.keys(LB).sort()).toEqual(['head', 'left_arm', 'left_leg', 'right_arm', 'right_leg'])
    expect(LB.head).toEqual({ a: [171.2, 22], s: 'R', y: 30 })
    expect(LB.right_arm?.s).toBe('L')
    expect(LB.left_arm?.s).toBe('R')
    expect(ONZ).toEqual({ chest: [100.2, 115.4], pelvis: [173.7] })
  })

  it('garde les boîtes de vue de la maquette', () => {
    expect(VIEW_BOX).toEqual({ full: '0 6 500 402', compact: '6 6 308 402' })
    expect(VIEW_SIZE).toEqual({ full: [500, 402], compact: [308, 402] })
    expect(FIGURE_MARGIN).toBe(90)
    expect(LEADER_X).toEqual({ L: 98, R: 402 })
  })
})
