/**
 * useReplay3dLayer.test.tsx — ce que le canevas reçoit de la couche 3D : rien en 2D ; en 3D, l'objet que la scène lit
 * (document, horloge de la page, joueur suivi, langue, listes « Seul » / « Masquer » / contour, mini-carte de la scène
 * éteinte, qualité), la toile 2D réduite en mini-carte quand la scène est à l'écran, et la cible de l'export.
 * La préparation et le choix 2D / 3D sont simulés : ils ont leurs propres tests.
 */
import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { Replay3dPreparation } from './useReplay3dPreparation'
import type { PageAction } from './scene3dAction'
import { setClipRenderMode } from '../export/clipRenderBridge'
import { setDimensionOpening } from '../settings/dimensionOpening'
import { useReplay3dLayer, type Replay3dLayerInput } from './useReplay3dLayer'

const dimension = vi.hoisted(() => ({ value: { available: true, value: '3d' as '2d' | '3d', onChange: () => {} } }))
const prep = vi.hoisted(() => ({ value: null as unknown }))

vi.mock('../settings/useReplayDimension', () => ({ useReplayDimension: () => dimension.value }))
vi.mock('./useReplay3dPreparation', () => ({ useReplay3dPreparation: () => prep.value }))

const player = (xuid: string): ReplayPlayer => ({ xuid, lives: [] }) as unknown as ReplayPlayer
const [A, B, C] = [player('x-a'), player('x-b'), player('x-c')]
const DOC = { matchId: 'm' } as unknown as NonNullable<Replay3dPreparation['document']>
const ACTION = { shotFx: [] } as unknown as PageAction
const NOT_READY = { standard: { state: 'absent' }, high: { state: 'absent' } } as Replay3dPreparation['state']

function preparation(over: Partial<Replay3dPreparation> = {}): Replay3dPreparation {
  return {
    state: { standard: { state: 'ready' }, high: { state: 'absent' } } as Replay3dPreparation['state'],
    view: { kind: 'scene', quality: 'standard' },
    document: DOC,
    documentPending: false,
    high: { kind: 'offer' },
    commands: { prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() },
    ...over,
  }
}

function input(over: Partial<Replay3dLayerInput> = {}): Replay3dLayerInput {
  return {
    playerSlug: 'jg', matchId: 'm-1', frameRef: { current: 12 }, locale: 'fr', action: ACTION, playWindow: null,
    players: [A, B, C], viewpoint: 'x-a', cameraFollow: { player: null, onFollow: vi.fn() }, playerFocus: null,
    hiddenPlayers: null, scoreBar: true, ...over,
  }
}

beforeEach(() => {
  dimension.value = { available: true, value: '3d', onChange: () => {} }
  prep.value = preparation()
})

describe('useReplay3dLayer', () => {
  it('en 2D : aucune couche, aucune mini-carte, aucune cible d’export', () => {
    dimension.value = { available: true, value: '2d', onChange: () => {} }
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage).toBeNull()
    expect(result.current.minimap).toBe(false)
    expect(result.current.exportTarget).toBeNull()
  })

  it('en 3D, scène prête : l’hôte de la scène porte l’horloge de la page, le joueur suivi, la langue, la mini-carte et le fil de la scène éteints', () => {
    const frameRef = { current: 7 }
    const { result } = renderHook(() => useReplay3dLayer(input({ frameRef, locale: 'en' })))
    const host = result.current.stage?.host
    expect(host).toMatchObject({
      serverBase: '/api/v1/scene3d', matchId: 'm-1', followedXuid: 'x-a', cameraMode: 'fp', view: '3d', quality: 'standard',
      locale: 'en', minimap: false, killFeed: false, solo: [], hidden: [], highlighted: [],
    })
    expect(host?.frameRef).toBe(frameRef)
    expect(host?.document).toBe(DOC)
    expect(host?.action).toMatchObject({ shotFx: [] })
    expect(result.current.minimap).toBe(true)
  })

  it('état prêt, document en route : l’hôte existe sans document, avec la clé de carte, et rien ne passe à l’écran', () => {
    const withKey = { standard: { state: 'ready' }, high: { state: 'absent' }, map_key: 'carte-a' } as Replay3dPreparation['state']
    prep.value = preparation({ state: withKey, document: undefined, documentPending: true })
    const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
    const host = result.current.stage?.host
    expect(host).toBeTruthy()
    expect(host?.document).toBeUndefined()
    expect(host).toMatchObject({ matchId: 'm-1', quality: 'standard', mapKey: 'carte-a' })
    expect(host?.action).toMatchObject({ shotFx: [] })
    expect(result.current.stage?.documentPending).toBe(true)
    expect(result.current.minimap).toBe(false)
    expect(result.current.exportTarget).toBeNull()
    // Le document arrive : l'hôte le porte, la clé de carte nommée au montage ne bouge pas.
    prep.value = preparation({ state: { ...withKey, map_key: 'autre' } as Replay3dPreparation['state'] })
    rerender(input())
    expect(result.current.stage?.host?.document).toBe(DOC)
    expect(result.current.stage?.host?.mapKey).toBe('carte-a')
    expect(result.current.stage?.documentPending).toBe(false)
    expect(result.current.minimap).toBe(true)
  })

  it('changement de match pendant l’attente : l’hôte nomme le nouveau match et ne porte jamais le document de l’ancien', () => {
    const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
    expect(result.current.stage?.host).toMatchObject({ matchId: 'm-1', document: DOC })
    prep.value = preparation({ document: undefined, documentPending: true })
    rerender(input({ matchId: 'm-2' }))
    expect(result.current.stage?.host?.matchId).toBe('m-2')
    expect(result.current.stage?.host?.document).toBeUndefined()
  })

  it('document illisible : le bandeau d’erreur du document, sans hôte', () => {
    prep.value = preparation({ view: { kind: 'band', band: { kind: 'documentError' } }, document: undefined, high: null })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage?.view).toEqual({ kind: 'band', band: { kind: 'documentError' } })
    expect(result.current.stage?.host).toBeNull()
  })

  it('passe à la scène le réglage « Barre de score »', () => {
    expect(renderHook(() => useReplay3dLayer(input({ scoreBar: true }))).result.current.stage?.host?.scoreBar).toBe(true)
    expect(renderHook(() => useReplay3dLayer(input({ scoreBar: false }))).result.current.stage?.host?.scoreBar).toBe(false)
  })

  it('en rendu de clip : la scène garde son radar, son fil et sa barre de score, LevelUp n’affiche pas sa mini-carte', () => {
    act(() => setClipRenderMode(true))
    const { result } = renderHook(() => useReplay3dLayer(input({ scoreBar: false })))
    expect(result.current.stage?.host).toMatchObject({ minimap: true, killFeed: true, scoreBar: true })
    expect(result.current.minimap).toBe(false)
    act(() => setClipRenderMode(false))
  })

  it('donne à la mini-carte le joueur que la scène suit : la caméra de la page d’abord, sinon le point de vue', () => {
    const viaViewpoint = renderHook(() => useReplay3dLayer(input({ viewpoint: 'x-b' })))
    expect(viaViewpoint.result.current.followedXuid).toBe('x-b')
    const viaCamera = renderHook(() => useReplay3dLayer(input({ viewpoint: 'x-b', cameraFollow: { player: C, onFollow: vi.fn() } })))
    expect(viaCamera.result.current.followedXuid).toBe('x-c')
    expect(viaCamera.result.current.stage?.host?.followedXuid).toBe('x-c')
    const nobody = renderHook(() => useReplay3dLayer(input({ viewpoint: null })))
    expect(nobody.result.current.followedXuid).toBeNull()
  })

  it('« Seul », « Masquer » et le contour viennent des mêmes ensembles que la 2D', () => {
    const solo = renderHook(() => useReplay3dLayer(input({ hiddenPlayers: [B, C] }))).result.current.stage?.host
    expect(solo).toMatchObject({ solo: ['x-a'], hidden: [] })
    const masked = renderHook(() => useReplay3dLayer(input({ hiddenPlayers: [C], playerFocus: { player: A, solo: false, hidden: false } })))
    expect(masked.result.current.stage?.host).toMatchObject({ solo: [], hidden: ['x-c'], highlighted: ['x-a'] })
  })

  it('la caméra de la page qui suit un joueur donne le point de vue de la scène', () => {
    const { result } = renderHook(() => useReplay3dLayer(input({ cameraFollow: { player: B, onFollow: vi.fn() } })))
    expect(result.current.stage?.host?.followedXuid).toBe('x-b')
  })

  it('haute définition prête : la scène s’ouvre en haute définition, SD la ramène en standard, HD la remet', () => {
    prep.value = preparation({ state: { standard: { state: 'ready' }, high: { state: 'ready' } } as Replay3dPreparation['state'] })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage?.host?.quality).toBe('high')
    act(() => result.current.stage?.quality.choose('standard'))
    expect(result.current.stage?.host?.quality).toBe('standard')
    act(() => result.current.stage?.quality.choose('high'))
    expect(result.current.stage?.host?.quality).toBe('high')
  })

  it('haute définition prête sans le standard : SD choisi ne demande jamais une qualité absente', () => {
    prep.value = preparation({ state: { standard: { state: 'absent' }, high: { state: 'ready' } } as Replay3dPreparation['state'] })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    act(() => result.current.stage?.quality.choose('standard'))
    expect(result.current.stage?.host?.quality).toBe('high')
    expect(result.current.stage?.quality.standardReady).toBe(false)
  })

  it('choisir une caméra depuis la vue de dessus revient à la vue 3D avec cette caméra ; « Dessus » reste un interrupteur', () => {
    const { result } = renderHook(() => useReplay3dLayer(input()))
    const camera = () => result.current.stage!.camera
    const host = () => result.current.stage!.host!
    expect([host().view, camera().active]).toEqual(['3d', 'fp'])
    act(() => camera().toggleTop())
    expect([host().view, camera().active, camera().top]).toEqual(['top', null, true])
    act(() => camera().setMode('free'))
    expect([host().view, host().cameraMode, camera().active, camera().top]).toEqual(['3d', 'free', 'free', false])
    // Dessus puis Dessus : l'interrupteur rend la caméra retenue.
    act(() => camera().toggleTop())
    act(() => camera().toggleTop())
    expect([host().view, host().cameraMode, camera().active]).toEqual(['3d', 'free', 'free'])
  })

  it('la cible de l’export porte la caméra et le joueur suivi de l’écran', () => {
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.exportTarget).toMatchObject({ camera: 'fp', pov: 'x-a' })
    expect(result.current.exportTarget?.source()).toBeNull() // la scène n'a pas remis sa poignée
  })

  it('pendant un bandeau : pas de mini-carte (la toile 2D garde sa place), pas de cible d’export', () => {
    prep.value = preparation({ view: { kind: 'band', band: { kind: 'queued', waiting: false, position: 2 } }, document: undefined, high: null })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage?.view.kind).toBe('band')
    expect(result.current.minimap).toBe(false)
    expect(result.current.exportTarget).toBeNull()
  })

  it('choix 3D retenu, rejeu 3D du match pas prêt : la vue reste la 2D et le segment montre la 2D', () => {
    prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band: { kind: 'absent' } }, document: undefined, high: null })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage).toBeNull()
    expect(result.current.dimension.value).toBe('2d')
  })

  it('l’hôte porte la clé de la carte du match quand le serveur la rend, et la garde tant que le match est le même', () => {
    prep.value = preparation({ state: { standard: { state: 'ready' }, high: { state: 'absent' }, map_key: 'carte-a' } as Replay3dPreparation['state'] })
    const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
    expect(result.current.stage?.host?.mapKey).toBe('carte-a')
    // Un relevé d'état sans clé ne change pas l'identité de la carte ouverte (la scène la rechargerait).
    prep.value = preparation()
    rerender(input())
    expect(result.current.stage?.host?.mapKey).toBe('carte-a')
    // Un autre match sans clé connue : pas de clé, la scène garde sa carte par match.
    rerender(input({ matchId: 'm-2' }))
    expect(result.current.stage?.host?.mapKey).toBeUndefined()
  })

  it('la clé de carte qui arrive pendant que la scène est montée ne change pas l’hôte ; elle sert à l’ouverture suivante', () => {
    prep.value = preparation() // scène ouverte sans clé
    const withKey = { standard: { state: 'ready' }, high: { state: 'absent' }, map_key: 'carte-a' } as Replay3dPreparation['state']
    const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
    expect(result.current.stage?.host?.mapKey).toBeUndefined()
    prep.value = preparation({ state: withKey })
    rerender(input())
    expect(result.current.stage?.host?.mapKey).toBeUndefined()
    // La scène se ferme (bandeau : plus de document), puis rouvre : la clé est prise.
    prep.value = preparation({ document: undefined, view: { kind: 'band', band: { kind: 'absent' } }, state: withKey })
    rerender(input())
    prep.value = preparation({ state: withKey })
    rerender(input())
    expect(result.current.stage?.host?.mapKey).toBe('carte-a')
  })

  it('choisir la 3D sur ce match ouvre le bandeau ; le segment 2D rend la 2D sans toucher au choix retenu', () => {
    const change = vi.fn()
    dimension.value = { available: true, value: '3d', onChange: change }
    prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band: { kind: 'absent' } }, document: undefined, high: null })
    const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
    act(() => result.current.dimension.onChange('3d'))
    expect(result.current.stage?.view.kind).toBe('band')
    expect(result.current.dimension.value).toBe('3d')
    act(() => result.current.dimension.onChange('2d'))
    expect(result.current.stage).toBeNull()
    expect(change).toHaveBeenCalledTimes(1)
    expect(change).toHaveBeenCalledWith('3d')
    act(() => result.current.dimension.onChange('3d'))
    rerender(input({ matchId: 'm-2' }))
    expect(result.current.stage).toBeNull() // le choix fait sur un match ne vaut pas pour le suivant
  })

  it('lien 3D sur un match pas prêt : le bandeau s’ouvre et la lecture automatique attend, quel que soit son état ; elle attend encore la scène quand le rejeu 3D devient prêt', () => {
    setDimensionOpening('3d')
    try {
      const bands = [
        { kind: 'absent' }, { kind: 'queued', waiting: false, position: 1 }, { kind: 'building', preparing: false, progress: 0.4 },
        { kind: 'failed', retryable: false, message: '' },
      ] as const
      prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band: bands[0] }, document: undefined, high: null })
      const { result, rerender } = renderHook((p: Replay3dLayerInput) => useReplay3dLayer(p), { initialProps: input() })
      for (const band of bands) {
        prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band }, document: undefined, high: null })
        rerender(input())
        expect(result.current.stage?.view.kind).toBe('band')
        expect(result.current.holdsAutoplay).toBe(true)
      }
      // Le rejeu 3D devient prêt : la scène se monte et charge, la lecture attend toujours.
      prep.value = preparation()
      rerender(input())
      expect(result.current.stage?.view.kind).toBe('scene')
      expect(result.current.holdsAutoplay).toBe(true)
      // Retour en 2D au segment : l'attente se lève.
      prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band: bands[2] }, document: undefined, high: null })
      rerender(input())
      act(() => result.current.dimension.onChange('2d'))
      expect(result.current.stage).toBeNull()
      expect(result.current.holdsAutoplay).toBe(false)
    } finally {
      setDimensionOpening(null)
    }
  })

  it('3D retenue sans lien, match pas prêt : la 2D est la vue et sa lecture automatique n’attend pas', () => {
    prep.value = preparation({ state: NOT_READY, view: { kind: 'band', band: { kind: 'building', preparing: false, progress: 0.4 } }, document: undefined, high: null })
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage).toBeNull()
    expect(result.current.holdsAutoplay).toBe(false)
  })

  it('3D non offerte : toujours rien, même si le choix retenu est la 3D', () => {
    dimension.value = { available: false, value: '2d', onChange: () => {} }
    const { result } = renderHook(() => useReplay3dLayer(input()))
    expect(result.current.stage).toBeNull()
  })

  it('le paquet de la scène qui ne se charge pas devient un bandeau d’erreur, sans mini-carte', () => {
    const { result, rerender } = renderHook(() => useReplay3dLayer(input()))
    vi.spyOn(console, 'error').mockImplementation(() => {})
    result.current.stage?.onError(new Error('boom'))
    rerender()
    expect(result.current.stage?.view).toEqual({ kind: 'band', band: { kind: 'loadError' } })
    expect(result.current.minimap).toBe(false)
  })
})

// Un saut sur un temps fort suit le joueur du moment : en 3D la caméra quitte la vue de dessus et la caméra libre.
describe('useReplay3dLayer — caméra après un saut sur un temps fort', () => {
  it('vue de dessus : première personne, vue de dessus quittée', () => {
    const { result } = renderHook(() => useReplay3dLayer(input()))
    act(() => result.current.stage?.camera.setMode('tp'))
    act(() => result.current.stage?.camera.toggleTop())
    expect(result.current.stage?.camera).toMatchObject({ mode: 'tp', top: true })
    act(() => result.current.settleCamera())
    expect(result.current.stage?.camera).toMatchObject({ mode: 'fp', top: false })
    expect(result.current.stage?.host).toMatchObject({ cameraMode: 'fp', view: '3d' })
  })

  it('caméra libre : première personne', () => {
    const { result } = renderHook(() => useReplay3dLayer(input()))
    act(() => result.current.stage?.camera.setMode('free'))
    act(() => result.current.settleCamera())
    expect(result.current.stage?.camera.mode).toBe('fp')
  })

  it('troisième personne : la caméra ne bouge pas', () => {
    const { result } = renderHook(() => useReplay3dLayer(input()))
    act(() => result.current.stage?.camera.setMode('tp'))
    act(() => result.current.settleCamera())
    expect(result.current.stage?.camera).toMatchObject({ mode: 'tp', top: false })
  })
})
