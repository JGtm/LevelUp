/**
 * Tests de SceneMount : chargement différé du paquet, mise à jour par `update`, démontage, erreur remontée.
 * Le paquet est simulé : aucune scène n'est dessinée ici.
 */
import { cleanup, render, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { SceneHost } from '@jgtm/infinite-theater-3d-scene'

const unmount = vi.fn()
const update = vi.fn()
const mountScene = vi.fn(() => ({ update, unmount, exportSource: () => null }))
const releaseSceneSession = vi.fn()

vi.mock('@jgtm/infinite-theater-3d-scene', () => ({ mountScene, releaseSceneSession }))
vi.mock('@jgtm/infinite-theater-3d-scene/scene3d.css', () => ({}))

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
    expect(mountScene).toHaveBeenCalledWith(container.querySelector('[data-testid="scene3d-mount"]'), host)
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

  it('garde la carte d’un match à l’autre quand les deux matchs sont sur la même carte, la libère pour une autre carte', async () => {
    // La session du paquet est celle de la page : on part d'une carte gardée, puis on compte les libérations.
    const first = render(<SceneMount host={hostOf('s1', 'carte-a')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    first.unmount()
    releaseSceneSession.mockClear()
    mountScene.mockClear()

    const sameMap = render(<SceneMount host={hostOf('s2', 'carte-a')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    expect(releaseSceneSession).not.toHaveBeenCalled()
    sameMap.unmount()

    const otherMap = render(<SceneMount host={hostOf('s3', 'carte-b')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(2))
    expect(releaseSceneSession).toHaveBeenCalledTimes(1)
    otherMap.unmount()
  })

  it('sans clé de carte, un autre match libère la carte gardée', async () => {
    mountScene.mockClear()
    const first = render(<SceneMount host={hostOf('n1')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    first.unmount()
    releaseSceneSession.mockClear()
    const second = render(<SceneMount host={hostOf('n2')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(2))
    expect(releaseSceneSession).toHaveBeenCalledTimes(1)
    second.unmount()
  })

  it('sans poignée de scène, un host qui change ne fait pas suivre la clé gardée : la carte précédente est libérée au montage', async () => {
    const first = render(<SceneMount host={hostOf('p1', 'carte-p-a')} onError={vi.fn()} />)
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    first.unmount()
    releaseSceneSession.mockClear()
    mountScene.mockClear()

    // Le paquet est déjà chargé, mais le montage attend un tour de promesse : les deux rendus suivants
    // arrivent sans poignée. La clé gardée reste celle de la carte précédente.
    const second = render(<SceneMount host={hostOf('p2', 'carte-p-b')} onError={vi.fn()} />)
    second.rerender(<SceneMount host={hostOf('p2', 'carte-p-b')} onError={vi.fn()} />)
    expect(update).not.toHaveBeenCalled()
    await waitFor(() => expect(mountScene).toHaveBeenCalledTimes(1))
    expect(releaseSceneSession).toHaveBeenCalledTimes(1)
    second.unmount()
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
