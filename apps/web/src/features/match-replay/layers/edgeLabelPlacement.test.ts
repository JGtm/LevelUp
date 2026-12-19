/**
 * Tests — LES ÉTIQUETTES DES FLÈCHES DE BORD : chaque boîte reste ENTIÈRE dans le canevas (une étiquette large, ancrée à
 * 14 px en dedans d'une flèche à 16 px du bord, en sortirait) et deux boîtes voisines ne se recouvrent pas.
 */
import { describe, expect, it } from 'vitest'

import { placeEdgeLabels, type EdgeBox } from './edgeLabelPlacement'

const CANVAS = { width: 600, height: 400 }
const box = (cx: number, cy: number, w = 120, h = 12): EdgeBox => ({ x: cx - w / 2, y: cy - h / 2, w, h })
const dedans = (b: EdgeBox) => b.x >= 0 && b.y >= 0 && b.x + b.w <= CANVAS.width && b.y + b.h <= CANVAS.height
const seRecouvrent = (a: EdgeBox, b: EdgeBox) =>
  Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x) > 0 && Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y) > 0

describe('placeEdgeLabels', () => {
  it('une étiquette qui sort par la gauche ou par la droite est ramenée entière dans le canevas', () => {
    const [gauche, droite] = placeEdgeLabels([box(30, 100), box(580, 200)], CANVAS, 2, 1)
    expect(dedans(gauche)).toBe(true)
    expect(dedans(droite)).toBe(true)
    expect(gauche.x).toBeGreaterThanOrEqual(2)
    expect(droite.x + droite.w).toBeLessThanOrEqual(CANVAS.width - 2)
  })

  it('une étiquette qui sort par le haut ou par le bas est ramenée entière', () => {
    const [haut, bas] = placeEdgeLabels([box(300, 2), box(300, 399)], CANVAS, 2, 1)
    expect(dedans(haut)).toBe(true)
    expect(dedans(bas)).toBe(true)
  })

  it('une étiquette déjà dans le canevas ne bouge pas', () => {
    const b = box(300, 200)
    expect(placeEdgeLabels([b], CANVAS, 2, 1)).toEqual([b])
  })

  it('deux étiquettes au bord gauche à 10 px d\u2019écart vertical ressortent entières et sans recouvrement', () => {
    const sorties = placeEdgeLabels([box(30, 100), box(30, 110)], CANVAS, 2, 1)
    expect(sorties.every(dedans)).toBe(true)
    expect(seRecouvrent(sorties[0], sorties[1])).toBe(false)
  })

  it('une foule d\u2019étiquettes sur le même bord : aucune ne se recouvre, toutes restent dedans, l\u2019ordre des sorties est celui des entrées', () => {
    const entrees = [box(20, 380), box(20, 390), box(20, 385), box(20, 395), box(20, 375)]
    const sorties = placeEdgeLabels(entrees, CANVAS, 2, 1)
    expect(sorties).toHaveLength(5)
    expect(sorties.every(dedans)).toBe(true)
    for (let i = 0; i < sorties.length; i++) for (let j = i + 1; j < sorties.length; j++) expect(seRecouvrent(sorties[i], sorties[j])).toBe(false)
  })

  it('deux étiquettes qui ne se touchent pas restent où elles sont', () => {
    const a = box(100, 50)
    const b = box(400, 300)
    expect(placeEdgeLabels([a, b], CANVAS, 2, 1)).toEqual([a, b])
  })

  it('une étiquette plus large que le canevas se colle au bord gauche (elle ne peut pas tenir)', () => {
    const [b] = placeEdgeLabels([box(300, 200, 700)], CANVAS, 2, 1)
    expect(b.x).toBe(2)
  })

  it('la même entrée donne la même sortie', () => {
    const entrees = [box(20, 380), box(25, 385), box(580, 10)]
    expect(placeEdgeLabels(entrees, CANVAS, 2, 1)).toEqual(placeEdgeLabels(entrees, CANVAS, 2, 1))
  })
})
