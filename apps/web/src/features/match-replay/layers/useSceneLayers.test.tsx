/**
 * Tests — useSceneLayers (les calques que lit la scène de la toile).
 *
 * Ce que le hook promet : la même scène tant qu'aucun peintre ne change, MÊME quand un hook de calque rend un objet neuf
 * (il le fait à chaque rendu) ; et une scène neuve dès qu'un peintre change, sans quoi la toile ne se repeindrait pas.
 */
import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { LayerPaint } from './replayCompose'
import { useSceneLayers, type HookLayers } from './useSceneLayers'

const noop: LayerPaint = () => {}

/** Les quatre calques que leur hook mémoïse déjà : le même objet d'un rendu à l'autre. */
const STABLE = { killFocus: {}, lives: {}, respawnForecast: {}, chatter: {} }

/** Un jeu de calques de hooks : chaque objet est NEUF à chaque appel, comme ceux des hooks ; les peintres sont ceux donnés. */
function hookLayers(paints: Partial<Record<keyof HookLayers, LayerPaint>> = {}): HookLayers {
  const paint = (name: keyof HookLayers): LayerPaint => paints[name] ?? noop
  const named = (id: string, name: keyof HookLayers) => ({ id, paint: paint(name), available: true, hover: null })
  return {
    weaponPads: named('socles-armes', 'weaponPads'),
    groundWeapons: named('armes-au-sol', 'groundWeapons'),
    vehicles: { ...named('vehicules', 'vehicles'), isEmbarkedAt: () => false, sizeOf: () => null },
    abilityFx: named('gestes-capacite', 'abilityFx'),
    grenadeRest: named('fin-de-vol', 'grenadeRest'),
    flags: named('drapeaux', 'flags'),
    objectiveObjects: named('objets-objectif', 'objectiveObjects'),
    vipCrown: named('couronne-vip', 'vipCrown'),
    skullCarrier: named('crane-porte', 'skullCarrier'),
    bombCarrier: named('bombe-portee', 'bombCarrier'),
    bombBlast: named('deflagration', 'bombBlast'),
    ...STABLE,
  } as unknown as HookLayers
}

describe('useSceneLayers', () => {
  it('rend la même scène quand les hooks rendent des objets neufs portant les mêmes peintres', () => {
    const stableIsEmbarked = () => false
    const stableSize = () => null
    const layers = () => {
      const l = hookLayers()
      return { ...l, vehicles: { ...l.vehicles, isEmbarkedAt: stableIsEmbarked, sizeOf: stableSize } } as HookLayers
    }
    const { result, rerender } = renderHook(({ l }: { l: HookLayers }) => useSceneLayers(l), { initialProps: { l: layers() } })
    const first = result.current
    for (let i = 0; i < 5; i++) rerender({ l: layers() })
    expect(result.current).toBe(first)
  })

  it('rend une scène neuve dès qu’un peintre change, et seulement celle-là', () => {
    const stableIsEmbarked = () => false
    const stableSize = () => null
    const fix = (l: HookLayers) => ({ ...l, vehicles: { ...l.vehicles, isEmbarkedAt: stableIsEmbarked, sizeOf: stableSize } }) as HookLayers
    const { result, rerender } = renderHook(({ l }: { l: HookLayers }) => useSceneLayers(l), { initialProps: { l: fix(hookLayers()) } })
    const first = result.current
    const nouveau: LayerPaint = () => {}
    rerender({ l: fix(hookLayers({ vipCrown: nouveau })) })
    expect(result.current).not.toBe(first)
    expect(result.current.vipCrown.paint).toBe(nouveau)
    expect(result.current.skullCarrier).toBe(first.skullCarrier)
  })

  it('ne garde de chaque calque de hook que son id et son peintre (le survol reste au hook)', () => {
    const { result } = renderHook(() => useSceneLayers(hookLayers()))
    expect(Object.keys(result.current.weaponPads).sort()).toEqual(['id', 'paint'])
    expect(Object.keys(result.current.vehicles).sort()).toEqual(['id', 'isEmbarkedAt', 'paint', 'sizeOf'])
  })
})
