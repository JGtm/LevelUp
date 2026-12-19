import { describe, expect, it } from 'vitest'

import { floorBoundsOf, topViewKey, topViewRequestOf, topViewToProduce, type TopViewInput } from './vue3dBackgroundLogic'

/** Le calage d'Aquarius, tel que le sidecar le publie (l'essai du 2026-12-02 : 2169 x 1582 px). */
const CAL = { metersPerPixel: 0.027, originX: -29.283, originY: 21.81000305175781, widthPx: 2169, heightPx: 1582 }
const BACKGROUND = { calibration: CAL, vue3dAvailable: false }
const FLOORS = { min: 0.4, max: 4.72 }

function input(over: Partial<TopViewInput> = {}): TopViewInput {
  return {
    capable: true,
    sceneReady: true,
    idle: true,
    background: BACKGROUND,
    reliefSettled: true,
    floors: FLOORS,
    done: new Set<string>(),
    ...over,
  }
}

describe('topViewRequestOf — la demande faite à la scène', () => {
  it('cadre le rectangle du monde du calage, à sa taille, en WebP', () => {
    const request = topViewRequestOf(CAL, FLOORS)
    expect(request).not.toBeNull()
    const { worldBounds: b } = request!
    expect(b.minX).toBe(CAL.originX)
    expect(b.maxY).toBe(CAL.originY)
    expect(b.maxX).toBeCloseTo(CAL.originX + 2169 * 0.027, 9)
    expect(b.minY).toBeCloseTo(CAL.originY - 1582 * 0.027, 9)
    expect(request).toMatchObject({ widthPx: 2169, heightPx: 1582, format: 'webp' })
  })

  it('pose la coupe des bornes des sols du relief', () => {
    expect(topViewRequestOf(CAL, FLOORS)?.zRange).toEqual({ min: 0.4, max: 4.72 })
  })

  it('sans bornes lisibles, la coupe est celle de la scène (zRange nul)', () => {
    expect(topViewRequestOf(CAL, null)?.zRange).toBeNull()
    expect(topViewRequestOf(CAL, { min: null, max: 3 })?.zRange).toBeNull()
    expect(topViewRequestOf(CAL, { min: 5, max: 3 })?.zRange).toBeNull()
  })

  it('refuse un calage que la scène ne rendrait pas (dimensions hors 1 à 8192, pas nul, nombre non fini)', () => {
    expect(topViewRequestOf({ ...CAL, widthPx: 0 }, FLOORS)).toBeNull()
    expect(topViewRequestOf({ ...CAL, heightPx: 8193 }, FLOORS)).toBeNull()
    expect(topViewRequestOf({ ...CAL, widthPx: 10.5 }, FLOORS)).toBeNull()
    expect(topViewRequestOf({ ...CAL, metersPerPixel: 0 }, FLOORS)).toBeNull()
    expect(topViewRequestOf({ ...CAL, originX: Number.NaN }, FLOORS)).toBeNull()
  })
})

describe('topViewToProduce — quand produire', () => {
  it('produit quand tout est réuni : la clé, la demande et le calage envoyés tels que servis', () => {
    const job = topViewToProduce(input())
    expect(job).not.toBeNull()
    expect(job!.key).toBe(topViewKey(CAL))
    expect(job!.calibration).toEqual({ metersPerPixel: 0.027, originX: -29.283, originY: 21.81000305175781, widthPx: 2169, heightPx: 1582 })
    expect(job!.request.widthPx).toBe(2169)
  })

  it.each([
    ['hors du bureau', { capable: false }],
    ['scène pas prête', { sceneReady: false }],
    ['page pas au repos (export, enregistrement, lecture)', { idle: false }],
    ['fond pas encore posé', { background: null }],
    ['relief du fond encore en vol', { reliefSettled: false }],
  ] as const)('ne produit pas : %s', (_nom, over) => {
    expect(topViewToProduce(input(over))).toBeNull()
  })

  it('ne produit pas quand le calage annonce déjà l’image (fraîche : le serveur ne l’annonce que si elle l’est)', () => {
    expect(topViewToProduce(input({ background: { ...BACKGROUND, vue3dAvailable: true } }))).toBeNull()
  })

  it('produit de nouveau quand l’image est périmée : le serveur ne l’annonce plus', () => {
    expect(topViewToProduce(input({ background: { ...BACKGROUND, vue3dAvailable: false } }))).not.toBeNull()
  })

  it('une seule fois par carte et par calage : une carte déjà essayée n’est pas rejouée, un fond recuit l’est', () => {
    const done = new Set([topViewKey(CAL)])
    expect(topViewToProduce(input({ done }))).toBeNull()
    const recuit = { ...BACKGROUND, calibration: { ...CAL, originX: CAL.originX + 1 } }
    expect(topViewToProduce(input({ done, background: recuit }))).not.toBeNull()
  })

  it('une autre carte (un autre calage) n’est pas gênée par l’essai d’une première', () => {
    const done = new Set([topViewKey(CAL)])
    expect(topViewToProduce(input({ done, background: { ...BACKGROUND, calibration: { ...CAL, originY: 5 } } }))).not.toBeNull()
  })

  it('ne produit pas un calage que la scène ne rendrait pas', () => {
    expect(topViewToProduce(input({ background: { ...BACKGROUND, calibration: { ...CAL, widthPx: 9000 } } }))).toBeNull()
  })

  it('sans relief lisible (floors nul), produit quand même, avec la coupe de la scène', () => {
    expect(topViewToProduce(input({ floors: null }))?.request.zRange).toBeNull()
  })
})

describe('floorBoundsOf — la coupe vient de la commande d’étage du relief', () => {
  it('les bornes des sols quand le maillage les porte, rien sinon', () => {
    expect(floorBoundsOf({ state: 'ready', min: 0.4, max: 4.72 })).toEqual({ min: 0.4, max: 4.72 })
    expect(floorBoundsOf({ state: 'noMesh' })).toBeNull()
    expect(floorBoundsOf({ state: 'none' })).toBeNull()
  })
})
