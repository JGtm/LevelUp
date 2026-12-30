import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useRognageDesZones } from './useRognageDesZones'

const etat = vi.hoisted(() => ({
  plan: { href: null as string | null, decide: true },
  image: { element: null as HTMLImageElement | null, failed: false },
}))
vi.mock('./queriesReapparitions', () => ({ usePlanDuRognage: () => etat.plan }))
vi.mock('./queriesRelief', () => ({ useTacticalBackgroundElement: () => etat.image }))

const CADRE = { originX: 0, originY: 50, widthM: 100, heightM: 50 }
const lire = (cadre: typeof CADRE | null = CADRE) => renderHook(() => useRognageDesZones('JGtm', 'streets', cadre)).result.current

beforeEach(() => {
  etat.plan = { href: 'blob:plan', decide: true }
  etat.image = { element: null, failed: false }
})

describe('useRognageDesZones', () => {
  it('rien n’est peint tant que le plan n’est pas tranché ou décodé', () => {
    expect(lire()).toEqual({ pret: false, rognage: null })
    etat.plan = { href: null, decide: false }
    expect(lire()).toEqual({ pret: false, rognage: null })
  })

  it('image décodée : le rognage porte l’image et le calage', () => {
    const element = new Image()
    etat.image = { element, failed: false }
    expect(lire()).toEqual({ pret: true, rognage: { image: element, cadre: CADRE } })
  })

  it('carte sans vue plan, image en échec ou fond sans calage : zones entières', () => {
    etat.plan = { href: null, decide: true }
    expect(lire()).toEqual({ pret: true, rognage: null })
    etat.plan = { href: 'blob:plan', decide: true }
    etat.image = { element: null, failed: true }
    expect(lire()).toEqual({ pret: true, rognage: null })
    etat.image = { element: new Image(), failed: false }
    expect(lire(null)).toEqual({ pret: true, rognage: null })
  })
})
