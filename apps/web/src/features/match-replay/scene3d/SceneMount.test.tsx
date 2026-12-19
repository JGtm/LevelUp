/**
 * Tests de SceneMount : chargement différé du paquet, mise à jour par `update`, démontage, erreur remontée.
 * Le paquet est simulé : aucune scène n'est dessinée ici.
 */
import { cleanup, render, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { SceneHost } from '@jgtm/infinite-theater-3d-scene'

import { SCENE_CACHE_CAP_BYTES } from './sceneSessionKeeper'

const unmount = vi.fn()
const update = vi.fn()
const mountScene = vi.fn(() => ({ update, unmount, exportSource: () => null }))
const releaseSceneSession = vi.fn()

vi.mock('@jgtm/infinite-theater-3d-scene', () => ({ mountScene, releaseSceneSession }))
vi.mock('./scene3dLayer.css', () => ({}))

import { releaseScene3dSession, SceneMount, type PageSceneHost } from './SceneMount'

function hostOf(matchId: string, mapKey?: string): PageSceneHost {
  return {
    mapKey,
    serverBase: '/api/v1/scene3d',
    matchId,
    document: {} as SceneHost['document'],
    frameRef: { current: 0 },
    followedXuid: null,
    cameraMode: 'free',
    view: '3d',
    quality: 'standard',
    locale: 'fr',
    action: {} as SceneHost['action'],
  }
}

beforeEach(() => {
  mountScene.mockClear()
  update.mockClear()
  unmount.mockClear()
  releaseSceneSession.mockClear()
})
afterEach(cleanup)

describe('SceneMount', () => {
  it('monte la scène dans son élément avec le host reçu, puis la démonte à la sortie', async () => {
    const host = hostOf('m1')
    const { container, unmount: leave } = render(<SceneMount host={host} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    expect(mountScene).toHaveBeenCalledWith(container.querySelector('[data-testid="scene3d-mount"]'), { ...host, cacheCapBytes: SCENE_CACHE_CAP_BYTES })
    leave()
    expect(unmount).toHaveBeenCalledTimes(1)
  })

  it('applique un nouveau host par update sans remonter la scène', async () => {
    const { rerender } = render(<SceneMount host={hostOf('m1')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    const next = hostOf('m1')
    next.cameraMode = 'tp'
    rerender(<SceneMount host={next} onError={vi.fn()} />)
    expect(update).toHaveBeenLastCalledWith(next)
    expect(mountScene).toHaveBeenCalledTimes(1)
  })

  it('un hôte sans document se monte une fois ; le document arrivé passe par update sur la même scène', async () => {
    const early = { ...hostOf('m1', 'carte-a'), document: undefined }
    const { rerender } = render(<SceneMount host={early} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    expect(mountScene).toHaveBeenCalledWith(expect.anything(), expect.objectContaining({ matchId: 'm1', mapKey: 'carte-a', document: undefined }))
    const withDocument = { ...early, document: {} as SceneHost['document'] }
    rerender(<SceneMount host={withDocument} onError={vi.fn()} />)
    expect(update).toHaveBeenLastCalledWith(withDocument)
    expect(mountScene).toHaveBeenCalledTimes(1)
    expect(unmount).not.toHaveBeenCalled()
  })

  it('ne libère pas la session de la scène à son démontage (bascule 2D / 3D dans le même rejeu)', async () => {
    const { unmount: leave } = render(<SceneMount host={hostOf('m1')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    leave()
    expect(unmount).toHaveBeenCalledTimes(1)
    expect(releaseSceneSession).not.toHaveBeenCalled()
  })

  it('libère la session du paquet chargé quand la page le demande', async () => {
    render(<SceneMount host={hostOf('m1')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    releaseScene3dSession()
    expect(releaseSceneSession).toHaveBeenCalledTimes(1)
  })

  it('ne libère pas la session au montage d’un autre match, sur la même carte ou sur une autre', async () => {
    const first = render(<SceneMount host={hostOf('s1', 'carte-a')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    first.unmount()
    const sameMap = render(<SceneMount host={hostOf('s2', 'carte-a')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(2))
    sameMap.unmount()
    const otherMap = render(<SceneMount host={hostOf('s3', 'carte-b')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(3))
    otherMap.unmount()
    const noKey = render(<SceneMount host={hostOf('s4')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(4))
    noKey.unmount()
    expect(releaseSceneSession).not.toHaveBeenCalled()
  })

  it('remonte l’erreur d’un montage qui échoue au lieu de l’avaler', async () => {
    const onError = vi.fn()
    mountScene.mockImplementationOnce(() => {
      throw new Error('une scène est déjà montée')
    })
    render(<SceneMount host={hostOf('m1')} onError={onError} />)
    await waitFor(() => expect(onError).toHaveBeenCalledTimes(1))
  })
})
